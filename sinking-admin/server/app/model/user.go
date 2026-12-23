package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// User 用户表
type User struct {
	Id             int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`                 // 用户ID
	Account        string       `gorm:"column:account" json:"account"`                   // 登录账号
	Phone          string       `gorm:"column:phone" json:"phone"`                       // 手机号
	Email          string       `gorm:"column:email" json:"email"`                       // 邮箱
	Password       string       `gorm:"column:password" json:"password"`                 // 登录密码哈希
	Avatar         string       `gorm:"column:avatar" json:"avatar"`                     // 头像
	NickName       string       `gorm:"column:nick_name" json:"nick_name"`               // 昵称
	RealAuthType   int          `gorm:"column:real_auth_type" json:"real_auth_type"`     // 实名认证类型
	RealAuthStatus int          `gorm:"column:real_auth_status" json:"real_auth_status"` // 实名认证状态
	Status         int          `gorm:"column:status" json:"status"`                     // 账号状态
	CreateTime     str.DateTime `gorm:"column:create_time" json:"create_time"`           // 创建时间
	UpdateTime     str.DateTime `gorm:"column:update_time" json:"update_time"`           // 更新时间
}

// TableName 获取表名
func (*User) TableName() string {
	return "cloud_users"
}

// BeforeCreate 创建前
func (t *User) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *User) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
