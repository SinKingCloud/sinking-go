package user_log

import (
	"fmt"
	"server/app/constant"
	"server/app/model"
	"server/app/util/queue"
	"server/global"
)

const TopicName = constant.ServiceAdmin + "-user-log"

// Task 用户操作日志消息。
type Task struct {
	Log *model.AdminLog
}

func Register() (*queue.UnicastClient[*Task], error) {
	ins, err := queue.RegisterRedisUnicast[*Task](TopicName, 1, 1, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
