package log

import (
	"fmt"

	"server/app/model"
	"server/app/util/queue"
	"server/global"
)

const TopicName = "cron-log"

// Message 任务消息
type Message struct {
	Log *model.TaskLog
}

// Register 注册任务日志队列。
func Register() (*queue.UnicastClient[*Message], error) {
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	ins, err := queue.RegisterUnicast[*Message](client, TopicName, 1, 1, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
