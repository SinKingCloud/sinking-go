# 接口与配置速查

[返回 WebSocket 指南](README.md) · [上一篇 · 在线通知](push.md) · [下一篇 · 运行与排障](operations.md)

示例统一使用 `ws` 作为 `github.com/SinKingCloud/sinking-go/sinking-websocket` 的导入别名。表中的方法名可在各节链接的文件中查找。

## Server 与 HTTP 握手

[实现](../../sinking-websocket/server.go) · [配置](../../sinking-websocket/options.go)

| 调用 | 用途 |
| --- | --- |
| `ws.NewServer(options ...ws.ServerOption) *ws.Server` | 应用初始化时创建，可供多个请求使用。按参数顺序应用选项，忽略 nil |
| `server.ServeHTTP(w, r)` | 实现 `http.Handler`，适合挂在现有路由。内部调用 `Handle(w, r, nil)` |
| `server.Handle(w, r, responseHeader) error` | 允许提供升级响应头并获取握手或读循环返回的错误。握手成功后会一直处理到连接结束 |

在已有 HTTP 路由中，可以在调用 `Handle` 之前读取业务身份、拒绝不符合要求的请求，或设置响应头。升级后连接交给 WebSocket 使用，避免再由外层中间件写一份 JSON 响应。

```go
func mount(mux *http.ServeMux, server *ws.Server) {
    mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
        headers := make(http.Header)
        headers.Set("X-Application", "notifications")
        _ = server.Handle(w, r, headers)
    })
}
```

这个片段把错误观察交给相应回调。若需要判断正常关闭，优先查看 `WithDisconnectHandler` 的参数。`Handle` 本身可能返回正常结束时的底层关闭错误。

## 生命周期与回调

在同一条连接上，服务先解析 ID，接着升级并设置读取规则，然后执行建连回调并循环读取消息。循环结束后调用 `Connection.Close()`，最后执行断开回调。不同连接的回调可以并行执行。

| 选项 | 参数或回调签名 | 调用时机与返回值 |
| --- | --- | --- |
| `WithConnectionID` | `id string` | 给该处理器的所有连接使用同一个 ID。只有在确定不会按此 ID 存放多条连接时才适用 |
| `WithConnectionIDResolver` | `func(*http.Request) (string, error)` | 升级前解析 ID。默认空字符串，和固定 ID 选项共用设置，后传的生效。返回错误时响应 400，错误文本会回给客户端 |
| `WithOriginValidator` | `func(*http.Request) bool` | 握手时检查来源。默认返回 true，传 nil 不改变设置 |
| `WithUpgradeErrorHandler` | `func(*http.Request, error)` | ID 解析失败或升级失败时调用。此时没有成功建立的连接，不会再执行断开回调 |
| `WithConnectHandler` | `func(*ws.Connection) error` | 升级成功后调用。可完成登记或发送初始状态。返回错误仍会触发断开回调 |
| `WithMessageHandler` | `func(*ws.Connection, ws.Message) error` | 同一连接逐条处理文本或二进制消息。返回错误会结束该连接。未设置时仍读取并丢弃业务消息 |
| `WithPingHandler` | `func(*ws.Connection, string)` | 收到 Ping 后调用，随后自动回复相同内容的 Pong |
| `WithPongHandler` | `func(*ws.Connection, string)` | 收到 Pong 后调用，常用于记录连接活跃时间 |
| `WithCloseFrameHandler` | `func(*ws.Connection, int, string) error` | 收到关闭帧时取得状态码和说明。返回 nil 后继续调用底层默认关闭处理 |
| `WithDisconnectHandler` | `func(*ws.Connection, error)` | 已进入连接生命周期的连接结束时调用一次。正常关闭码 1000、1001 和 `websocket.ErrCloseSent` 会转换成 nil |

建连、消息、Ping、Pong 和关闭帧回调中的 panic 会被捕获并以错误形式结束当前连接。断开回调里的 panic 也会被捕获，返回的错误被忽略。ID 解析、升级错误回调、来源校验以及业务自己启动的协程不在这层恢复逻辑里。

## 超时、心跳和容量

下表对应 [options.go](../../sinking-websocket/options.go)、[dispatcher.go](../../sinking-websocket/dispatcher.go) 和 [buffer_pool.go](../../sinking-websocket/buffer_pool.go)。容量和时长类选项只接受正值，传 0 一般会保留当前设置。时长使用 `time.Duration`，如 `5 * time.Second`。

| 选项 | 默认行为 | 控制内容 |
| --- | --- | --- |
| `WithHandshakeTimeout` | 10 秒 | 底层升级器的握手超时。HTTP 请求头读取超时另由 `http.Server` 配置 |
| `WithReadLimit` | 本模块未设上限 | 单条入站消息最大字节数，类型 `int64` |
| `WithReadBufferSize` | 传 0 给底层库 | 读缓冲区大小，单位为字节 |
| `WithWriteBufferSize` | 4096 字节 | 单次写缓冲区大小，与消息大小限制相互独立 |
| `WithWriteBufferPool` | 按写缓冲区大小选用内置共享池 | 接受 `websocket.BufferPool`，供底层升级器使用 |
| `WithWriteTimeout` | 10 秒 | 每次写业务消息或控制消息时设置的写入期限 |
| `WithWriteQueueSize` | 64 条 | 每条连接等待取出的消息数量，按条计数。已取出、正在写的批次另计 |
| `WithWriteDispatcherShards` | `GOMAXPROCS × 8`，默认值限制在 16 到 256 | 每个分片有一个写协程，启用心跳时另有一个心跳协程。显式正整数直接生效 |
| `WithPongTimeout` | 60 秒 | 初始读取期限，收到 Ping 或 Pong 后重新计时 |
| `WithPingInterval` | 54 秒 | 默认取 Pong 超时的 90%。指定值大于或等于 Pong 超时也会回到 90% |
| `WithHeartbeatSweepInterval` | Ping 间隔的四分之一，默认值限制在 100 毫秒到 1 秒 | 分片扫描到期连接的周期。显式设置正值后直接使用 |
| `WithoutHeartbeat()` | 默认开启心跳 | 关闭主动 Ping 和心跳读取期限，仍处理收到的 Ping 和 Pong |
| `WithCompression` | false | 传 true 允许握手协商压缩 |

假设通知不超过 16 KiB，希望约每 20 秒检查一次连接，下面是可用的起始设置。究竟要分多少个写分片、容纳多少积压消息，应结合消息频率、包长、网络和资源占用实测。

```go
server := ws.NewServer(
    ws.WithReadLimit(16 << 10),
    ws.WithWriteQueueSize(32),
    ws.WithWriteTimeout(5*time.Second),
    ws.WithPingInterval(20*time.Second),
    ws.WithPongTimeout(60*time.Second),
    ws.WithHeartbeatSweepInterval(time.Second),
)
```

## Connection 与消息

[发送和关闭](../../sinking-websocket/connection.go) · [消息和结果类型](../../sinking-websocket/types.go) · [错误定义](../../sinking-websocket/errors.go)

| 方法 | 说明 |
| --- | --- |
| `ID() string` | 读出固定 ID 或解析器的返回值 |
| `Request() *http.Request` | 获取本次握手对应的请求，适合从 `Context()` 读取已验证的业务信息 |
| `Done() <-chan struct{}` | 本地连接关闭时关闭这个通道，适合让相关后台工作退出 |
| `Closed() bool` | 当前是否已关闭。检查之后状态仍可能改变，发送时仍要处理错误 |
| `Close() error` | 只执行一次实际关闭。释放等待队列、唤醒等待入队者、关闭 Done、注销心跳并关闭底层连接 |

业务回调收到的 `ws.Message` 包含 `Type int` 和 `Payload []byte` 两个字段。消息类型常量有 `TextMessage`、`BinaryMessage`、`CloseMessage`、`PingMessage` 和 `PongMessage`。读循环把控制帧分发到相应的控制回调。

| 消息内容 | 等待队列有空位 | 队列满时立即返回 |
| --- | --- | --- |
| 文本或二进制 | `Send(messageType, payload)` | `TrySend(messageType, payload)` |
| JSON 文本 | `SendJSON(value)` | `TrySendJSON(value)` |
| 预先准备的消息 | `SendPrepared(message)` | `TrySendPrepared(message)` |

- 六个发送方法都返回 `error`。连接已经关闭时可用 `errors.Is(err, ws.ErrConnectionClosed)` 判断。右列遇到满队列时返回 `ws.ErrSendQueueFull`。
- 普通消息入队前会复制字节切片。JSON 方法先执行 `json.Marshal`，编码失败直接返回错误。预构建消息来自 `ws.PrepareMessage(messageType, payload)`，必须先检查它返回的错误。
- 对同一条连接，调度器按实际入队顺序写出业务消息。多个协程同时调用时，有业务顺序要求的消息应先在业务层排好顺序。
- 队列满时 `Send` 会在调用方等待。写超时只限制底层单次网络写入，无法作为入队超时使用。

## Registry 与广播

[实现](../../sinking-websocket/registry.go) · [完整推送流程](push.md)

| 方法 | 说明 |
| --- | --- |
| `ws.NewRegistry()` | 创建进程内的分片注册表 |
| `Store(id, c)` | 保存连接。同键对应不同连接时关闭被替换的连接。传入 nil 等同于删除 |
| `Load(id)` | 返回 `(*ws.Connection, bool)` |
| `Len()` | 返回当前注册条目数 |
| `Delete(id)` | 删除并关闭当前连接。键不存在时也返回 true |
| `DeleteIfMatch(id, c)` | 只有同一个连接指针才删除。传入 nil 或当前指针不同返回 false，传入非 nil 且键已不存在时返回 true |
| `Range(visitor)` | 回调签名为 `func(string, *ws.Connection) bool`，遍历分片快照，返回 false 停止 |
| `Close()` | 遍历并按指针删除已有连接。不会阻止新的 `Store` |
| `Broadcast(messageType, payload)` | 先准备消息，再广播，返回 `(ws.BroadcastResult, error)` |
| `BroadcastJSON(value)` | 编码一次 JSON，再按文本广播，返回 `(ws.BroadcastResult, error)` |
| `BroadcastPrepared(message)` | 复用已准备的消息，直接返回 `ws.BroadcastResult`。传入 nil 时三项计数都为零 |

广播使用 `TrySendPrepared`。如何理解 `Queued`、`Dropped`、`Closed` 三项计数，见 [广播实测](push.md)。
