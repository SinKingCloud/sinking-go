# queue Redis 单播任务与广播通知

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/queue)

使用 `server/app/util/queue` 在多个 Admin 实例之间传递消息。先由 [bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 初始化共享 [Redis 客户端](../redis/README.md)。单播使用 Redis Streams 的 `XAUTOCLAIM`，需要 Redis 6.2 或更高版本。

| 场景 | 注册与发送 | 投递方式 |
| --- | --- | --- |
| 一项任务交给一个消费者处理，例如[运行计划任务](../../../../sinking-admin/server/app/queue/task/task.go) | `RegisterRedisUnicast[T]`、`SendUnicastTask(value)` | 写入 Stream，同组消费者分担任务。处理成功后确认，失败可以重投。 |
| 通知在线订阅者，例如[重载计划任务](../../../../sinking-admin/server/app/queue/reload/reload.go) | `RegisterRedisBroadcast[T]`、`SendBroadcastTask(value)` | 通过 Pub/Sub 实时发布。离线期间的消息不会补发。 |

## 示例

启动时注册一次消费者，保留返回的客户端供后续投递和停机使用。示例中的 `save` 应按通知 ID 去重，完成实际处理后再返回结果。

```go
package example

import (
	"errors"

	"server/app/util/queue"
)

type Notice struct {
	ID int64 `json:"id"`
}

func Subscribe(save func(int64) error) (*queue.UnicastClient[Notice], error) {
	if save == nil {
		return nil, errors.New("缺少通知处理函数")
	}
	return queue.RegisterRedisUnicast("demo-notice", 1, 2, func(n Notice) error {
		return save(n.ID)
	})
}

func Enqueue(q *queue.UnicastClient[Notice], id int64) error {
	return q.SendUnicastTask(Notice{ID: id})
}
```

## 注册与绑定

- 注册参数依次是 `name string`、`producerThreadNum int`、`consumerThreadNum int`、`consumer func(T) error`，返回 `*UnicastClient[T]` 或 `*BroadcastClient[T]` 和错误。主题不能为空，两个协程数必须为正，`global.App.Redis` 未初始化时返回错误。
- 生产者数量只用于参数校验，发送在调用方执行。消费者数量限制每个订阅的并发处理数，多协程不保证完成顺序。同一广播订阅中的多个协程分担消息，每个在线订阅各收到一份。
- 消息体按 JSON 编解码，结构体字段需导出。两个发送方法都返回 `error`，返回 nil 表示发布命令成功，业务可能尚未执行。广播即使没有在线订阅者也可能返回 nil。
- 客户端注册时就开始监听。需要先构造服务时可显式指定类型参数并传入 nil，稍后用 `SetConsumer(fn)` 绑定。绑定前已领取的消息会等待，传 nil 不会解除已有绑定。参考 [队列注册](../../../../sinking-admin/server/app/queue/queue.go) 和 [任务服务启动](../../../../sinking-admin/server/app/service/task/lifecycle.go)。

## Redis Cluster 中的队列键

[单机与集群](../../operations.md#mysql-和-redis-节点配置)使用相同的队列接口。Redis Cluster 运行多键 Lua 脚本时，所有键必须落在同一槽位。单播队列把主题名放在花括号内作为哈希标签，死信流和调度去重键沿用同一标签。例如主题 `cron-task` 对应以下键。

| 用途 | 键名示例 |
| --- | --- |
| 任务流 | `sinking-admin:0:stream:{cron-task}` |
| 死信流 | `sinking-admin:0:stream:{cron-task}:dead` |
| 调度去重键前缀 | `sinking-admin:0:stream:{cron-task}:once:` |

[任务入队脚本](../../../../sinking-admin/server/app/util/redis/stream.go)同时操作任务流和调度去重键，[消费确认脚本](../../../../sinking-admin/server/app/util/queue/unicast.go)同时操作任务流和死信流。自定义主题时只传 `cron-task` 这样的名称，由队列工具添加前缀和花括号。

## 单播确认与重试

1. `RedisStreamName(topic)` 生成流名，例如 `sinking-admin:0:stream:{demo-notice}`。发送时把 JSON 放入 `body` 字段。监听时从位置 `0` 创建或复用 `admin` 消费组，每次订阅使用随机消费者名。
2. 有空闲处理名额时，先用 `XAUTOCLAIM` 尝试接管空闲至少 30 秒的待确认消息，再用 `XREADGROUP` 读取新消息，单次阻塞最多 1 秒。正在处理的任务每 10 秒尝试刷新空闲时间。
3. 回调返回 nil 后，Lua 脚本校验当前消费者，再执行 `XACK` 和 `XDEL`。解码失败、回调返回错误或发生 panic 都按失败处理。正常运行时，投递次数不足 3 次的失败消息留待接管。
4. 处理失败时，如果 Redis 记录的投递次数已达 3 次（含本次），脚本会将原始 `id` 和 `body` 写入死信流，再确认并删除原消息。死信流名为原流名加 `:dead`，使用 `MAXLEN ~ 1000` 近似裁剪。接管也会增加投递计数。

如果业务已完成而确认失败，消息仍可能被重新投递。可像 [站内信服务](../../../../sinking-admin/server/app/service/user/message.go) 一样在发送前分配稳定的业务 ID，并在[写库时去重](../../../../sinking-admin/server/app/repository/user_message/create.go)。

## 广播与底层接口

广播频道名如 `sinking-admin:0:broadcast:demo-reload`。Redis 发布订阅跨逻辑库可见，频道名包含库号以隔离不同部署。[队列前缀](../../../../sinking-admin/server/app/util/queue/redis.go)通过 `client.GetDb()` 获取库号，Redis Cluster 固定使用 0。注册广播时最多等待 5 秒确认订阅。回调失败会记录日志，不重试。

仅发布消息或需要原始字符串时，使用 `RegisterRedisQueueClient()` 获取 `(Queue, error)`。队列内部复用启动时创建的 Redis 连接池，见 [WebSocket 转发](../../../../sinking-admin/server/app/queue/socket/socket.go)。

- `SendUnicast(topic, body)` 和 `SendBroadcast(topic, body)` 返回 `(MqMsg, error)`。发送给泛型消费者时，`body` 直接传业务对象的 JSON 字符串。
- `ListenReceiveUnicast(topic, fn)` 和 `ListenReceiveBroadcast(topic, fn)` 接收 `func(MqMsg) bool` 并返回注册错误。`MqMsg` 包含 `Topic`、`Body` 和 `RunType`。单播回调返回 true 后才确认，广播回调返回 false 仅记录失败。
- 已有 `Queue` 可作为首个参数传给 `RegisterUnicast[T]` 或 `RegisterBroadcast[T]`，其余参数与上面一致。共用同一个 `RedisQueue` 的订阅共享关闭信号，停止其中一个会影响其余订阅。

## 停机

先停止新投递，再按业务依赖调用泛型客户端的 `Stop() error` 或底层队列的 `Close()`。例如 [业务队列关闭流程](../../../../sinking-admin/server/app/queue/queue.go) 先停任务队列，等任务处理完成再停日志队列，最后由应用释放 Redis 连接。

单播的 `Done()` 在停止领取新消息时关闭。尚未开始业务的消费者可监听该信号并返回 `context.Canceled`，让消息留在流中待接管，见 [任务等锁逻辑](../../../../sinking-admin/server/app/service/task/queue.go)。停止操作会等待已领取的任务、确认操作及本机广播通道内的消息处理结束，不关闭共享 Redis 连接。等待没有超时限制，请勿在自己的消费回调中调用 `Stop()`。

源码见 [接口与消息](../../../../sinking-admin/server/app/util/queue/queue.go)、[泛型客户端](../../../../sinking-admin/server/app/util/queue/register.go)、[Redis 连接](../../../../sinking-admin/server/app/util/queue/redis.go)、[单播](../../../../sinking-admin/server/app/util/queue/unicast.go) 和 [广播](../../../../sinking-admin/server/app/util/queue/broadcast.go)。
