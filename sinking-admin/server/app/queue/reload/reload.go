package reload

import (
	"fmt"

	"server/app/util/queue"
	"server/global"
)

const TopicName = "cron-reload"

// Message 计划任务重载通知
type Message struct{}

// Register 注册任务重载广播。
func Register() (*queue.BroadcastClient[*Message], error) {
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	ins, err := queue.RegisterBroadcast[*Message](client, TopicName, 1, 1, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
