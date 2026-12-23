package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// Admin 管理员表
type Admin struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 管理员ID
	Account    string       `gorm:"column:account" json:"account"`         // 登录账号
	Phone      string       `gorm:"column:phone" json:"phone"`             // 手机号
	Email      string       `gorm:"column:email" json:"email"`             // 邮箱
	Password   string       `gorm:"column:password" json:"password"`       // 登录密码哈希
	Avatar     string       `gorm:"column:avatar" json:"avatar"`           // 头像
	NickName   string       `gorm:"column:nick_name" json:"nick_name"`     // 昵称
	Status     int          `gorm:"column:status" json:"status"`           // 账号状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*Admin) TableName() string {
	return "cloud_admins"
}

// BeforeCreate 创建前
func (t *Admin) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *Admin) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
