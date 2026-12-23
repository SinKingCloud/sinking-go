package queue

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const groupName = "admin"

// 操作前校验消息的当前消费者，防止旧节点恢复后确认已被接管的任务。
// JUSTID 只刷新空闲时间，不增加投递次数。连续三次失败后保留到死信队列。
var updateMessage = redis.NewScript(`
	local pending = redis.call("XPENDING", KEYS[1], ARGV[1], ARGV[3], ARGV[3], 1)
	if #pending == 0 or pending[1][2] ~= ARGV[2] then
		return 0
	end
	if ARGV[4] == "renew" then
		redis.call("XCLAIM", KEYS[1], ARGV[1], ARGV[2], 0, ARGV[3], "JUSTID")
		return 1
	end
	if ARGV[4] == "failed" then
		if pending[1][4] < 3 then
			return 0
		end
		redis.call("XADD", KEYS[2], "MAXLEN", "~", 1000, "*", "id", ARGV[3], "body", ARGV[5])
	end
	redis.call("XACK", KEYS[1], ARGV[1], ARGV[3])
	return redis.call("XDEL", KEYS[1], ARGV[3])
`)

type subscription struct {
	*RedisQueue
	topic     string
	stream    string
	consumer  string
	receiveDo func(MqMsg) bool
}

// RedisStreamName 获取单播队列的 Redis 流名称。
func RedisStreamName(topic string) string {
	return streamName(redisPrefix(), topic)
}

func streamName(prefix, topic string) string {
	// 主流、死信流和调度标记共用主题标签，保证 Lua 脚本涉及的键在同一个槽位。
	return prefix + "stream:{" + topic + "}"
}

// SendUnicast 先将消息写入 Redis Stream，由同组中的一个节点处理。
func (r *RedisQueue) SendUnicast(topic string, body string) (mqMsg MqMsg, err error) {
	err = r.client.XAdd(r.ctx, &redis.XAddArgs{
		Stream: streamName(r.prefix, topic),
		Values: map[string]interface{}{"body": body},
	}).Err()
	if err != nil {
		return mqMsg, err
	}
	return MqMsg{RunType: SendUnicast, Topic: topic, Body: body}, nil
}

// ListenReceiveUnicast 监听单播消息，回调成功后确认。
func (r *RedisQueue) ListenReceiveUnicast(topic string, receiveDo func(mqMsg MqMsg) bool) error {
	if topic == "" || receiveDo == nil {
		return errors.New("队列监听参数错误")
	}
	s := &subscription{
		RedisQueue: r,
		topic:      topic,
		stream:     streamName(r.prefix, topic),
		consumer:   rand.Text(),
		receiveDo:  receiveDo,
	}
	// 在启动读取协程前登记，避免刚开始监听时 Close 提前返回。
	r.runLock.RLock()
	if err := r.ctx.Err(); err != nil {
		r.runLock.RUnlock()
		return err
	}
	if err := s.createGroup(); err != nil {
		r.runLock.RUnlock()
		return err
	}
	go s.listen()
	return nil
}

func (s *subscription) createGroup() error {
	err := s.client.XGroupCreateMkStream(s.ctx, s.stream, groupName, "0").Err()
	if redis.HasErrorPrefix(err, "BUSYGROUP") {
		return nil
	}
	return err
}

// listen 每个队列只占用一条阻塞读连接，有空闲处理名额才领取下一条消息。
func (s *subscription) listen() {
	// 取消上下文后，Redis 中已阻塞的读取仍可能领到最后一条消息。
	defer s.runLock.RUnlock()
	var workers sync.WaitGroup
	defer workers.Wait()
	slots := make(chan struct{}, s.workers)
	cursor := "0-0"
	for s.ctx.Err() == nil {
		select {
		case <-s.ctx.Done():
			return
		case slots <- struct{}{}:
		}
		msg, err := s.read(&cursor)
		if err != nil {
			<-slots
			if errors.Is(err, redis.Nil) {
				continue
			}
			if s.ctx.Err() != nil || errors.Is(err, redis.ErrClosed) {
				return
			}
			if redis.HasErrorPrefix(err, "NOGROUP") {
				err = s.createGroup()
			}
			if err != nil {
				log.Println(s.stream, "读取队列失败", err)
				select {
				case <-s.ctx.Done():
					return
				case <-time.After(time.Second):
				}
			}
			continue
		}
		workers.Go(func() {
			defer func() { <-slots }()
			s.handle(msg)
		})
	}
}

// read 先接管异常退出或消费失败的消息，再读取新消息。
func (s *subscription) read(cursor *string) (redis.XMessage, error) {
	messages, next, err := s.client.XAutoClaim(s.ctx, &redis.XAutoClaimArgs{
		Stream:   s.stream,
		Group:    groupName,
		Consumer: s.consumer,
		MinIdle:  s.idle,
		Start:    *cursor,
		Count:    1,
	}).Result()
	if err != nil {
		return redis.XMessage{}, err
	}
	*cursor = next
	if len(messages) > 0 {
		return messages[0], nil
	}
	streams, err := s.client.XReadGroup(s.ctx, &redis.XReadGroupArgs{
		Group:    groupName,
		Consumer: s.consumer,
		Streams:  []string{s.stream, ">"},
		Count:    1,
		Block:    time.Second,
	}).Result()
	if err != nil {
		return redis.XMessage{}, err
	}
	if len(streams) == 0 || len(streams[0].Messages) == 0 {
		return redis.XMessage{}, redis.Nil
	}
	return streams[0].Messages[0], nil
}

// handle 业务处理成功后再确认，不在放入本地队列时提前确认。
func (s *subscription) handle(msg redis.XMessage) {
	// 已开始的任务在停机时仍需续期、确认，避免其他节点重复消费。
	ctx, cancel := context.WithCancel(context.Background())
	var renewal sync.WaitGroup
	renewal.Go(func() { s.renew(ctx, msg.ID) })
	defer func() {
		cancel()
		renewal.Wait()
	}()
	body, _ := msg.Values["body"].(string)
	args := []interface{}{groupName, s.consumer, msg.ID, "ack"}
	if !receive(s.receiveDo, MqMsg{RunType: ReceiveUnicast, Topic: s.topic, Body: body}) {
		if s.ctx.Err() != nil {
			return
		}
		log.Println(s.stream, msg.ID, "消费消息失败")
		args[3] = "failed"
		args = append(args, body)
	}
	if err := updateMessage.Run(ctx, s.client, []string{s.stream, s.stream + ":dead"}, args...).Err(); err != nil {
		log.Println(s.stream, msg.ID, "更新消息状态失败", err)
	}
}

// renew 持续更新长任务的空闲时间，避免执行途中被其他节点接管。
func (s *subscription) renew(ctx context.Context, id string) {
	ticker := time.NewTicker(s.idle / 3)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ok, err := updateMessage.Run(ctx, s.client, []string{s.stream}, groupName, s.consumer, id, "renew").Int()
			if errors.Is(err, redis.ErrClosed) || (err == nil && ok == 0) {
				return
			}
		}
	}
}
