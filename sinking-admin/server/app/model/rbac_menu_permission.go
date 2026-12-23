package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// RbacMenuPermission 菜单权限关联表
type RbacMenuPermission struct {
	MenuId         int64        `gorm:"column:menu_id;primaryKey" json:"menu_id"`                 // 菜单ID
	PermissionCode string       `gorm:"column:permission_code;primaryKey" json:"permission_code"` // 权限编码
	CreateTime     str.DateTime `gorm:"column:create_time" json:"create_time"`                    // 创建时间
}

// TableName 获取表名
func (*RbacMenuPermission) TableName() string {
	return "cloud_rbac_menu_permissions"
}

// BeforeCreate 创建前
func (t *RbacMenuPermission) BeforeCreate(_ *gorm.DB) error {
	t.CreateTime = str.DateTime(time.Now())
	return nil
}
