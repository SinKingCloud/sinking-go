package pay_channel

import "server/app/util/str"

// SelectChannel 支付通道查询条件
type SelectChannel struct {
	Name            *string
	Type            *string
	Plugin          *int
	Status          *int
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateChannel 支付通道更新
type UpdateChannel struct {
	Type   *string
	Plugin *int
	Name   *string
	Config *string
	Status *int
}

// Channel 支付通道列表数据
type Channel struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`
	Type       string       `gorm:"column:type" json:"type"`
	Plugin     int          `gorm:"column:plugin" json:"plugin"`
	Name       string       `gorm:"column:name" json:"name"`
	Status     int          `gorm:"column:status" json:"status"`
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`
}
