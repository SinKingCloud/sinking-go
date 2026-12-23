package queue

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// SendBroadcast 向所有在线节点发送消息
func (r *RedisQueue) SendBroadcast(topic string, body string) (mqMsg MqMsg, err error) {
	err = r.client.Publish(r.ctx, redisPrefix(r.client)+"broadcast:"+topic, body).Err()
	if err != nil {
		return mqMsg, err
	}
	return MqMsg{RunType: SendBroadcast, Topic: topic, Body: body}, nil
}

// ListenReceiveBroadcast 监听广播消息，Redis 发布订阅仅向在线订阅者投递。
func (r *RedisQueue) ListenReceiveBroadcast(topic string, receiveDo func(mqMsg MqMsg) bool) error {
	if topic == "" || receiveDo == nil {
		return errors.New("队列监听参数错误")
	}
	r.runLock.RLock()
	if err := r.ctx.Err(); err != nil {
		r.runLock.RUnlock()
		return err
	}
	sub := r.client.Subscribe(r.ctx, redisPrefix(r.client)+"broadcast:"+topic)
	// 等待 Redis 确认订阅，再允许业务发出第一条广播。
	if _, err := sub.ReceiveTimeout(r.ctx, 5*time.Second); err != nil {
		_ = sub.Close()
		r.runLock.RUnlock()
		return err
	}
	ch := sub.Channel()
	var workers sync.WaitGroup
	for range r.workers {
		workers.Go(func() {
			for msg := range ch {
				if !receive(receiveDo, MqMsg{RunType: ReceiveBroadcast, Topic: topic, Body: msg.Payload}) {
					log.Println(topic, "消费广播消息失败")
				}
			}
		})
	}
	// 取消订阅后，继续处理已进入本机频道的消息。
	context.AfterFunc(r.ctx, func() {
		_ = sub.Close()
		workers.Wait()
		r.runLock.RUnlock()
	})
	return nil
}
