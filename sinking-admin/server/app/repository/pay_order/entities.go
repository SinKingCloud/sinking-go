package pay_order

import "server/app/util/str"

// SelectOrder 订单查询条件
type SelectOrder struct {
	Id                *int64
	UserId            *int64
	ChannelId         *int64
	Type              *int
	Status            *int
	TradeNo           *string
	PayStatus         *int
	PayType           *string
	PayTimeStart      *string
	PayTimeEnd        *string
	CompleteTimeStart *string
	CompleteTimeEnd   *string
	CreateTimeStart   *string
	CreateTimeEnd     *string
	UpdateTimeStart   *string
	UpdateTimeEnd     *string
}

// UpdateOrder 订单更新
type UpdateOrder struct {
	Status       *int
	TradeNo      *string
	PayAmount    *float64
	RefundAmount *float64
	PayStatus    *int
	PayType      *string
	PayTime      *str.DateTime
	CompleteTime *str.DateTime
}

// Order 订单列表数据
type Order struct {
	Id           int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`
	UserId       int64        `gorm:"column:user_id" json:"user_id"`
	ChannelId    int64        `gorm:"column:channel_id" json:"channel_id"`
	Name         string       `gorm:"column:name" json:"name"`
	Type         int          `gorm:"column:type" json:"type"`
	Amount       float64      `gorm:"column:amount" json:"amount"`
	Status       int          `gorm:"column:status" json:"status"`
	TradeNo      string       `gorm:"column:trade_no" json:"trade_no"`
	PayAmount    float64      `gorm:"column:pay_amount" json:"pay_amount"`
	RefundAmount float64      `gorm:"column:refund_amount" json:"refund_amount"`
	PayStatus    int          `gorm:"column:pay_status" json:"pay_status"`
	PayType      string       `gorm:"column:pay_type" json:"pay_type"`
	PayTime      str.DateTime `gorm:"column:pay_time" json:"pay_time"`
	ExpiredTime  str.DateTime `gorm:"column:expired_time" json:"expired_time"`
	CompleteTime str.DateTime `gorm:"column:complete_time" json:"complete_time"`
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime   str.DateTime `gorm:"column:update_time" json:"update_time"`
}
