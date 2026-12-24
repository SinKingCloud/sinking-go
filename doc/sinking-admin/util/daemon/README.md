# daemon 管理服务进程与系统自启动

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/daemon)

从 `server/app/util/daemon` 导入。本包通过 [ipc](../ipc/README.md) 管理前台运行、后台启动、就绪通知、平滑停止、重启和系统自启动。

项目在[服务命令](../../../../sinking-admin/server/app/command/server.go)中创建管理器，系统服务名为 `sinking-admin`。控制目录为 `./runtime/daemon/control`，独立后台进程把标准输出和错误追加到 `./runtime/daemon/server.log`。每个实例使用独立工作目录，启停命令使用相同的工作目录和运行账户。

Daemon 通过本机控制端点识别实例，无需 PID 文件。

## 创建服务并通知就绪

`NewDaemon(controlPath, logFileName string, service func(<-chan struct{}) error)` 返回 `(*Daemon, error)`。控制目录和日志路径必须非空，回调不能为 `nil`。构造时会将控制目录转为绝对路径。若使用相对日志路径，后台启动时会按配置的工作目录解析，请事先创建日志父目录。

下面构造一个每分钟检查一次状态的服务。传入能同步返回结果的 `check`，首次检查成功后通知父进程。入口按需调用返回对象的 `Run()` 或 `Start()`。

```go
package example

import (
	"path/filepath"
	"time"

	"server/app/util/daemon"
)

func NewService(dir string, check func() error) (*daemon.Daemon, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var d *daemon.Daemon
	d, err = daemon.NewDaemon(
		filepath.Join(root, "control"),
		filepath.Join(root, "demo.log"),
		func(stop <-chan struct{}) error {
			if err := check(); err != nil {
				return err
			}
			if err := d.Ready(); err != nil {
				return err
			}
			ticker := time.NewTicker(time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return nil
				case <-ticker.C:
					if err := check(); err != nil {
						return err
					}
				}
			}
		},
	)
	if err != nil {
		return nil, err
	}
	d.StopTimeout = 30 * time.Second
	return d, nil
}
```

`Service` 在服务进程中同步执行。Admin 的[命令层](../../../../sinking-admin/server/app/command/server.go)持有 Daemon 实例，通过 `daemon.Lifecycle` 将停止信号和就绪通知传给[应用入口](../../../../sinking-admin/server/app/app.go)。

```go
manager, err := daemon.NewDaemon(constant.DaemonPath+"/control", constant.DaemonPath+"/server.log", func(stop <-chan struct{}) error {
	return app.Run(daemon.Lifecycle{Stop: stop, Ready: s.daemon.Ready})
})
if err != nil {
	return err
}
s.daemon = manager
```

安装页面和业务路由共用[HTTP 启停逻辑](../../../../sinking-admin/server/app/http/http.go)。端口绑定成功、路由加载完成并启动 HTTP 服务后，程序调用 `lifecycle.Ready()` 通知启动命令。初始化失败时直接返回错误。`lifecycle.Stop` 关闭后，程序停止接收请求，等待现有请求处理完毕并释放资源，最后关闭控制端点。

## 运行、停止与重启

| 方法 | 项目命令 | 行为 |
| --- | --- | --- |
| `Run() error` | `run` | 先取得独占的本机控制端点，再调用业务回调。收到中断、SIGTERM 或本机停止请求时关闭停止通道。 |
| `Start() error` | `start` | 查询当前状态。已运行时返回错误。启动系统服务或独立子进程，并等待业务就绪。 |
| `Ready() error` | 服务内部调用 | 通知正在等待的启动命令。每次运行单独记录状态，重复调用安全。 |
| `Running() (bool, error)` | 程序内查询 | 查询控制端点，初始化和退出清理期间仍算运行中。先检查错误，权限和通信错误需要单独处理。 |
| `Stop() error` | `stop` | 通知服务平滑退出并等待清理。独立进程已停止时返回 `nil`。 |
| `Reload() error` | `restart` | 从外部重启。检查程序、工作目录和日志，依次执行 `Stop` 和 `Start`。启动失败时旧实例已经停止。 |
| `Restart() error` | 服务内部调用 | 通过系统管理器或独立控制进程安排重启，拒绝重复请求。返回成功只表明请求已提交。 |

`Start` 发出请求后最多等待约 10 秒连接控制端点。连接成功后，启动命令等待业务调用 `Ready`，含连接时间最多 2 分钟。子进程提前退出、启动期间收到停止请求或等待超时都会返回错误。超时不会主动终止子进程，重试前请检查进程状态和日志。

`StopTimeout` 是 `time.Duration`，默认 2 分钟。请为业务清理预留足够时间。在服务回调内需要重启时用 `Restart`，同步调用 `Stop` 或 `Reload` 会等待自身退出。

## 子进程参数与系统自启动

`SetChildArgs` 设置独立后台进程的启动参数，首个参数为程序路径。项目传入 `os.Args[0], "start"`，子进程通过 `IsChildProcess()` 识别启动标记，由 `Start` 进入 `Run`。未指定子进程参数时，使用下面的程序路径和参数。

`SetAutoStartOptions(daemon.AutoStartOptions{...})` 设置系统自启动和重启参数。两种配置方法都返回原实例，请在启动前完成设置。

| 字段 | 默认值与约束 |
| --- | --- |
| `Name string` | 安装、卸载时必填。可使用 ASCII 字母、数字、点、横线和下划线。 |
| `Executable string` | 默认当前程序。会转为绝对路径，必须存在且不能是目录。非 Windows 还检查执行权限。安装前应将可执行文件放在固定位置。 |
| `WorkingDirectory string` | 默认当前目录，必须存在。 |
| `Arguments []string` | 不含程序名。`nil` 沿用 `os.Args[1:]`，空切片表示不传参数。项目显式使用 `[]string{"run"}`。 |

`InstallAutoStart() error` 写入自启动配置。项目的 `install` 命令还会设置账号并在安装后调用 `Reload`。`SyncAutoStart() error` 只更新已识别的 Linux systemd 服务文件并重载配置，保留原有自启开关。其他情况下直接返回 `nil`。

`UninstallAutoStart() error` 删除自启动配置。[卸载命令](../../../../sinking-admin/server/app/command/uninstall.go)调用 `Uninstall() error`，先等待 `Stop` 成功，再移除自启动项，保留程序、配置和数据库。安装和卸载前均通过 [platform](../platform/README.md) 检查权限。

## 平台差异

- **Linux** 写入 `/etc/systemd/system/<Name>.service`，执行 `daemon-reload` 和 `enable`。存在 systemd 运行目录、`systemctl` 和对应服务文件时，`Start` 使用 systemd，`Stop` 会核对 `MainPID`。
- **macOS** 安装时写入 `~/Library/LaunchAgents/<Name>.plist`，日志位于 `~/Library/Logs/<Name>.log`。`Start` 通过 `launchctl` 加载并启动已安装的任务。`Stop` 会卸载匹配的运行任务并保留 plist，避免 `KeepAlive` 立即重启服务。
- **Windows** 通过命名管道传递控制命令。系统自启动使用 `schtasks.exe` 注册开机任务，并在工作目录生成 `.<Name>-startup.cmd`。应限制程序和脚本的写权限。

前台 `Run` 使用当前标准输出和错误流。独立后台启动追加写入日志，包内不做日志轮转。

实现见[主流程](../../../../sinking-admin/server/app/util/daemon/daemon.go)、[进程控制](../../../../sinking-admin/server/app/util/daemon/control.go)、[就绪通知](../../../../sinking-admin/server/app/util/daemon/ready.go)、[自启动](../../../../sinking-admin/server/app/util/daemon/autostart.go)、[内部重启](../../../../sinking-admin/server/app/util/daemon/restart.go)和[卸载](../../../../sinking-admin/server/app/util/daemon/uninstall.go)。
