package model

import (
	"server/app/util/str"
)

// Config 配置表
type Config struct {
	Group      string       `gorm:"column:group" json:"group"`
	Name       string       `gorm:"column:name" json:"name"`
	Type       string       `gorm:"column:type" json:"type"`
	Hash       string       `gorm:"column:hash" json:"hash"`
	Content    string       `gorm:"column:content" json:"content"`
	Status     int          `gorm:"column:status" json:"status"`
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`
	Version    int64        `gorm:"-" json:"version,omitempty"` // 集群同步使用的微秒时间戳
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`
}

// TableName 获取表名
func (*Config) TableName() string {
	return "cloud_configs"
}
