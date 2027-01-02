package user_log

import (
	"fmt"

	"server/app/model"
	"server/app/util/queue"
	"server/global"
)

const TopicName = "admin-user-log"

// Task 用户操作日志消息。
type Task struct {
	Log *model.AdminLog
}

// Register 注册管理员操作日志队列。
func Register() (*queue.UnicastClient[*Task], error) {
	client, err := queue.New()
	if err != nil {
		return nil, err
	}
	ins, err := queue.RegisterUnicast[*Task](client, TopicName, 1, 1, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
