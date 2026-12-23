package model

import "server/app/util/str"

// TaskLog 计划任务日志表
type TaskLog struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`                     // 日志ID
	TaskId     int64        `gorm:"column:task_id;index" json:"task_id"`                 // 任务ID
	Content    string       `gorm:"column:content;type:longtext" json:"content"`         // 日志内容
	CreateTime str.DateTime `gorm:"column:create_time;type:datetime" json:"create_time"` // 创建时间
}

// TableName 获取表名
func (*TaskLog) TableName() string {
	return "cloud_task_logs"
}
