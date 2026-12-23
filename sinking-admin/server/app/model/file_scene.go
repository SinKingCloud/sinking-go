package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// FileScene 文件上传场景表
type FileScene struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 上传场景ID
	Name       string       `gorm:"column:name" json:"name"`               // 场景名称
	MaxSize    int64        `gorm:"column:max_size" json:"max_size"`       // 文件大小上限，单位为KB，0表示不限制
	AllowExt   string       `gorm:"column:allow_ext" json:"allow_ext"`     // 允许上传的扩展名
	Login      int          `gorm:"column:login" json:"login"`             // 上传是否需要登录
	ChannelId  int64        `gorm:"column:channel_id" json:"channel_id"`   // 存储通道ID
	Remark     string       `gorm:"column:remark" json:"remark"`           // 场景备注
	Status     int          `gorm:"column:status" json:"status"`           // 场景状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*FileScene) TableName() string {
	return "cloud_file_scenes"
}

// BeforeCreate 创建前
func (t *FileScene) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *FileScene) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
