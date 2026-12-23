package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacRoleMenu 角色菜单关联表
type RbacRoleMenu struct {
	RoleId     int64        `gorm:"column:role_id;primaryKey" json:"role_id"` // 角色ID
	MenuId     int64        `gorm:"column:menu_id;primaryKey" json:"menu_id"` // 菜单ID
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`    // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`    // 更新时间
}

// TableName 获取表名
func (*RbacRoleMenu) TableName() string {
	return "cloud_rbac_role_menus"
}

// BeforeCreate 创建前
func (t *RbacRoleMenu) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *RbacRoleMenu) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
