# job 进程内批量任务

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/job)

从 `server/app/util/job` 导入。`Task` 用一个生产者向无缓冲通道发送数据，由多个消费者并行处理。

**当前版本的 `Task.Run()` 在生产结束后无法正常返回。** 需要处理完一批数据并等待退出时，可使用下方的 [queue](../queue/README.md) 内存单播示例。

## 配置 Task

用 `&job.Task{}` 创建对象。三个设置方法都返回原来的 `*Task`，请在启动前配置完毕。

| 方法 | 行为 |
| --- | --- |
| `SetThread(n int)` | 设置 `Thread` 个消费协程。默认值为 0，未校验正负，需显式指定正整数。 |
| `SetProducer(fn func(chan interface{}))` | 设置生产者。`Run` 在调用方所在协程同步调用它，每次发送一个值。 |
| `SetConsumer(fn func(interface{}))` | 设置消费回调。不同协程可同时调用，接收顺序和完成顺序可能不同。`nil` 数据会被跳过。 |
| `Run()` | 创建消费协程后调用生产者，然后发送一个 `nil` 并等待全部消费协程退出。没有错误返回值、取消或超时接口。 |

[当前实现](../../../../sinking-consul/server/app/util/job/task.go)中的消费协程通过 `for ... range` 读取通道，只有通道关闭并读完后才退出。发送 `nil` 只会让一个消费者跳过该值，随后所有消费者仍会等待新数据，`Run` 会阻塞在 `Wait`。如果 `Thread <= 0`，第一次发送就会阻塞。生产者自行关闭通道会导致 `Run` 随后向已关闭的通道发送 `nil`，触发 panic。

## 批量处理名称

`NameTask` 仅展示原接口的配置方式。实际处理可直接调用 `ProcessNames`，它为本批次单独创建内存队列，先注册 4 个消费者，再逐项发送。函数返回前会关闭队列并等待已接收的数据处理完毕。

```go
package example

import (
	"server/app/util/job"
	"server/app/util/queue"
)

func NameTask(names []string, handle func(string)) *job.Task {
	return (&job.Task{}).SetThread(4).
		SetProducer(func(out chan interface{}) {
			for _, name := range names {
				out <- name
			}
		}).
		SetConsumer(func(value interface{}) {
			handle(value.(string))
		})
}

func ProcessNames(names []string, handle func(string)) error {
	q, err := queue.RegisterMemoryQueueClient()
	if err != nil {
		return err
	}
	defer q.Close()

	const topic = "names"
	for range 4 {
		err := q.ListenReceiveUnicast(topic, func(msg queue.MqMsg) bool {
			handle(msg.Body)
			return true
		})
		if err != nil {
			return err
		}
	}
	for _, name := range names {
		if _, err := q.SendUnicast(topic, name); err != nil {
			return err
		}
	}
	return nil
}
```

请传入非空、可并发调用的 `handle`，共享写入要做好同步。内存单播将每条消息随机交给一个监听器，队列满时发送会失败。示例遇到发送错误即停止投递，已处理的内容不会回滚。回调返回的布尔值不触发重试，业务错误需要单独记录。实现见 [memory.go](../../../../sinking-consul/server/app/util/queue/memory.go)。
