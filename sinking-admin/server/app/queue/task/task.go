package task

import (
	"encoding/json"
	"fmt"
	"runtime"

	"server/app/constant"
	"server/app/util/queue"
	"server/global"
)

const TopicName = "cron-task"

// Message 任务消息
type Message struct {
	Id    int64  `json:"id"`
	Spec  string `json:"spec"`   // 手动运行时为空
	RunId string `json:"run_id"` // 同一轮调度重投时保持不变
}

type Queue struct {
	*queue.UnicastClient[*Message]
	stream string
}

// Dispatch 多节点同时触发时，同一轮的相同表达式只入队一次。
func (s *Queue) Dispatch(message *Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	key := s.stream + ":once:" + constant.LockTaskDispatch + message.RunId + ":" + message.Spec
	return global.App.Redis.AddStream(s.stream, key, body, constant.LockTimeTaskDispatch)
}

// MarkRun 记录本次执行，重复投递返回 false，标记到期后自动删除。
func (s *Queue) MarkRun(runId string) (bool, error) {
	key := constant.LockTaskRun + runId
	return global.App.Redis.SetNX(key, "1", constant.LockTimeTaskRun)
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
	return &Queue{UnicastClient: ins, stream: queue.RedisStreamName(TopicName)}, nil
}
