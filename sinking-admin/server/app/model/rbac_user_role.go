package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacUserRole 用户角色关联表
type RbacUserRole struct {
	UserId     int64        `gorm:"column:user_id;primaryKey" json:"user_id"` // 管理员ID
	RoleId     int64        `gorm:"column:role_id;primaryKey" json:"role_id"` // 角色ID
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`    // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`    // 更新时间
}

// TableName 获取表名
func (*RbacUserRole) TableName() string {
	return "cloud_rbac_user_roles"
}

// BeforeCreate 创建前
func (t *RbacUserRole) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *RbacUserRole) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
