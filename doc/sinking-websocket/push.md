# 在线通知 · 从单人推送到广播

[返回 WebSocket 指南](README.md) · [上一篇 · 快速开始](quickstart.md) · [下一篇 · 接口与配置](reference.md)

用两个页面模拟 alice 和 bob。先给 alice 发一条报表通知，再给两个页面广播维护时间。实际代码在 [notify/main.go](examples/notify/main.go) 和 [notify/index.html](examples/notify/index.html)。

## 1. 让两个收件人上线

从仓库根目录启动服务。它使用 18083 端口，可以与回显示例同时运行。

```bash
cd doc/sinking-websocket/examples
go run ./notify
```

在两个标签页里分别打开 [alice](http://127.0.0.1:18083/?id=alice) 和 [bob](http://127.0.0.1:18083/?id=bob)。等两个页面都显示「已登记，等待通知」。页面通过 `/ws?id=alice` 这样的地址握手，服务器在登记后发送 `{"id":"alice","type":"ready"}`。

如果只想用终端，保持服务器运行，**用下面的两个客户端代替浏览器**。每个命令在一个独立终端中运行，均从仓库根目录开始。这里把登记成功的消息也计入收件数。

```bash
cd doc/sinking-websocket/examples
go run ./client -url 'ws://127.0.0.1:18083/ws?id=alice' -send '' -count 3
```

```bash
cd doc/sinking-websocket/examples
go run ./client -url 'ws://127.0.0.1:18083/ws?id=bob' -send '' -count 2
```

这个例子允许自选 ID，并且 HTTP 推送接口仅供本机演示。ID 允许 1 到 32 个英文字母、数字、下划线或连字符。上线前应从已验证的身份中取得收件人标识，并限制调用推送接口的权限。

## 2. 给 alice 发通知

第三个终端中执行 HTTP 请求。这个接口由示例应用实现，使用纯文本请求体。

```bash
curl -i --data-binary '报表已生成' http://127.0.0.1:18083/send/alice
```

返回 HTTP 202 和 `queued`，alice 页面增加一条通知，bob 仍在等待。命令行的 alice 会打印一条 JSON 文本。

```json
{"text":"报表已生成","type":"notice"}
```

试着把收件人换成未上线的账号。

```bash
curl -i --data-binary '报表已生成' http://127.0.0.1:18083/send/nobody
```

此时返回 HTTP 404 和 `offline`。示例不会保存离线消息。

## 3. 给所有人发通知

```bash
curl --data-binary '十分钟后维护' http://127.0.0.1:18083/broadcast
```

只有上述两个客户端在线且队列都有空间时，返回如下统计。

```json
{"Queued":2,"Dropped":0,"Closed":0}
```

两个页面都会收到「十分钟后维护」。命令行客户端达到各自的 `-count` 后会退出。若希望反复测试，改用 `-count 0`。

| 观察到的响应 | 说明 |
| --- | --- |
| 单人请求返回 202 | 消息已经进入目标的写队列 |
| 单人请求返回 404 | 查不到目标，或查询后连接已经关闭 |
| 单人请求返回 429 | 队列已满，本次通知没有排进去 |
| 广播返回 `Queued` | 成功入队的连接数 |
| 广播返回 `Dropped` | 队列满而跳过的连接数，这些连接仍留在注册表 |
| 广播返回 `Closed` | 已关闭或其他入队失败的连接数，随后会按连接指针尝试清理 |
| 任一推送接口返回 400 | 请求体为空白、无法读取、超过 4096 字节或不是有效 UTF-8 |
| 任一推送接口返回 403 | 请求的 `Origin` 未通过示例的本机来源检查 |

## 4. 把登记与推送接到业务中

### 存入连接，断开时只清理自己

`Registry` 在当前进程内用字符串键保存连接。先在创建处理器时构造注册表，HTTP 接口和后台任务共用同一份。

```go
registry := ws.NewRegistry()
socket := ws.NewServer(
    ws.WithConnectionIDResolver(func(r *http.Request) (string, error) {
        id := r.URL.Query().Get("id")
        if id == "" {
            return "", errors.New("missing id")
        }
        return id, nil
    }),
    ws.WithConnectHandler(func(c *ws.Connection) error {
        registry.Store(c.ID(), c)
        return nil
    }),
    ws.WithDisconnectHandler(func(c *ws.Connection, err error) {
        registry.DeleteIfMatch(c.ID(), c)
    }),
)
```

试着再开一个 [alice 页面](http://127.0.0.1:18083/?id=alice)。第二次 `Store("alice", newConn)` 会替换并关闭原连接。旧连接的断开回调可能稍后才执行，`DeleteIfMatch` 会比较连接指针，保留新页面。直接调用 `Delete("alice")` 会把新连接一起关掉。

要让同一账号同时打开多个页面，给每条连接分配唯一键，再单独维护「账号 → 多条连接」的映射。可以参考 Admin 的 [分组与会话索引](../../sinking-admin/server/app/service/socket/connection.go) 和 [按会话发送](../../sinking-admin/server/app/service/socket/send.go)。

### 后台任务完成时按 ID 发送

把下面的函数放进导入了 `errors` 和 `ws` 的文件。调用方可以用 `errors.Is(err, ws.ErrSendQueueFull)` 区分队列满和离线。

```go
func reportReady(registry *ws.Registry, id string) error {
    c, found := registry.Load(id)
    if !found {
        return errors.New("用户离线")
    }
    err := c.TrySendJSON(map[string]string{
        "type": "report",
        "text": "报表已生成",
    })
    if errors.Is(err, ws.ErrConnectionClosed) {
        registry.DeleteIfMatch(id, c)
    }
    return err
}
```

如果消息必须可追溯，可以先把通知写入业务数据库，再把通知 ID 推给页面。页面重连时按最后看到的 ID 查询遗漏记录。这样断线和队列满都有补读途径。

### 批量推送相同内容

一次发给所有连接时，用 `registry.BroadcastJSON(value)` 或 `registry.Broadcast(ws.TextMessage, data)` 即可。两者都会将同一份消息准备好后再遍历连接。

同样的内容要发到多个注册表时，可以先构造一次 `PreparedMessage`，再逐组复用。

```go
func maintenance(groups ...*ws.Registry) error {
    msg, err := ws.PrepareMessage(ws.TextMessage, []byte("十分钟后维护"))
    if err != nil {
        return err
    }
    for _, group := range groups {
        result := group.BroadcastPrepared(msg)
        log.Printf("queued=%d dropped=%d closed=%d",
            result.Queued, result.Dropped, result.Closed)
    }
    return nil
}
```

只发给满足条件的连接时，用 `Range`。下例只发送给键名以 `team-a/` 开头的连接，要求登记时采用 `team-a/连接ID` 这样的键。示例服务使用昵称作键，直接套用这个前缀会匹配不到人。

```go
func notifyTeam(registry *ws.Registry) error {
    msg, err := ws.PrepareMessage(ws.TextMessage, []byte("请查看周报"))
    if err != nil {
        return err
    }
    registry.Range(func(id string, c *ws.Connection) bool {
        if !strings.HasPrefix(id, "team-a/") {
            return true
        }
        err := c.TrySendPrepared(msg)
        switch {
        case errors.Is(err, ws.ErrConnectionClosed):
            registry.DeleteIfMatch(id, c)
        case errors.Is(err, ws.ErrSendQueueFull):
            log.Print("本次通知跳过一个慢连接")
        case err != nil:
            log.Print(err)
        }
        return true
    })
    return nil
}
```

`Range` 在每个分片内取快照，释放读锁后调用访问函数，允许在回调里删除条目。返回 `false` 可以提前结束。并发上下线时，各分片看到的连接可能来自不同时间点。
