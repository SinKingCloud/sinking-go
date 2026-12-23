package pay_order_log

import "server/app/util/str"

// SelectOrderLog 订单日志查询条件
type SelectOrderLog struct {
	OrderId         *int64
	OperatorId      *int64
	OperatorType    *int
	Type            *int
	CreateTimeStart *string
	CreateTimeEnd   *string
}

// OrderLog 订单日志列表数据
type OrderLog struct {
	Id           int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`
	OrderId      int64        `gorm:"column:order_id" json:"order_id"`
	OperatorId   int64        `gorm:"column:operator_id" json:"operator_id"`
	OperatorType int64        `gorm:"column:operator_type" json:"operator_type"`
	Type         int          `gorm:"column:type" json:"type"`
	Content      string       `gorm:"column:content" json:"content"`
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`
}
