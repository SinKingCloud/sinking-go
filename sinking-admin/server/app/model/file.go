package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// File 文件表
type File struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 文件ID
	ChannelId  int64        `gorm:"column:channel_id" json:"channel_id"`   // 存储通道ID
	SceneId    int64        `gorm:"column:scene_id" json:"scene_id"`       // 上传场景ID
	Name       string       `gorm:"column:name" json:"name"`               // 文件名
	Ext        string       `gorm:"column:ext" json:"ext"`                 // 文件扩展名
	Hash       string       `gorm:"column:hash" json:"hash"`               // 文件哈希
	Size       int64        `gorm:"column:size" json:"size"`               // 文件大小，单位为字节
	Path       string       `gorm:"column:path" json:"path"`               // 存储路径
	Status     int          `gorm:"column:status" json:"status"`           // 文件状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*File) TableName() string {
	return "cloud_files"
}

// BeforeCreate 创建前
func (t *File) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *File) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
