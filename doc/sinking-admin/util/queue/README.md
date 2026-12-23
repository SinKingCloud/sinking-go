# queue Redis 单播任务与广播通知

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/queue)

Admin 通过 `server/app/util/queue` 注册 Redis 队列，在多个实例间传递消息。先由 [bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 初始化共享 [Redis 客户端](../redis/README.md)。单播使用 Redis Streams 的 `XAUTOCLAIM`，需要 Redis 6.2 或更高版本。

| 场景 | 注册与发送 | 投递方式 |
| --- | --- | --- |
| 一项任务交给一个消费者处理，例如[运行计划任务](../../../../sinking-admin/server/app/queue/task/task.go) | `RegisterRedisUnicast[T]`、`SendUnicastTask(value)` | 写入 Stream，同组消费者分担任务。消息进入本地通道后即尝试确认。 |
| 通知在线订阅者，例如[重载计划任务](../../../../sinking-admin/server/app/queue/reload/reload.go) | `RegisterRedisBroadcast[T]`、`SendBroadcastTask(value)` | 通过 Pub/Sub 实时发布。离线期间的消息不会补发。 |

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
	return queue.RegisterRedisUnicast("demo-notice", 1, 2, func(n Notice) error {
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

- 两个 Redis 注册方法都直接调用 `global.App.Redis.GetClient()`，需要先完成缓存初始化。参数依次为 `topicName string`、`producerThreadNum int`、`consumerThreadNum int`、`consumerFunc func(T) error`。返回单播或广播客户端及错误。
- 主题不能为空，两个协程数必须为正。生产者数量只用于校验。消费者数量决定工作协程数，本地通道容量为该数的 100 倍。通道满时订阅回调会阻塞，多协程不保证完成顺序。
- 注册时就开始监听。需要稍后绑定消费者时，显式指定类型参数并传入 nil。首个 `SetConsumer(fn)` 绑定之前，已领取的消息会等待。参考[队列注册](../../../../sinking-admin/server/app/queue/queue.go)和[任务服务启动](../../../../sinking-admin/server/app/service/task/lifecycle.go)。
- 工具包还提供[内存队列](../../../../sinking-admin/server/app/util/queue/memory.go)，Admin 的业务队列只注册 Redis。

## 单播确认时机

1. `SendUnicastTask(value)` 将业务对象编码为 JSON，放入 `MqMsg.Body`。Redis 把整个 `MqMsg` 的 JSON 写入 `stream:<topic>` 的 `body` 字段。例如计划任务使用 `stream:cron-task`。
2. 消费组 `unicast-group` 从位置 `0` 创建。每个监听器用随机标识和主题名组成消费者名。监听器先尝试接管空闲至少 1 分钟的待确认消息，再读取本消费者的待确认消息和新消息。
3. **消息进入本地通道后，泛型订阅回调就返回 true，Redis 客户端随即尝试执行 `XACK`。** 确认只移除该消费组的待确认记录，Stream 中仍保留原消息。队列不会自动删除或裁剪历史记录。
4. 工作协程从本地通道取出消息，解码并调用业务函数。解码失败、业务返回错误或 panic 都不会触发自动重试。进程在确认后、处理完成前异常退出，任务也可能丢失。

确认失败时，消息仍可能再次投递。可像[站内信服务](../../../../sinking-admin/server/app/service/user/message.go)一样在发送前分配稳定的业务 ID，并在[写库时去重](../../../../sinking-admin/server/app/repository/user_message/create.go)。需要补偿的操作应由业务层记录处理结果。

## 广播与底层接口

`SendBroadcastTask(value)` 将业务 JSON 发往 `broadcast:<topic>`。Redis Pub/Sub 跨逻辑库可见，不同环境共用 Redis 时，单独切换 `redis.db` 无法隔离同名广播。监听方法返回时尚未等待 Redis 确认订阅，发布命令返回的订阅者数量为 0 时发送方法会返回错误。

仅发布消息或需要自己控制确认时，使用 `queue.RegisterRedisQueueClient(global.App.Redis.GetClient())` 获取 `(Queue, error)`。参考 [WebSocket 转发](../../../../sinking-admin/server/app/queue/socket/socket.go)。

- `SendUnicast(topic, body)` 和 `SendBroadcast(topic, body)` 返回 `(MqMsg, error)`。对接泛型消费者时，`body` 直接传入业务对象的 JSON 字符串。
- `ListenReceiveUnicast(topic, fn)` 和 `ListenReceiveBroadcast(topic, fn)` 接收 `func(MqMsg) bool`。单播在回调返回 true 后尝试确认，广播忽略返回值。原始回调自行处理解码和异常。

## 停机

先停止新投递，再按业务依赖调用泛型客户端的 `Stop() error`。它停止订阅、关闭本地通道并等待工作协程排空已入队的消息。请勿在自己的消费回调中调用 `Stop()`。只持有底层队列时调用 `Close()`，它取消监听并关闭订阅，共享的 Redis 连接仍由应用释放。

[计划任务服务](../../../../sinking-admin/server/app/service/task/lifecycle.go)停机时先停止领取新任务。已开始的任务继续执行，仍在等待互斥锁的任务使用原执行编号重新投递。[业务队列关闭流程](../../../../sinking-admin/server/app/queue/queue.go)等任务处理结束后再停日志队列。源码见[接口与消息](../../../../sinking-admin/server/app/util/queue/queue.go)、[泛型客户端](../../../../sinking-admin/server/app/util/queue/register.go)和 [Redis 队列](../../../../sinking-admin/server/app/util/queue/redis.go)。
