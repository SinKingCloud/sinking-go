package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// FileChannel 存储通道表
type FileChannel struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 存储通道ID
	Type       int          `gorm:"column:type" json:"type"`               // 存储类型
	Name       string       `gorm:"column:name" json:"name"`               // 通道名称
	Config     string       `gorm:"column:config" json:"config"`           // 通道配置
	Status     int          `gorm:"column:status" json:"status"`           // 通道状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*FileChannel) TableName() string {
	return "cloud_file_channels"
}

// BeforeCreate 创建前
func (t *FileChannel) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *FileChannel) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
