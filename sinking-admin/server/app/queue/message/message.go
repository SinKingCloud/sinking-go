package message

import (
	"fmt"
	"server/app/constant"
	"server/app/util/queue"
	"server/global"
)

const TopicName = constant.ServiceUser + "-message"

// Task 创建站内信任务。
type Task struct {
	Ids     []int64 `json:"ids"`
	UserIds []int64 `json:"user_ids"`
	Title   string  `json:"title"`
	Content string  `json:"content"`
}

// Register 注册站内信队列。
func Register() (*queue.UnicastClient[*Task], error) {
	ins, err := queue.RegisterRedisUnicast[*Task](TopicName, 1, 1, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化队列 %s 失败: %w", TopicName, err)
	}
	global.App.Log.Println(TopicName + " queue初始化成功")
	return ins, nil
}
