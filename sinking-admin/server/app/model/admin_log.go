package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// AdminLog 管理员操作日志表
type AdminLog struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`       // 日志ID
	UserId     int64        `gorm:"column:user_id" json:"user_id"`         // 管理员ID
	RequestId  string       `gorm:"column:request_id" json:"request_id"`   // 请求ID
	RequestIp  string       `gorm:"column:request_ip" json:"request_ip"`   // 请求IP
	Location   string       `gorm:"column:location" json:"location"`       // IP归属地
	Type       int          `gorm:"column:type" json:"type"`               // 操作类型
	Title      string       `gorm:"column:title" json:"title"`             // 日志标题
	Content    string       `gorm:"column:content" json:"content"`         // 日志内容
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"` // 创建时间
}

// TableName 获取表名
func (*AdminLog) TableName() string {
	return "cloud_admin_logs"
}

// BeforeCreate 创建前
func (t *AdminLog) BeforeCreate(_ *gorm.DB) error {
	if time.Time(t.CreateTime).IsZero() {
		t.CreateTime = str.DateTime(time.Now())
	}
	return nil
}
