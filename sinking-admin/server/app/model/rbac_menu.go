package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacMenu 菜单表
type RbacMenu struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 菜单ID
	ParentId   int64        `gorm:"column:parent_id" json:"parent_id"`     // 上级菜单ID
	Code       string       `gorm:"column:code" json:"code"`               // 菜单编码
	Name       string       `gorm:"column:name" json:"name"`               // 菜单名称
	Type       int          `gorm:"column:type" json:"type"`               // 菜单类型
	Icon       string       `gorm:"column:icon" json:"icon"`               // 菜单图标
	Sort       int          `gorm:"column:sort" json:"sort"`               // 显示顺序
	Status     int          `gorm:"column:status" json:"status"`           // 菜单状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*RbacMenu) TableName() string {
	return "cloud_rbac_menus"
}

// BeforeCreate 创建前
func (t *RbacMenu) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *RbacMenu) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
