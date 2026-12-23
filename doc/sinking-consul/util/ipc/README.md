# ipc 本机进程通信

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/ipc)

从 `server/app/util/ipc` 导入。本包使用 Unix 域套接字或 Windows 命名管道建立本机连接，由操作系统校验双方身份，无需开放 TCP 端口。[Daemon](../daemon/README.md) 通过这个连接查询运行状态、等待服务就绪和通知停止。

## 监听与连接

服务端和客户端使用同一个通信目录 `path`。调用方传入目录即可，包内会转成绝对路径并解析已存在父目录的软链接。项目的[命令入口](../../../../sinking-consul/server/app/command/server.go)使用 `./runtime/daemon/control`。自建通信服务请另选目录，避免与守护进程共用端点。

| 调用 | 行为 |
| --- | --- |
| `Listen(path string) (net.Listener, error)` | 独占本机端点，调用方用 `Accept` 接收连接，退出时调用 `Close` 解除监听。 |
| `Dial(ctx context.Context, path string) (net.Conn, error)` | 连接本机端点。`ctx` 限制连接阶段，连接后的读写请使用 `SetDeadline` 或主动关闭连接。 |
| `errors.Is(err, ipc.ErrUnavailable)` | 仅在确认服务未监听时返回真。权限不足、身份不符和启停期间的锁占用需要检查具体错误。 |

连接提供字节流，业务自行约定消息边界、长度上限和超时。需要管理当前项目的服务进程时，可直接使用 [daemon 的控制方法](../../../../sinking-consul/server/app/util/daemon/control.go)。

## 发送一次本机请求

示例使用独立临时目录，发送一行文本并读取响应。服务端只接收一次连接，持续服务可在循环中调用 `Accept`。每个连接都要单独关闭。

```go
package example

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"server/app/util/ipc"
)

func LocalRoundTrip(ctx context.Context) (string, error) {
	dir, err := os.MkdirTemp("", "ipc-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	listener, err := ipc.Listen(dir)
	if err != nil {
		return "", err
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return
		}
		line, err := bufio.NewReader(io.LimitReader(conn, 1024)).ReadString('\n')
		if err == nil {
			_, _ = fmt.Fprint(conn, "received ", line)
		}
	}()

	conn, err := ipc.Dial(ctx, dir)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return "", err
	}
	if _, err := fmt.Fprintln(conn, "status"); err != nil {
		return "", err
	}
	return bufio.NewReader(io.LimitReader(conn, 1024)).ReadString('\n')
}
```

正常返回 `"received status\n"`。如需在连接建立后跟随 `ctx` 取消，可通过 `context.AfterFunc` 关闭连接。

## Unix 系统

[Unix 实现](../../../../sinking-consul/server/app/util/ipc/ipc_unix.go) 支持 Linux、macOS、FreeBSD、OpenBSD、NetBSD 和 DragonFly。监听目录权限为 `0700`，目录内的 `control.sock` 和 `control.lock` 权限为 `0600`。

- 监听方持有独占文件锁。关闭时只移除自己创建且未被替换的套接字，然后释放锁。`control.lock` 可以保留在磁盘上，不能根据文件是否存在判断进程状态。请勿手动删除运行中的锁或套接字。
- 双方通过[内核凭据](../../../../sinking-consul/server/app/util/ipc/peer_unix.go)核对有效 UID，请用相同账户运行服务和管理命令。遇到权限错误时，检查各级目录的属主和写权限。可信账户持有、设有 sticky 位的临时目录可以作为上级目录。
- 套接字路径过长时，包内会改用 `/tmp/sinking-ipc-<uid>-<摘要>` 下的短路径。双方仍使用原始目录调用 `Listen` 和 `Dial`。

## Windows

[Windows 实现](../../../../sinking-consul/server/app/util/ipc/ipc_windows.go) 按规范化目录的摘要生成以 `sinking-ipc-` 开头的本机命名管道，无需创建套接字文件。普通服务允许当前账户和受信任的提权主体连接，提权服务只接受 SYSTEM 或已提权管理员。连接时会校验对端进程令牌和服务端管道属主。

其他平台会返回[系统不支持本机通信](../../../../sinking-consul/server/app/util/ipc/ipc_other.go)的错误。
