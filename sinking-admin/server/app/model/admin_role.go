package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// AdminRole 管理员角色关联表
type AdminRole struct {
	UserId     int64        `gorm:"column:user_id;primaryKey" json:"user_id"` // 管理员ID
	RoleId     int64        `gorm:"column:role_id;primaryKey" json:"role_id"` // 角色ID
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`    // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`    // 更新时间
}

// TableName 获取表名
func (*AdminRole) TableName() string {
	return "cloud_admin_roles"
}

// BeforeCreate 创建前
func (t *AdminRole) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *AdminRole) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
