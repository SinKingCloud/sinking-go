# Sinking-WebSocket

Sinking-WebSocket 是基于 `gorilla/websocket` 的 Go 服务端组件，可以直接挂到 `net/http` 路由。适合在线通知、实时状态更新和多客户端消息广播。

组件负责握手、心跳和连接生命周期，通过分片调度器按连接串行写出消息。应用可以按 ID 管理连接，选择定向发送、分组推送或全量广播，并查看消息排队和丢弃数量。

[使用文档](../doc/sinking-websocket/README.md)
