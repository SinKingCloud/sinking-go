package model

import "gorm.io/gorm"

// AdminSession 管理员会话表，与前台会话共用字段定义
type AdminSession UserSession

// TableName 获取表名
func (*AdminSession) TableName() string {
	return "cloud_admin_sessions"
}

// BeforeCreate 创建前
func (t *AdminSession) BeforeCreate(tx *gorm.DB) error {
	return (*UserSession)(t).BeforeCreate(tx)
}
