package model

import (
	"server/app/util/str"
	"time"

	"gorm.io/gorm"
)

// PayBalanceLog 用户余额明细表
type PayBalanceLog struct {
	Id           int64        `gorm:"column:id;PRIMARY_KEY" json:"id"`           // 明细ID
	UserId       int64        `gorm:"column:user_id" json:"user_id"`             // 用户ID
	Type         int          `gorm:"column:type" json:"type"`                   // 变动类型
	Money        float64      `gorm:"column:money" json:"money"`                 // 变动金额
	MoneyBefore  float64      `gorm:"column:money_before" json:"money_before"`   // 变动前可用余额
	MoneyAfter   float64      `gorm:"column:money_after" json:"money_after"`     // 变动后可用余额
	FrozenBefore float64      `gorm:"column:frozen_before" json:"frozen_before"` // 变动前冻结金额
	FrozenAfter  float64      `gorm:"column:frozen_after" json:"frozen_after"`   // 变动后冻结金额
	Describe     string       `gorm:"column:describe" json:"describe"`           // 变动说明
	CreateTime   str.DateTime `gorm:"column:create_time" json:"create_time"`     // 创建时间
}

// TableName 获取表名
func (*PayBalanceLog) TableName() string {
	return "cloud_pay_balance_logs"
}

// BeforeCreate 创建前
func (t *PayBalanceLog) BeforeCreate(_ *gorm.DB) error {
	t.CreateTime = str.DateTime(time.Now())
	return nil
}
