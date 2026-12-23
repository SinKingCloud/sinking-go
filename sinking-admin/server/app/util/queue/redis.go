package queue

import (
	"context"
	"errors"
	"log"
	"server/global"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client  redis.UniversalClient
	prefix  string
	ctx     context.Context
	cancel  context.CancelFunc
	idle    time.Duration
	workers int
	runLock *sync.RWMutex
}

// RegisterRedisQueueClient 注册队列，共享业务 Redis 连接。
func RegisterRedisQueueClient() (Queue, error) {
	if global.App.Redis == nil || global.App.Redis.GetClient() == nil {
		return nil, errors.New("Redis客户端未初始化")
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &RedisQueue{
		client:  global.App.Redis.GetClient(),
		prefix:  redisPrefix(),
		ctx:     ctx,
		cancel:  cancel,
		idle:    30 * time.Second,
		workers: 1,
		runLock: &sync.RWMutex{},
	}, nil
}

// Redis 的发布订阅不区分数据库，频道名需要包含库号。
func redisPrefix() string {
	return "sinking-admin:" + strconv.FormatInt(global.App.Redis.GetDb(), 10) + ":"
}

func receive(receiveDo func(MqMsg) bool, msg MqMsg) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			log.Println(msg.Topic, "消费消息异常", e)
		}
	}()
	return receiveDo(msg)
}

// Close 停止领取新消息，等待执行业务及确认消息完成，不关闭共享连接。
func (r *RedisQueue) Close() {
	r.cancel()
	r.runLock.Lock()
	r.runLock.Unlock()
}
