package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// PayOrderLog 订单日志表
type PayOrderLog struct {
	Id           int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`           // 日志ID
	OrderId      int64        `gorm:"column:order_id" json:"order_id"`           // 订单ID
	OperatorId   int64        `gorm:"column:operator_id" json:"operator_id"`     // 操作人ID
	OperatorType int64        `gorm:"column:operator_type" json:"operator_type"` // 操作人类型
	Type         int          `gorm:"column:type" json:"type"`                   // 操作类型
	Content      string       `gorm:"column:content" json:"content"`             // 日志内容
	BeforeInfo   string       `gorm:"column:before_info" json:"before_info"`     // 操作前订单信息
	AfterInfo    string       `gorm:"column:after_info" json:"after_info"`       // 操作后订单信息
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`     // 创建时间
}

// TableName 获取表名
func (*PayOrderLog) TableName() string {
	return "cloud_pay_order_logs"
}

// BeforeCreate 创建前
func (t *PayOrderLog) BeforeCreate(_ *gorm.DB) error {
	t.CreateTime = str.DateTime(time.Now())
	return nil
}
