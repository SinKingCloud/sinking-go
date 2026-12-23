package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacPermission 权限表
type RbacPermission struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 权限ID
	Name       string       `gorm:"column:name" json:"name"`               // 权限名称
	Code       string       `gorm:"column:code" json:"code"`               // 权限编码
	Path       string       `gorm:"column:path" json:"path"`               // 接口路径
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*RbacPermission) TableName() string {
	return "cloud_rbac_permissions"
}

// BeforeCreate 创建前
func (t *RbacPermission) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *RbacPermission) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
