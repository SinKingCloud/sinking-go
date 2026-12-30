# queue 进程内单播与广播

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/queue)

使用 `server/app/util/queue` 在同一进程中异步处理消息。单播随机选择一个监听器，广播向每个监听器尝试发送一份。消息只保存在内存中，进程退出后不会恢复。项目的[集群同步任务](../../../../sinking-consul/server/app/service/task/task.go) 使用单播队列并行处理不同节点的同步请求。

## 示例

`SendUnicastTask` 没有返回值。示例用单独的通道等待消费者发回结果，最后调用 `Stop` 等待队列结束。

```go
package example

import (
	"fmt"
	"time"

	"server/app/util/queue"
)

type Notice struct {
	ID int64 `json:"id"`
}

func Deliver() error {
	done := make(chan int64, 1)
	q, err := queue.RegisterMemoryUnicast("demo-notice", 1, 2, func(n Notice) error {
		done <- n.ID
		return nil
	})
	if err != nil {
		return err
	}
	defer q.Stop()

	q.SendUnicastTask(Notice{ID: 42})
	select {
	case id := <-done:
		fmt.Println("已处理通知", id)
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("等待通知处理超时")
	}
}
```

## 注册泛型客户端

| 入口 | 发送方法 | 队列归属 |
| --- | --- | --- |
| `RegisterMemoryUnicast[T]` | `SendUnicastTask(value)` | 每次注册创建独立的内存队列。 |
| `RegisterMemoryBroadcast[T]` | `SendBroadcastTask(value)` | 每次注册创建独立的内存队列。 |
| `RegisterUnicast[T]` / `RegisterBroadcast[T]` | 与相应模式一致 | 先传入一个非 nil 的 `Queue`，可在同一队列上注册多个监听器。 |

公共参数依次是 `topicName string`、`producerThreadNum int`、`consumerThreadNum int`、`consumerFunc func(T) error`。注册返回 `*UnicastClient[T]` 或 `*BroadcastClient[T]` 和错误。主题不能为空，两个协程数都必须为正，请在注册时提供有效的回调。

生产者数量只用于参数校验。发送方法在调用方把 `T` 编码成 JSON，消费者解码后调用业务函数，结构体字段需要导出。每个泛型客户端启动指定数量的消费协程，本地消费通道容量为协程数乘以 100。通道满时监听器会等待，多协程下不保证处理完成的顺序。

**同名主题只有在同一个队列实例中才互通。** 要让多个消费者收到同一份广播，先调用 `RegisterMemoryQueueClient()`，再将得到的同一个 `Queue` 作为首个参数传给多次 `RegisterBroadcast` 调用。单播和广播的监听器分别管理。

## 底层投递与失败处理

`RegisterMemoryQueueClient()` 返回 `(Queue, error)`。底层接口直接处理字符串，适用于需要检查投递错误或自行编解码的场景。

- `ListenReceiveUnicast(topic, fn)` 和 `ListenReceiveBroadcast(topic, fn)` 返回注册错误。每次注册创建独立监听通道，容量为 10,000 条。回调 `func(MqMsg) bool` 可读取 `Topic`、`Body` 和 `RunType`。内存实现忽略返回值，返回 false 不会重投。
- `SendUnicast(topic, body)` 返回 `(MqMsg, error)`。随机选中的监听通道已满时直接报错，不尝试其他监听器。
- `SendBroadcast(topic, body)` 也返回 `(MqMsg, error)`。广播跳过已满的通道，即使全部跳过也可能返回 nil。两种模式在没有对应订阅或队列关闭时都会报错。
- 泛型发送方法不返回序列化或投递错误。消费端忽略解码失败和业务返回的错误，工作协程通过 `Try` 捕获 panic 后跳过该条消息。[集群同步](../../../../sinking-consul/server/app/service/task/sync.go) 由定时任务在下一个周期重新发起，队列不会自动重投。底层监听回调要自行处理异常。

## 停机

先停止投递，再调用泛型客户端的 `Stop() error`。它先关闭底层队列并等待监听器转发完缓冲消息，再关闭本地消费通道，等待所有工作协程退出。重复调用只执行一次。示例中的 2 秒只限制等待结果的时间，`Stop` 本身没有超时，避免在自己的消费者中调用。

直接持有底层队列时用 `Close()` 关闭。多个泛型客户端共用同一个 `Queue` 时，停止任意一个都会关闭共享队列。仍需逐个调用其他客户端的 `Stop()`，以释放各自的工作协程。

源码见 [接口与消息](../../../../sinking-consul/server/app/util/queue/queue.go)、[泛型客户端](../../../../sinking-consul/server/app/util/queue/register.go) 和 [内存队列](../../../../sinking-consul/server/app/util/queue/memory.go)。
