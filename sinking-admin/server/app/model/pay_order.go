package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// PayOrder 订单表
type PayOrder struct {
	Id           int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`           // 订单ID
	UserId       int64        `gorm:"column:user_id" json:"user_id"`             // 用户ID
	ChannelId    int64        `gorm:"column:channel_id" json:"channel_id"`       // 支付通道ID
	Name         string       `gorm:"column:name" json:"name"`                   // 订单名称
	Type         int          `gorm:"column:type" json:"type"`                   // 订单类型
	Extra        string       `gorm:"column:extra" json:"extra"`                 // 订单扩展信息
	Amount       float64      `gorm:"column:amount" json:"amount"`               // 订单金额
	Status       int          `gorm:"column:status" json:"status"`               // 订单状态
	TradeNo      string       `gorm:"column:trade_no" json:"trade_no"`           // 支付交易号
	PayAmount    float64      `gorm:"column:pay_amount" json:"pay_amount"`       // 实付金额
	RefundAmount float64      `gorm:"column:refund_amount" json:"refund_amount"` // 累计退款金额
	PayStatus    int          `gorm:"column:pay_status" json:"pay_status"`       // 支付状态
	PayType      string       `gorm:"column:pay_type" json:"pay_type"`           // 支付方式
	PayTime      str.DateTime `gorm:"column:pay_time" json:"pay_time"`           // 支付时间
	ExpiredTime  str.DateTime `gorm:"column:expired_time" json:"expired_time"`   // 订单过期时间
	CompleteTime str.DateTime `gorm:"column:complete_time" json:"complete_time"` // 订单完成时间
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`     // 创建时间
	UpdateTime   str.DateTime `gorm:"column:update_time" json:"update_time"`     // 更新时间
}

// TableName 获取表名
func (*PayOrder) TableName() string {
	return "cloud_pay_orders"
}

// BeforeCreate 创建前
func (t *PayOrder) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *PayOrder) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
