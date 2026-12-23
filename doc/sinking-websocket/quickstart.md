# 快速开始 · 写一个回显服务

[返回 WebSocket 指南](README.md) · [下一篇 · 在线通知](push.md)

回显服务会把客户端发来的文本或二进制消息原样返回。这里先运行完整示例，再看业务代码如何接入。

## 1. 启动示例

命令都从仓库根目录开始，示例使用 Go 1.22 及以上版本的 `net/http` 路由语法。独立的 [go.mod](examples/go.mod) 通过 `replace` 引用仓库里的 `sinking-websocket`，不需要先发布模块。

```bash
go version
cd doc/sinking-websocket/examples
go run ./echo
```

看到 `回显示例 http://127.0.0.1:18082/` 后保持终端运行。服务提供两个入口。

| 入口 | 用途 |
| --- | --- |
| [http://127.0.0.1:18082/](http://127.0.0.1:18082/) | 普通 HTTP 页面，内置测试表单 |
| `ws://127.0.0.1:18082/ws` | WebSocket 握手和消息收发 |

## 2. 用浏览器或 Go 客户端验证

**浏览器方式**　打开上面的 HTTP 页面。看到「已连接」后，保留输入框里的默认文本，按回车。页面会显示两行。

```text
发送  你好，WebSocket
收到  你好，WebSocket
```

**命令行方式**　另开终端，执行以下命令。客户端握手成功后发送一条文本，读到回显后发送正常关闭帧并退出。

```bash
cd doc/sinking-websocket/examples
go run ./client
go run ./client -send '订单 42 已完成'
```

两次命令分别打印以下内容。

```text
hello
订单 42 已完成
```

[Go 客户端](examples/client/main.go) 使用 `gorilla/websocket` 发起连接，可以独立调试两个示例。

| 参数 | 默认值 | 用法 |
| --- | --- | --- |
| `-url` | `ws://127.0.0.1:18082/ws` | 完整的 `ws://` 或 `wss://` 地址 |
| `-send` | `hello` | 建连后发送一次文本。传 `-send ''` 表示只接收 |
| `-count` | `1` | 收到指定条数后退出。传 `0` 持续读取，用 `Ctrl+C` 停止 |

回显服务不会主动发送欢迎消息。对它使用 `-send ''` 时客户端会一直等待。

## 3. 看懂回显代码

下面是 [echo/main.go](examples/echo/main.go) 里的核心逻辑。示例统一将模块导入为 `ws`。

```go
import (
    "net/http"

    ws "github.com/SinKingCloud/sinking-go/sinking-websocket"
)

func echoHandler() http.Handler {
    return ws.NewServer(
        ws.WithReadLimit(64 << 10),
        ws.WithOriginValidator(func(r *http.Request) bool {
            origin := r.Header.Get("Origin")
            return origin == "" || origin == "http://"+r.Host
        }),
        ws.WithMessageHandler(func(c *ws.Connection, m ws.Message) error {
            return c.Send(m.Type, m.Payload)
        }),
    )
}
```

在已有 `net/http` 应用中，把下面两行放在启动 HTTP 服务之前。已经有 `mux` 时只需注册路由。

```go
mux := http.NewServeMux()
mux.Handle("GET /ws", echoHandler())
```

- 在注册路由时构造一次处理器。每次 `NewServer` 都会启动写调度协程。
- `WithReadLimit(64 << 10)` 把单条入站消息上限设为 64 KiB。字节数和字符数可能不同。
- 示例接受没有 `Origin` 的命令行客户端，浏览器使用与请求主机一致的本地 HTTP 页面。部署时应按实际页面来源设置白名单，并在升级前单独完成身份校验。
- `m.Type` 区分文本、二进制。原样传入 `Send` 可以保留类型。处理器返回错误会终止这条连接。
- [浏览器页面](examples/echo/index.html) 在 `onopen` 后启用按钮，`onmessage` 显示回包，`onclose` 标明连接结束。

## 4. 在另一个 Go 项目里使用本地代码

下面的命令适用于 macOS 或 Linux。它会在临时目录里新建一个 Go 项目，复制完整回显示例，并让 Go 从当前仓库读取依赖。先在运行原示例的终端按 `Ctrl+C` 释放 18082 端口，再从仓库根目录执行。

```bash
repo="$PWD"
work="$(mktemp -d)"
cp doc/sinking-websocket/examples/echo/main.go "$work/"
cp doc/sinking-websocket/examples/echo/index.html "$work/"
cd "$work"
go mod init example.com/my-echo
go mod edit -replace="github.com/SinKingCloud/sinking-go/sinking-websocket=$repo/sinking-websocket"
go mod tidy
go run .
```

再次打开 [回显页](http://127.0.0.1:18082/) 就能测试新项目。`main.go` 使用 `go:embed`，因此需要一并复制 `index.html`。团队共享本地模块时可参考示例的相对路径，避免把这台电脑的绝对路径写入团队仓库。

如果要在后台任务完成时主动通知某个页面，接着看 [定向推送与广播](push.md)。
