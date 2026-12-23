# platform 检查服务安装和卸载权限

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/platform)

从 `server/app/util/platform` 导入。`platform.CheckPrivilege() error` 按当前操作系统检查进程权限。检查失败时应将错误返回给命令行调用方。函数不会请求提权，也不会修改系统服务。

## 在安装前检查

[安装命令](../../../../sinking-consul/server/app/command/server.go)先检查交互环境和权限，再读取登录信息、更新账号并安装自启动。[卸载命令](../../../../sinking-consul/server/app/command/uninstall.go)在用户输入 `yes` 后检查权限，再停止服务、移除自启动配置。

下面仅演示通过检查后安装自启动的步骤。调用方需先为 [daemon](../daemon/README.md) 配置服务名、可执行文件和启动参数。

```go
package example

import (
	"fmt"

	"server/app/util/daemon"
	"server/app/util/platform"
)

func InstallAutoStart(d *daemon.Daemon) error {
	if err := platform.CheckPrivilege(); err != nil {
		return fmt.Errorf("权限检查失败 %w", err)
	}
	return d.InstallAutoStart()
}
```

## 各平台的返回值

| 平台 | 检查和错误处理 |
| --- | --- |
| Linux | 检查 `os.Geteuid()`。有效用户 ID 为 0 时返回 `nil`，否则提示使用 root 用户或 sudo。 |
| Windows | 通过 `SystemRoot` 找到系统自带的 Windows PowerShell，以非交互方式检查当前身份是否具有管理员角色。退出码 0 表示通过，5 表示需要管理员权限。 |
| macOS 及其他系统 | 直接返回 `nil`。macOS 在当前用户目录下管理 LaunchAgent。其他系统是否支持自启动由 `daemon` 判断。 |

Windows 缺失 `SystemRoot`、PowerShell 无法运行或返回其他错误时，函数会报告检查失败。超时设为 10 秒，可用 `errors.Is(err, context.DeadlineExceeded)` 识别超时。

检查通过后，仍需处理目录不可写、服务管理工具不可用等实际安装或卸载错误。实现见 [platform.go](../../../../sinking-consul/server/app/util/platform/platform.go)。
