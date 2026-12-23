package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UserSession 前台用户会话表
type UserSession struct {
	UserId     int64        `gorm:"column:user_id" json:"user_id,omitempty"` // 用户ID
	Token      string       `gorm:"column:token" json:"token"`               // 会话令牌
	Device     string       `gorm:"column:device" json:"device"`             // 登录设备
	Ip         string       `gorm:"column:ip" json:"ip"`                     // 登录IP
	Location   string       `gorm:"column:location" json:"location"`         // IP归属地
	ExpireTime str.DateTime `gorm:"column:expire_time" json:"expire_time"`   // 会话过期时间
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`   // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`   // 更新时间
}

// TableName 获取表名
func (*UserSession) TableName() string {
	return "cloud_user_sessions"
}

// BeforeCreate 创建前
func (t *UserSession) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *UserSession) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
