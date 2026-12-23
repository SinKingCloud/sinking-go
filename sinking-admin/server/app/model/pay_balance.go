package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// PayBalance 用户余额表
type PayBalance struct {
	Id            int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`             // 余额记录ID
	UserId        int64        `gorm:"column:user_id" json:"user_id"`               // 用户ID
	Money         float64      `gorm:"column:money" json:"money"`                   // 可用余额
	Frozen        float64      `gorm:"column:frozen" json:"frozen"`                 // 冻结金额
	TotalRecharge float64      `gorm:"column:total_recharge" json:"total_recharge"` // 累计充值金额
	TotalConsume  float64      `gorm:"column:total_consume" json:"total_consume"`   // 累计消费金额
	CreateTime    str.DateTime `gorm:"column:create_time" json:"create_time"`       // 创建时间
	UpdateTime    str.DateTime `gorm:"column:update_time" json:"update_time"`       // 更新时间
}

// TableName 获取表名
func (*PayBalance) TableName() string {
	return "cloud_pay_balances"
}

// BeforeCreate 创建前
func (t *PayBalance) BeforeCreate(_ *gorm.DB) error {
	now := str.DateTime(time.Now())
	t.CreateTime = now
	t.UpdateTime = now
	return nil
}

// BeforeUpdate 更新前
func (t *PayBalance) BeforeUpdate(_ *gorm.DB) error {
	t.UpdateTime = str.DateTime(time.Now())
	return nil
}
