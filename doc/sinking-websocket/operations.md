# 运行与排障

[返回 WebSocket 指南](README.md) · [上一篇 · 接口与配置](reference.md) · [运行推送示例](push.md)

## 按现象定位

| 现象 | 先检查 | 下一步 |
| --- | --- | --- |
| 连接被拒绝 | 浏览器能否打开 [回显页](http://127.0.0.1:18082/) 或 [通知页](http://127.0.0.1:18083/?id=alice) | 查看服务终端有没有端口占用或进程退出提示 |
| HTTP 页面可打开，握手返回 400 | 连接地址是否为 `ws://主机/ws`，通知示例是否带符合规则的 `?id=alice` | 查看 `WithUpgradeErrorHandler`。普通 HTTP GET 缺少升级请求头，也可能收到 400 |
| 握手返回 403 | 当前页面来源是否符合校验函数要求 | 本机示例从服务自身的 HTTP 页面打开。通过代理访问时，核对页面 Origin 与转发的 Host |
| 使用 HTTPS 页面时握手失败 | 页面与 WebSocket 地址的协议是否匹配 | HTTPS 页面通过 `wss://` 连接，代理把握手转发给 WebSocket 服务 |
| 连接成功但收不到回包 | 是否在等待一个服务不会主动发送的消息 | 回显示例需要先发送内容。通知示例先等待 `ready`，再用 HTTP 接口触发推送 |
| 同一账号的新页面上线后旧页面断开 | 两条连接是否使用了同一个注册表键 | 需要多页面时单独生成每条连接的键，按账号维护关联列表 |
| 大约一分钟后断开 | 客户端是否一直在读，消息回调是否被耗时任务占用 | 观察 Ping、Pong 和断开错误，确认代理的空闲超时 |
| `Dropped` 增长或推送接口返回 429 | 该连接的写队列是否持续积压 | 对实时状态合并更新，对必须送达的通知保留可补读记录 |
| HTTP 服务停了，WebSocket 仍未退出 | 应用是否单独持有并清理升级后的连接 | 停止登记新连接，通知已连接客户端，设置等待上限并清理剩余连接 |

## 如何观察一条连接

可以把这组回调加入 [回显服务](examples/echo/main.go) 的 `ws.NewServer(...)`。示例中只输出事件名、路径和关闭码，便于区分升级前失败与升级后断开。若已有断开回调，记得把原有的注册表清理逻辑放在同一个回调里。同一选项重复传入时后者生效。

```go
ws.WithUpgradeErrorHandler(func(r *http.Request, err error) {
    log.Printf("握手失败 path=%s err=%T", r.URL.Path, err)
}),
ws.WithConnectHandler(func(c *ws.Connection) error {
    log.Print("连接已建立")
    return nil
}),
ws.WithPongHandler(func(c *ws.Connection, payload string) {
    log.Print("收到 Pong")
}),
ws.WithCloseFrameHandler(func(c *ws.Connection, code int, text string) error {
    log.Printf("收到关闭帧 code=%d", code)
    return nil
}),
ws.WithDisconnectHandler(func(c *ws.Connection, err error) {
    if err != nil {
        log.Printf("连接异常结束 err=%T", err)
        return
    }
    log.Print("连接正常结束")
}),
```

1. 从示例目录运行 `go run ./client`。它读到回显后发送 1000 关闭帧，服务端应依次看到建连、关闭帧和正常结束。
2. 再运行 `go run ./client -count 0`，保持连接一分钟左右。默认第一次主动 Ping 约在第 54 秒发送，正常情况下能看到 Pong。
3. 用 `Ctrl+C` 直接结束持续接收的客户端，服务端可能只看到异常断开。网络中断或进程退出时，未必能收到对端的关闭帧。

## 心跳和读循环

服务端收到 Ping 或 Pong 才会延长心跳读取期限，普通文本消息本身不会刷新它。客户端使用 Go 的 `gorilla/websocket` 时，需要持续调用读取方法，让底层库能够处理控制帧。

默认配置下，服务端约每 54 秒发送一次 Ping，读取期限为 60 秒。扫描周期和网络往返都会占用这段余量。遇到短空闲超时的代理时，可将 Ping 间隔调到 20 秒，保持 60 秒读取期限，再结合实际链路观察结果。完整规则见 [心跳参数](reference.md)。

消息回调在这条连接的读循环内同步执行。如果业务包含慢查询或文件处理，可以把任务交给容量有限的工作队列，队列已满时返回明确的繁忙提示。异步任务要保留必要的业务数据，并在准备推送之前检查 `c.Done()` 或直接处理发送错误。

## 写入变慢时如何处理

- 连接按轮询分配给共享的写分片，每个分片依次处理已就绪的连接。一个慢写可能增加同一分片内其他连接的等待时间。先看单次网络写入时间、消息字节数和队列满的频率。
- 实时仪表盘通常只关心最近状态。可以用 `TrySendJSON`，出现 `ErrSendQueueFull` 时暂时保留最新状态，下一次推送时合并发送。
- 同一份消息发给多人时，使用 `BroadcastJSON` 或复用一份 `PreparedMessage`。需要按业务选择哪些连接发送时，参考 [分组推送](push.md)。
- `WithWriteQueueSize` 按消息条数计算。增大队列会让更多消息等待在内存中。选择容量前，先估计每条消息的字节数、同时积压的连接数量与可接受延迟。

每个 `Server` 都会创建自己的后台调度器，当前版本未提供 `Server.Close()`。在创建路由时初始化处理器并复用，避免每次升级请求都重新分配分片和长期运行的协程。

## 停机时按什么顺序处理

[通知示例](examples/notify/main.go) 只用于本地操作演示，按 `Ctrl+C` 会结束进程。需要平滑停机的服务可以参考 [Admin 的 Server 和 Close](../../sinking-admin/server/app/service/socket/server.go)。

1. 停止接收新请求，在连接登记处检查停机状态，处理已进入握手的请求。对已升级的连接保留单独的计数。
2. 等待正在处理的业务消息完成，停止继续向连接投递。
3. 给当前在线连接排入 1001 关闭帧，留出有限等待时间。下面的片段中 `websocket` 来自 `github.com/gorilla/websocket`，`ws` 是当前模块的别名。

   ```go
   payload := websocket.FormatCloseMessage(websocket.CloseGoingAway, "service stopping")
   result, err := registry.Broadcast(ws.CloseMessage, payload)
   if err != nil {
       log.Print(err)
   }
   log.Printf("closing=%d dropped=%d closed=%d", result.Queued, result.Dropped, result.Closed)
   ```

4. 等待断开回调完成，超时后执行 `registry.Close()` 关闭剩余连接。Admin 的实现给客户端留出 3 秒回应时间，然后再等待相关处理函数退出。
5. 最后释放断开回调依赖的缓存、队列和存储连接。单独调用 `Connection.Close()` 会丢弃尚未取走的写队列，无法保证刚刚入队的关闭帧已发出。

## 多个实例如何找到同一用户

一个 `Registry` 只保存当前进程中的连接。用户在节点 A 和节点 B 各打开一个页面时，只遍历 A 的注册表会漏掉 B 的页面。需要跨实例投递时，可把过程分为两步。

1. 按账号或会话判断哪些节点当前持有连接，将消息发送到这些节点。路由应有有效期，节点异常退出后可自动失效。
2. 每个接收节点再查询自己的连接集合，向目标页面投递。需要给同一会话的多个页面推送时，共用一份预构建消息。

仓库内可对照 [Admin 连接索引](../../sinking-admin/server/app/service/socket/connection.go)、[节点路由](../../sinking-admin/server/app/queue/socket/route.go) 和 [本机发送](../../sinking-admin/server/app/service/socket/send.go)。只运行本指南的两个示例时无需配置 Redis。
