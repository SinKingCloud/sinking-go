package task

import (
	"fmt"
	"runtime"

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

// Register 注册任务队列
func Register() (*queue.UnicastClient[*Message], error) {
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	producerThreadNum := runtime.NumCPU()
	if producerThreadNum <= 0 {
		producerThreadNum = 1
	}
	consumerThreadNum := producerThreadNum * 2
	ins, err := queue.RegisterUnicast[*Message](client, TopicName, producerThreadNum, consumerThreadNum, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
