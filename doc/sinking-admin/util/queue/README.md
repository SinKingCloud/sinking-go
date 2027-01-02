# queue Redis 与 NATS 单播任务和广播通知

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/queue)

Admin 通过 `server/app/util/queue` 在多个实例间传递消息。`queue.driver` 默认为 `redis`，可改为 `nats`。所有业务队列使用同一驱动。更换队列前，请先处理原队列的积压消息，并在各实例同步更新[连接配置](../../operations.md#数据库缓存和队列配置)。

| 场景 | 注册与发送 | 投递方式 |
| --- | --- | --- |
| 一项任务交给一个消费者处理，例如[运行计划任务](../../../../sinking-admin/server/app/queue/task/task.go) | `RegisterUnicast[T]`、`SendUnicastTask(value)` | Redis Streams 或 NATS JetStream，同组消费者分担任务。消息进入本地通道后即尝试确认。 |
| 通知多个订阅者，例如[重载计划任务](../../../../sinking-admin/server/app/queue/reload/reload.go) | `RegisterBroadcast[T]`、`SendBroadcastTask(value)` | Redis Pub/Sub 通知在线订阅者，NATS JetStream 为每个实例创建独立的临时消费者。 |

## 示例

启动时注册一次消费者，保留返回的客户端供后续投递和停机使用。示例中的 `save` 应按通知 ID 去重。队列不会根据业务错误重新投递，下面在回调内记录失败。

```go
package example

import (
	"errors"
	"log"

	"server/app/util/queue"
)

type Notice struct {
	ID int64 `json:"id"`
}

func Subscribe(save func(int64) error) (*queue.UnicastClient[Notice], error) {
	if save == nil {
		return nil, errors.New("缺少通知处理函数")
	}
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	return queue.RegisterUnicast(client, "demo-notice", 1, 2, func(n Notice) error {
		err := save(n.ID)
		if err != nil {
			log.Printf("保存通知 %d 失败 %v", n.ID, err)
		}
		return err
	})
}

func Enqueue(q *queue.UnicastClient[Notice], id int64) error {
	return q.SendUnicastTask(Notice{ID: id})
}
```

## 注册与绑定

- 每个订阅单独调用 [queue.New()](../../../../sinking-admin/server/app/util/queue/config.go) 按配置创建队列客户端。这样停止一个订阅时，不会关闭其他订阅。
- `queue.RegisterUnicast` 和 `queue.RegisterBroadcast` 的参数依次为 `client queue.Queue`、`topicName string`、`producerThreadNum int`、`consumerThreadNum int`、`consumerFunc func(T) error`。返回单播或广播客户端及错误。
- **Redis** 使用 [bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 初始化的共享客户端。单播需要 `XAUTOCLAIM`，要求 Redis 6.2 或更高版本。
- **NATS** 按 URL 复用进程内的连接，各队列独立管理订阅。[连接测试](../../../../sinking-admin/server/app/util/queue/config.go)只查询 JetStream 账户信息。业务启动时创建或复用 `SINKING_QUEUE` 流，覆盖 `SINKING_QUEUE.>` 主题。新流使用文件存储，容量上限 1 GiB，消息最多保留 7 天。缓存、锁和 WebSocket 路由仍需 Redis。
- 主题不能为空，两个协程数必须为正。生产者数量只用于校验。消费者数量决定工作协程数，本地通道容量为该数的 100 倍。通道满时订阅回调会阻塞，多协程不保证完成顺序。
- 注册时就开始监听。需要稍后绑定消费者时，显式指定类型参数并传入 nil。首个 `SetConsumer(fn)` 绑定之前，已领取的消息会等待。参考[队列注册](../../../../sinking-admin/server/app/queue/queue.go)和[任务服务启动](../../../../sinking-admin/server/app/service/task/lifecycle.go)。
- 工具包还提供[内存队列](../../../../sinking-admin/server/app/util/queue/memory.go)，网页安装只提供 Redis 和 NATS 两种选项。

## 单播确认时机

`SendUnicastTask(value)` 将业务对象编码为 JSON。**消息进入本地通道后，泛型订阅回调就返回 true，底层客户端随即尝试确认。**

- **Redis** 将包含业务 JSON 的 `MqMsg` 写入 `stream:<topic>` 的 `body` 字段，例如 `stream:cron-task`。消费组 `unicast-group` 从位置 `0` 创建。每个监听器用随机标识和主题名组成消费者名，先尝试接管空闲至少 1 分钟的待确认消息，再读取本消费者的待确认消息和新消息。`XACK` 只移除该组的待确认记录，Stream 中仍保留原消息。
- **NATS** 将业务 JSON 异步发布到 `SINKING_QUEUE.<topic>`，例如 `SINKING_QUEUE.cron-task`。同一主题的实例加入 `unicast-<topic>` 组，共用持久消费者 `unicast-<topic>-d`。JetStream 等待确认 1 小时，每条消息最多投递 10 次。

工作协程从本地通道取出消息，解码并调用业务函数。解码失败、业务返回错误或 panic 都不会触发自动重试。进程在确认后、处理完成前异常退出，任务也可能丢失。

确认失败时，消息仍可能再次投递。可像[站内信服务](../../../../sinking-admin/server/app/service/user/message.go)一样在发送前分配稳定的业务 ID，并在[写库时去重](../../../../sinking-admin/server/app/repository/user_message/create.go)。需要补偿的操作应由业务层记录处理结果。

## 广播与底层接口

`SendBroadcastTask(value)` 在 Redis 上发布到 `broadcast:<topic>`，订阅者数量为 0 时返回错误。NATS 使用 JetStream，每个实例通过 `DeliverNew` 订阅新消息，临时消费者的不活跃阈值为 5 分钟。

NATS 的单播和广播都通过 `PublishAsync` 异步发送，调用返回时不会等待服务端确认。两者共用 `SINKING_QUEUE.<topic>` 格式，请给不同用途的消息使用不同主题。Admin 和 Sinking-Cloud 的流名相同，应通过独立的 NATS 账户或集群隔离，详见[多实例协作](../../operations.md#多实例如何协作)。

仅发布消息或需要自己控制确认时，可直接使用 `queue.New()` 返回的底层客户端。参考 [WebSocket 转发](../../../../sinking-admin/server/app/queue/socket/socket.go)。

- `SendUnicast(topic, body)` 和 `SendBroadcast(topic, body)` 返回 `(MqMsg, error)`。对接泛型消费者时，`body` 直接传入业务对象的 JSON 字符串。
- `ListenReceiveUnicast(topic, fn)` 和 `ListenReceiveBroadcast(topic, fn)` 接收 `func(MqMsg) bool`。单播和 JetStream 广播在回调返回 true 后尝试确认。Redis Pub/Sub 广播忽略返回值。原始回调自行处理解码和异常。

## 停机

先停止新投递，再按业务依赖调用泛型客户端的 `Stop() error`。它停止订阅、关闭本地通道并等待工作协程排空已入队的消息。请勿在自己的消费回调中调用 `Stop()`。只持有底层队列时调用 `Close()` 关闭当前队列的订阅。所有业务队列停止后，`queue.CloseNats()` 对每个共享连接最多等待 10 秒接收异步发布确认，再执行 `FlushTimeout` 并关闭连接。Redis 连接由 `bootstrap.Close()` 统一释放。

切换驱动时请重启服务。如果在同一进程保留 Redis 连接池，停止队列后立即重新订阅同一主题，旧订阅中尚未返回的阻塞读取可能先取到消息。这些消息要等空闲满 1 分钟后才能由新消费者接管。

[计划任务服务](../../../../sinking-admin/server/app/service/task/lifecycle.go)停机时先停止领取新任务。已开始的任务继续执行，仍在等待互斥锁的任务使用原执行编号重新投递。[业务队列关闭流程](../../../../sinking-admin/server/app/queue/queue.go)等任务处理结束后再停日志队列。源码见[接口与消息](../../../../sinking-admin/server/app/util/queue/queue.go)、[泛型客户端](../../../../sinking-admin/server/app/util/queue/register.go)、[Redis 队列](../../../../sinking-admin/server/app/util/queue/redis.go)和 [NATS 队列](../../../../sinking-admin/server/app/util/queue/nats.go)。
