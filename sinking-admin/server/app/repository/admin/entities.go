package admin

import "server/app/util/str"

// SelectAdmin 管理员查询
type SelectAdmin struct {
	Account         *string
	Phone           *string
	Email           *string
	NickName        *string
	Status          *int
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateAdmin 管理员更新
type UpdateAdmin struct {
	Account  *string
	Phone    *string
	Email    *string
	Password *string
	Avatar   *string
	NickName *string
	Status   *int
}

// Admin 管理员列表展示数据
type Admin struct {
	Id         int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`
	Account    string       `gorm:"column:account" json:"account"`
	Phone      string       `gorm:"column:phone" json:"phone"`
	Email      string       `gorm:"column:email" json:"email"`
	Avatar     string       `gorm:"column:avatar" json:"avatar"`
	NickName   string       `gorm:"column:nick_name" json:"nick_name"`
	Status     int          `gorm:"column:status" json:"status"`
	CreateTime str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime str.DateTime `gorm:"column:update_time" json:"update_time"`
}
