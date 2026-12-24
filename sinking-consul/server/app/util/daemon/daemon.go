package daemon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	goDaemon "github.com/sevlyar/go-daemon"

	"server/app/util/ipc"
)

const defaultStopTimeout = 2 * time.Minute

// Lifecycle 本次运行的停止信号和就绪通知。
type Lifecycle struct {
	Stop  <-chan struct{} // 收到停止请求时关闭
	Ready func() error    // 服务就绪后调用，可为空
}

type Daemon struct {
	ControlPath string
	LogFileName string
	StopTimeout time.Duration
	childArgs   []string
	restarting  atomic.Bool
	autoStart   AutoStartOptions
	Service     func(<-chan struct{}) error
	mu          sync.Mutex
	address     string
	ready       chan struct{}
}

// SetChildArgs 设置守护进程子进程参数。
func (u *Daemon) SetChildArgs(args ...string) *Daemon {
	u.childArgs = append([]string(nil), args...)
	return u
}

// SetAutoStartOptions 设置系统自启动配置。
func (u *Daemon) SetAutoStartOptions(options AutoStartOptions) *Daemon {
	u.autoStart = options
	if options.Arguments != nil {
		u.autoStart.Arguments = append([]string{}, options.Arguments...)
	}
	return u
}

// InstallAutoStart 安装并启用系统自启动。
func (u *Daemon) InstallAutoStart() error { return u.installAutoStart() }

// UninstallAutoStart 删除系统自启动。
func (u *Daemon) UninstallAutoStart() error { return u.uninstallAutoStart() }

// IsChildProcess 是否为守护进程子进程。
func (u *Daemon) IsChildProcess() bool { return goDaemon.WasReborn() }

// NewDaemon 实例化跨平台进程守护，controlPath 为本机通信目录，不存储 PID。
func NewDaemon(controlPath, logFileName string, service func(<-chan struct{}) error) (*Daemon, error) {
	if controlPath == "" || logFileName == "" || service == nil {
		return nil, errors.New("参数不能为空")
	}
	path, err := filepath.Abs(controlPath)
	if err != nil {
		return nil, err
	}
	return &Daemon{
		ControlPath: path,
		LogFileName: logFileName,
		StopTimeout: defaultStopTimeout,
		Service:     service,
	}, nil
}

// Running 查询本机控制端点；初始化和退出清理期间仍视为运行中。
func (u *Daemon) Running() (bool, error) {
	_, err := u.control("status", 5*time.Second)
	if errors.Is(err, ipc.ErrUnavailable) {
		return false, nil
	}
	return err == nil, err
}

// Run 在初始化业务前取得独占端点，业务清理完成后才释放。
func (u *Daemon) Run() (result error) {
	// 本机 stop 只取消业务，清理完成后再注销系统信号。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx, unregister := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer unregister()
	listener, err := ipc.Listen(u.ControlPath)
	if err != nil {
		return fmt.Errorf("服务已经运行或控制端点不可用: %w", err)
	}
	ready := make(chan struct{})
	u.mu.Lock()
	u.address = listener.Addr().String()
	u.ready = ready
	u.mu.Unlock()
	done := make(chan struct{})
	closed := make(chan struct{})
	waiting := make(chan struct{})
	subscribed := sync.OnceFunc(func() { close(waiting) })
	waitReady := func() error {
		subscribed()
		select {
		case <-ready:
		case <-ctx.Done():
		case <-done:
			if result != nil {
				return result
			}
			return errors.New("服务在启动完成前退出")
		case <-time.After(startTimeout):
			return errors.New("等待服务就绪超时")
		}
		if ctx.Err() != nil {
			return errors.New("服务正在停止")
		}
		return nil
	}
	stop := func() error {
		cancel()
		<-done
		return result
	}
	go u.serve(listener, waitReady, stop, closed)
	defer func() {
		// 已接收的 stop 请求在业务资源释放后得到确认。
		u.mu.Lock()
		u.address = ""
		u.ready = nil
		u.mu.Unlock()
		result = errors.Join(result, listener.Close())
		close(done)
		<-closed
	}()
	if ctx.Err() != nil {
		return nil
	}
	result = u.Service(ctx.Done())
	if result != nil && u.IsChildProcess() {
		// 端口占用等错误可能早于父进程的首次连接，给它机会读到具体原因。
		select {
		case <-waiting:
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
	return result
}

// Start 使用已安装的系统服务或独立子进程启动，不创建 PID 文件。
func (u *Daemon) Start() error {
	if u.IsChildProcess() {
		return u.Run()
	}
	if running, err := u.Running(); err != nil {
		return err
	} else if running {
		return errors.New("服务已经运行")
	}
	if u.systemdInstalled() {
		return u.startManaged("systemctl", "start", u.autoStart.Name+".service")
	}
	options, err := u.normalizeOptions()
	if err != nil {
		return err
	}
	if runtime.GOOS == "darwin" && options.Name != "" {
		path, err := u.launchAgentPath(options)
		if err != nil {
			return err
		}
		if _, err = os.Stat(path); err == nil {
			uid := strconv.Itoa(os.Getuid())
			var failures []error
			domains := []string{"gui/" + uid, "user/" + uid}
			if os.Getuid() == 0 {
				domains = []string{"system"}
			}
			for _, domain := range domains {
				target := domain + "/" + options.Name
				if _, err := u.commandText("launchctl", "print", target); err != nil {
					if err = u.commandOutput("launchctl", "bootstrap", domain, path); err != nil {
						failures = append(failures, err)
						continue
					}
				}
				return u.startManaged("launchctl", "kickstart", target)
			}
			return errors.Join(failures...)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if runtime.GOOS == "windows" && options.Name != "" {
		if _, err := os.Stat(u.windowsTaskScriptPath(options)); err == nil {
			if err = u.writeWindowsTaskScript(options); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	command := exec.Command(options.Executable, options.Arguments...)
	if len(u.childArgs) > 0 {
		command = exec.Command(u.childArgs[0], u.childArgs[1:]...)
	}
	command.Dir = options.WorkingDirectory
	command.Env = append(os.Environ(), goDaemon.MARK_NAME+"="+goDaemon.MARK_VALUE)
	logPath := u.LogFileName
	if !filepath.IsAbs(logPath) {
		logPath = filepath.Join(options.WorkingDirectory, logPath)
	}
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		return fmt.Errorf("打开服务日志失败: %w", err)
	}
	defer file.Close()
	command.Stdout, command.Stderr = file, file
	command, err = u.detachRestart(command)
	if err != nil {
		return fmt.Errorf("启动服务失败: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()
	return u.waitReady(command.Process.Pid, exited, logPath)
}

// stopTimeout 让进程控制命令和系统服务使用相同的退出等待时间。
func (u *Daemon) stopTimeout() time.Duration {
	if u.StopTimeout > 0 {
		return u.StopTimeout
	}
	return defaultStopTimeout
}

// Stop 通知服务平滑退出并等待清理完成；未运行时直接返回。
func (u *Daemon) Stop() error {
	pid, err := u.control("status", 5*time.Second)
	if err != nil && !errors.Is(err, ipc.ErrUnavailable) {
		return err
	}
	if u.systemdInstalled() {
		if err := u.syncSystemdKillMode(); err != nil {
			return err
		}
		output, err := u.commandText("systemctl", "show", "--property=MainPID", "--value", u.autoStart.Name+".service")
		if err != nil {
			return err
		}
		current, err := strconv.Atoi(strings.TrimSpace(string(output)))
		if err != nil {
			return err
		}
		if current > 0 && pid > 0 && current != pid {
			return errors.New("同名系统服务正在运行其他进程")
		}
		if current > 0 || pid == 0 {
			return u.commandOutput("systemctl", "stop", u.autoStart.Name+".service")
		}
	}
	if pid == 0 {
		return nil
	}
	if runtime.GOOS == "darwin" && u.autoStart.Name != "" {
		uid := strconv.Itoa(os.Getuid())
		for _, domain := range []string{"gui/" + uid, "user/" + uid, "system"} {
			target := domain + "/" + u.autoStart.Name
			output, err := u.commandText("launchctl", "print", target)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(output), "\n") {
				if strings.TrimSpace(line) == "pid = "+strconv.Itoa(pid) {
					// 卸载已加载任务但保留 plist，避免 KeepAlive 在停止后重拉。
					if err := u.commandOutput("launchctl", "bootout", target); err != nil {
						return err
					}
					deadline := time.Now().Add(u.stopTimeout())
					for time.Now().Before(deadline) {
						current, err := u.control("status", time.Second)
						if errors.Is(err, ipc.ErrUnavailable) {
							return nil
						}
						if err == nil && current != pid {
							return errors.New("服务进程已变更，请重新执行操作")
						}
						time.Sleep(100 * time.Millisecond)
					}
					return errors.New("等待服务停止超时")
				}
			}
		}
	}
	_, err = u.control("stop "+strconv.Itoa(pid), u.stopTimeout())
	if errors.Is(err, ipc.ErrUnavailable) {
		return nil
	}
	return err
}

// Reload 从外部停止服务后重新启动。
func (u *Daemon) Reload() error {
	// 启动路径、日志和任务脚本先检查，避免停止服务后才发现无法重新启动。
	options, err := u.normalizeOptions()
	if err != nil {
		return err
	}
	logPath := u.LogFileName
	if !filepath.IsAbs(logPath) {
		logPath = filepath.Join(options.WorkingDirectory, logPath)
	}
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		return fmt.Errorf("打开服务日志失败: %w", err)
	}
	_ = file.Close()
	if runtime.GOOS == "windows" && options.Name != "" {
		if _, err := os.Stat(u.windowsTaskScriptPath(options)); err == nil {
			if err = u.writeWindowsTaskScript(options); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("检查 Windows 自启动脚本失败: %w", err)
		}
	}
	// 先停止守护进程
	if err := u.Stop(); err != nil {
		return fmt.Errorf("无法停止守护进程: %w", err)
	}
	// 再启动守护进程
	if err := u.Start(); err != nil {
		return fmt.Errorf("无法重新启动守护进程: %w", err)
	}
	return nil
}
