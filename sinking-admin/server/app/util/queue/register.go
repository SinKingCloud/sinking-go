package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"sync/atomic"

	"server/global"
)

type client[T any] struct {
	queue    Queue
	name     string
	consumer atomic.Value
	ready    chan struct{}
	done     <-chan struct{}
	once     sync.Once
}

type UnicastClient[T any] struct {
	*client[T]
}

type BroadcastClient[T any] struct {
	*client[T]
}

// SetConsumer 注入业务处理器，支持先初始化队列再初始化服务。
func (c *client[T]) SetConsumer(consumer func(T) error) {
	if consumer != nil {
		c.consumer.Store(consumer)
		c.once.Do(func() { close(c.ready) })
	}
}

func (c *client[T]) consume(msg MqMsg) bool {
	// 已绑定的消费者要处理完停机前领取的消息，未绑定时允许退出。
	select {
	case <-c.done:
	case <-c.ready:
	}
	consumer, ok := c.consumer.Load().(func(T) error)
	if !ok {
		return false
	}
	var param T
	if err := json.Unmarshal([]byte(msg.Body), &param); err != nil {
		log.Println(msg.Topic, "解析队列消息失败", err)
		return false
	}
	if err := consumer(param); err != nil {
		if !errors.Is(err, context.Canceled) {
			log.Println(msg.Topic, "处理队列消息失败", err)
		}
		return false
	}
	return true
}

// Stop 停止客户端
func (c *client[T]) Stop() error {
	// Redis 由关闭信号唤醒未绑定的消费者，未处理的消息留在流中等待接管。
	if c.done == nil {
		c.once.Do(func() { close(c.ready) })
	}
	c.queue.Close()
	return nil
}

// Done 停止领取新消息时通知等待中的消费者。
func (c *UnicastClient[T]) Done() <-chan struct{} {
	return c.done
}

// SendUnicastTask 发送单播消息
func (c *UnicastClient[T]) SendUnicastTask(param T) error {
	if c == nil || c.client == nil {
		return errors.New("队列未初始化")
	}
	body, err := json.Marshal(param)
	if err != nil {
		return err
	}
	_, err = c.queue.SendUnicast(c.name, string(body))
	return err
}

// SendBroadcastTask 发送广播消息
func (c *BroadcastClient[T]) SendBroadcastTask(param T) error {
	if c == nil || c.client == nil {
		return errors.New("队列未初始化")
	}
	body, err := json.Marshal(param)
	if err != nil {
		return err
	}
	_, err = c.queue.SendBroadcast(c.name, string(body))
	return err
}

func newClient[T any](queue Queue, name string, producerThreadNum int, consumerThreadNum int, consumer func(T) error) (*client[T], error) {
	if queue == nil || name == "" || producerThreadNum < 1 || consumerThreadNum < 1 {
		return nil, errors.New("队列初始化参数错误")
	}
	c := &client[T]{queue: queue, name: name, ready: make(chan struct{})}
	if r, ok := queue.(*RedisQueue); ok {
		// 每个订阅独立限制并发，共享连接和关闭信号。
		sub := *r
		sub.workers = consumerThreadNum
		c.queue = &sub
		c.done = r.ctx.Done()
	}
	c.SetConsumer(consumer)
	return c, nil
}

// RegisterUnicast 注册单播队列
func RegisterUnicast[T any](queue Queue, name string, producerThreadNum int, consumerThreadNum int, consumer func(T) error) (*UnicastClient[T], error) {
	c, err := newClient(queue, name, producerThreadNum, consumerThreadNum, consumer)
	if err != nil {
		return nil, err
	}
	if err = c.queue.ListenReceiveUnicast(name, c.consume); err != nil {
		return nil, err
	}
	return &UnicastClient[T]{c}, nil
}

// RegisterBroadcast 注册广播队列
func RegisterBroadcast[T any](queue Queue, name string, producerThreadNum int, consumerThreadNum int, consumer func(T) error) (*BroadcastClient[T], error) {
	c, err := newClient(queue, name, producerThreadNum, consumerThreadNum, consumer)
	if err != nil {
		return nil, err
	}
	if err = c.queue.ListenReceiveBroadcast(name, c.consume); err != nil {
		return nil, err
	}
	return &BroadcastClient[T]{c}, nil
}

func newRedisQueue() (Queue, error) {
	if global.App.Redis == nil {
		return nil, errors.New("Redis客户端未初始化")
	}
	return RegisterRedisQueueClient(global.App.Redis.GetClient())
}

// RegisterRedisUnicast 注册 Redis 单播队列
func RegisterRedisUnicast[T any](name string, producerThreadNum int, consumerThreadNum int, consumer func(T) error) (*UnicastClient[T], error) {
	queue, err := newRedisQueue()
	if err != nil {
		return nil, err
	}
	return RegisterUnicast(queue, name, producerThreadNum, consumerThreadNum, consumer)
}

// RegisterRedisBroadcast 注册 Redis 广播队列
func RegisterRedisBroadcast[T any](name string, producerThreadNum int, consumerThreadNum int, consumer func(T) error) (*BroadcastClient[T], error) {
	queue, err := newRedisQueue()
	if err != nil {
		return nil, err
	}
	return RegisterBroadcast(queue, name, producerThreadNum, consumerThreadNum, consumer)
}
