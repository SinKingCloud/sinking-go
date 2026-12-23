package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// PayChannel 支付通道表
type PayChannel struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 支付通道ID
	Type       string       `gorm:"column:type" json:"type"`               // 支付方式
	Plugin     int          `gorm:"column:plugin" json:"plugin"`           // 支付插件
	Name       string       `gorm:"column:name" json:"name"`               // 通道名称
	Config     string       `gorm:"column:config" json:"config"`           // 插件配置
	Status     int          `gorm:"column:status" json:"status"`           // 通道状态
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"` // 更新时间
}

// TableName 获取表名
func (*PayChannel) TableName() string {
	return "cloud_pay_channels"
}

// BeforeCreate 创建前
func (t *PayChannel) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *PayChannel) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
