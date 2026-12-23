package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacRole 角色表
type RbacRole struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 角色ID
	Name       string       `gorm:"column:name" json:"name"`               // 角色名称
	Status     int          `gorm:"column:status" json:"status"`           // 角色状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*RbacRole) TableName() string {
	return "cloud_rbac_roles"
}

// BeforeCreate 创建前
func (t *RbacRole) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *RbacRole) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
