package task

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"

	"server/app/constant"
	"server/app/util/queue"
	"server/global"

	"github.com/redis/go-redis/v9"
)

const TopicName = constant.ServiceCron + "-task"

// Message 任务消息
type Message struct {
	Id    int64  `json:"id"`
	Spec  string `json:"spec"`   // 手动运行时为空
	RunId string `json:"run_id"` // 同一轮调度重投时保持不变
}

type Queue struct {
	*queue.UnicastClient[*Message]
	redis  redis.UniversalClient
	stream string
}

// 计划任务入队和标记在同一脚本内完成，写入失败时不留下标记。
var dispatchScript = redis.NewScript(`
	if redis.call("EXISTS", KEYS[2]) == 1 then
		return 0
	end
	redis.call("XADD", KEYS[1], "*", "body", ARGV[1])
	redis.call("SET", KEYS[2], "1", "PX", ARGV[2])
	return 1
`)

// Dispatch 多节点同时触发时，同一轮的相同表达式只入队一次。
func (s *Queue) Dispatch(message *Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	key := s.stream + ":once:" + constant.LockTaskDispatch + message.RunId + ":" + message.Spec
	return dispatchScript.Run(context.Background(), s.redis, []string{s.stream, key}, body, constant.LockTimeTaskDispatch).Err()
}

// Register 注册任务队列
func Register() (*Queue, error) {
	producerThreadNum := runtime.NumCPU()
	if producerThreadNum <= 0 {
		producerThreadNum = 1
	}
	consumerThreadNum := producerThreadNum * 2
	ins, err := queue.RegisterRedisUnicast[*Message](TopicName, producerThreadNum, consumerThreadNum, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	client := global.App.Redis.GetClient()
	return &Queue{UnicastClient: ins, redis: client, stream: queue.RedisStreamName(client, TopicName)}, nil
}
