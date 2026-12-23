package reload

import (
	"fmt"
	"server/app/constant"
	"server/app/util/queue"
	"server/global"
)

const TopicName = constant.ServiceCron + "-reload"

// Message 计划任务重载通知
type Message struct{}

// Register 注册任务队列
func Register() (*queue.BroadcastClient[*Message], error) {
	producerThreadNum := 1
	consumerThreadNum := 1
	ins, err := queue.RegisterRedisBroadcast[*Message](TopicName, producerThreadNum, consumerThreadNum, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
