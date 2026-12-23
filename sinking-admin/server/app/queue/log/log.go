package log

import (
	"fmt"
	"server/app/constant"
	"server/app/model"
	"server/app/util/queue"
	"server/global"
)

const TopicName = constant.ServiceCron + "-log"

// Message 任务消息
type Message struct {
	Log *model.TaskLog
}

// Register 注册任务队列
func Register() (*queue.UnicastClient[*Message], error) {
	producerThreadNum := 1
	consumerThreadNum := 1
	ins, err := queue.RegisterRedisUnicast[*Message](TopicName, producerThreadNum, consumerThreadNum, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
