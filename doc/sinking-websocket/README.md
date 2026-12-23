# Sinking-WebSocket 使用指南

[返回文档库](../README.md) · [项目介绍](../../sinking-websocket/README.md) · [示例代码](examples/)

一个客户端连接后，怎样把消息原样发回去？两个页面都在线时，怎样只通知其中一个？这里用两个独立运行的 Go 服务演示这两种用法。示例只监听本机，浏览器和命令行都能验证，无需数据库或消息队列。

| 想完成的操作 | 打开文档 | 对照代码 |
| --- | --- | --- |
| 第一次启动 WebSocket 服务，发送第一条消息 | [快速开始](quickstart.md) | [回显服务](examples/echo/main.go) · [Go 客户端](examples/client/main.go) |
| 按 ID 推送、广播、重连替换、复用消息 | [在线通知](push.md) | [推送服务](examples/notify/main.go) |
| 选择回调、超时、队列和缓冲区参数 | [接口与配置](reference.md) | [选项定义](../../sinking-websocket/options.go) |
| 处理断线、慢客户端、多实例和停机 | [运行与排障](operations.md) | [Admin 的 WebSocket 服务](../../sinking-admin/server/app/service/socket/server.go) |
| 通过 HTTP 框架代理 WebSocket | [Sinking-Web 的反向代理示例](../sinking-web/deployment.md) | [回显服务](examples/echo/main.go) |

## 先看到结果

安装 Go 1.22 或更高版本，在仓库根目录执行以下命令。首次运行需要能下载 `github.com/gorilla/websocket`，也可以使用已有 Go 模块缓存。

```bash
cd doc/sinking-websocket/examples
go run ./echo
```

打开 [本机回显页](http://127.0.0.1:18082/)，点击「发送」。页面上出现相同的发送内容和接收内容，说明连接和双向收发正常。按 `Ctrl+C` 结束服务。[快速开始](quickstart.md) 还提供了纯命令行验证方法。

## 四个常用类型

| 类型 | 负责什么 | 何时创建或获取 |
| --- | --- | --- |
| [Server](../../sinking-websocket/server.go) | HTTP 升级、读取消息、调用回调、心跳与写调度 | 创建路由时调用 `ws.NewServer(...)`，供后续请求共用 |
| [Connection](../../sinking-websocket/connection.go) | 代表一条连接，提供发送、关闭和结束通知 | 在建连、消息和断开回调里获取 |
| [Message](../../sinking-websocket/types.go) | 一次消息的 `Type` 和 `Payload` | 读到一条完整的文本或二进制消息时传入消息回调 |
| [Registry](../../sinking-websocket/registry.go) | 用 ID 查找连接、替换连接、遍历和广播 | 需要从回调外推送消息时创建，按应用需求分组 |

一条消息通常会经过「应用调用发送方法 → 进入这条连接的队列 → 调度器写入网络 → 客户端处理」。**发送方法成功或广播返回 `Queued` 只代表已入队。** 需要确认收件人看过通知时，应在自己的消息协议里设计回执。
