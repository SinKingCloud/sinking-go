package file_channel

import "server/app/util/str"

// SelectChannel 存储通道查询条件
type SelectChannel struct {
	Name            *string
	Type            *int
	Status          *int
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateChannel 存储通道更新
type UpdateChannel struct {
	Type   *int
	Name   *string
	Config *string
	Status *int
}

// Channel 存储通道列表数据
type Channel struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`
	Type       int          `gorm:"column:type" json:"type"`
	Name       string       `gorm:"column:name" json:"name"`
	Status     int          `gorm:"column:status" json:"status"`
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`
}
