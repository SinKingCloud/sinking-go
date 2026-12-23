package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UserMessage 用户消息表
type UserMessage struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 消息ID
	UserId     int64        `gorm:"column:user_id" json:"user_id"`         // 接收用户ID
	Title      string       `gorm:"column:title" json:"title"`             // 消息标题
	Content    string       `gorm:"column:content" json:"content"`         // 消息内容
	Status     int          `gorm:"column:status" json:"status"`           // 阅读状态
	ReadTime   str.DateTime `gorm:"column:read_time" json:"read_time"`     // 阅读时间
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*UserMessage) TableName() string {
	return "cloud_user_messages"
}

// BeforeCreate 创建前
func (t *UserMessage) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *UserMessage) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
