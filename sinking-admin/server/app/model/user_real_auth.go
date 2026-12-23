package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// UserRealAuth 用户实名记录表
type UserRealAuth struct {
	Id          int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`         // 实名记录ID
	UserId      int64        `gorm:"column:user_id" json:"user_id"`           // 用户ID
	Type        int          `gorm:"column:type" json:"type"`                 // 实名认证类型
	CompanyName string       `gorm:"column:company_name" json:"company_name"` // 企业名称
	CompanyNo   string       `gorm:"column:company_no" json:"company_no"`     // 企业编码
	CardName    string       `gorm:"column:card_name" json:"card_name"`       // 身份证姓名
	CardNo      string       `gorm:"column:card_no" json:"card_no"`           // 身份证号码
	Files       string       `gorm:"column:files" json:"files"`               // 认证图片和视频信息
	Status      int          `gorm:"column:status" json:"status"`             // 实名认证状态
	AuthTime    str.DateTime `gorm:"column:auth_time" json:"auth_time"`       // 认证时间
	CreateTime  str.DateTime `gorm:"column:create_time" json:"create_time"`   // 创建时间
	UpdateTime  str.DateTime `gorm:"column:update_time" json:"update_time"`   // 更新时间
}

// TableName 获取表名
func (*UserRealAuth) TableName() string {
	return "cloud_user_real_auths"
}

// BeforeCreate 创建前
func (t *UserRealAuth) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *UserRealAuth) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
