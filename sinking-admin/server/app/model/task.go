package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// Task 计划任务表
type Task struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`                     // 任务ID
	Type       int          `gorm:"column:type" json:"type"`                             // 执行类型
	Name       string       `gorm:"column:name;size:50" json:"name"`                     // 任务名称
	Spec       string       `gorm:"column:spec;size:100" json:"spec"`                    // 调度表达式
	Script     string       `gorm:"column:script;type:longtext" json:"script"`           // 执行脚本或方法名
	Concurrent int          `gorm:"column:concurrent" json:"concurrent"`                 // 允许并发
	Status     int          `gorm:"column:status" json:"status"`                         // 任务状态
	CreateTime str.DateTime `gorm:"column:create_time;type:datetime" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time;type:datetime" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*Task) TableName() string {
	return "cloud_tasks"
}

// BeforeCreate 创建前
func (t *Task) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *Task) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
