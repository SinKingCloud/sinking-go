package command

import (
	"errors"
	"fmt"
	"os"

	"server/app"
	"server/app/constant"
	"server/app/util/daemon"
	"server/app/util/platform"
	"server/bootstrap"
	"server/global"
)

const (
	controlPath = constant.DaemonPath + "/control"
	logFileName = constant.DaemonPath + "/server.log"
	serviceName = "sinking-consul"
)

// initDaemon 初始化守护进程
func (s *Server) initDaemon() error {
	if s.daemon != nil {
		return nil
	}
	if err := os.MkdirAll(constant.DaemonPath, 0755); err != nil {
		return err
	}
	manager, err := daemon.NewDaemon(controlPath, logFileName, s.run)
	if err != nil {
		return fmt.Errorf("创建守护进程管理器失败: %w", err)
	}
	manager.SetChildArgs(os.Args[0], "start")
	manager.SetAutoStartOptions(daemon.AutoStartOptions{
		Name:      serviceName,
		Arguments: []string{"run"},
	})
	s.daemon = manager
	return nil
}

// run 由 Daemon 统一接收前台信号和后台停止通知，资源释放后再关闭控制端点。
func (s *Server) run(stop <-chan struct{}) (err error) {
	defer func() {
		err = errors.Join(err, bootstrap.Close())
	}()
	if err := bootstrap.Load(); err != nil {
		return err
	}
	select {
	case <-stop:
		return nil
	default:
	}
	return app.Run(daemon.Lifecycle{Stop: stop, Ready: s.daemon.Ready})
}

func (s *Server) start() error {
	global.App.Log.Println("正在启动服务...")
	if err := s.daemon.Start(); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}
	if !s.daemon.IsChildProcess() {
		global.App.Log.Println("服务已启动")
	}
	return nil
}

func (s *Server) stop() error {
	global.App.Log.Println("正在停止服务...")
	if err := s.daemon.Stop(); err != nil {
		return fmt.Errorf("停止失败: %w", err)
	}
	global.App.Log.Println("服务已停止")
	return nil
}

func (s *Server) restart() error {
	global.App.Log.Println("正在重启服务...")
	if err := s.daemon.Reload(); err != nil {
		return fmt.Errorf("重启失败: %w", err)
	}
	if !s.daemon.IsChildProcess() {
		global.App.Log.Println("服务已重启")
	}
	return nil
}

func (s *Server) install() error {
	if err := s.requireInteractive("install"); err != nil {
		return err
	}
	if err := platform.CheckPrivilege(); err != nil {
		return err
	}
	account, err := s.readAccount("请输入登录账号: ")
	if err != nil {
		return err
	}
	password, err := s.readNewPassword("请输入登录密码: ", "请再次输入登录密码: ")
	if err != nil {
		return err
	}
	defer clear(password)
	if err := s.updateAccount(account, string(password)); err != nil {
		return fmt.Errorf("设置登录账号密码失败: %w", err)
	}
	fmt.Println("登录账号密码设置成功")
	if err := s.daemon.InstallAutoStart(); err != nil {
		return fmt.Errorf("登录账号密码已设置，但安装系统自启动失败: %w", err)
	}
	fmt.Println("系统自启动安装成功")
	return s.restart()
}
