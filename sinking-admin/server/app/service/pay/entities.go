package pay

import "server/app/util/str"

// Channel 支付通道
type Channel struct {
	Id         int64        `json:"id"`
	Type       string       `json:"type"`
	Plugin     int          `json:"plugin"`
	Name       string       `json:"name"`
	Config     interface{}  `json:"config"`
	Status     int          `json:"status"`
	CreateTime str.DateTime `json:"create_time"`
	UpdateTime str.DateTime `json:"update_time"`
}

// Config 支付配置
type Config struct {
	Min     float64 `json:"min"`     //最小充值金额(0为不限制)
	Max     float64 `json:"max"`     //最大充值金额(0为不限制)
	Balance int64   `json:"balance"` //余额支付通道(0为关闭)
	Alipay  int64   `json:"alipay"`  //支付宝支付通道(0为关闭)
	Wxpay   int64   `json:"wxpay"`   //微信支付通道(0为关闭)
	Expire  int64   `json:"expire"`  //订单有效期(分钟)
}

// Alipay 支付宝设置
type Alipay struct {
	AppId      string `json:"app_id"`      //应用ID
	PrivateKey string `json:"private_key"` //私钥
	PublicKey  string `json:"public_key"`  //公钥
}

// Epay 易支付设置
type Epay struct {
	Pid string `json:"pid"` //商户ID
	Key string `json:"key"` //密钥
	Url string `json:"url"` //地址
}

// UserOrder 用户订单
type UserOrder struct {
	Id           int64        `json:"id"`
	Name         string       `json:"name"`
	Type         int          `json:"type"`
	Amount       float64      `json:"amount"`
	Status       int          `json:"status"`
	PayAmount    float64      `json:"pay_amount"`
	RefundAmount float64      `json:"refund_amount"`
	PayStatus    int          `json:"pay_status"`
	PayTime      str.DateTime `json:"pay_time"`
	PayType      string       `json:"pay_type"`
	ExpiredTime  str.DateTime `json:"expired_time"`
	CompleteTime str.DateTime `json:"complete_time"`
	CreateTime   str.DateTime `json:"create_time"`
	UpdateTime   str.DateTime `json:"update_time"`
}

// Balance 用户余额
type Balance struct {
	Money         float64      `gorm:"column:money" json:"money"`
	Frozen        float64      `gorm:"column:frozen" json:"frozen"`
	TotalRecharge float64      `gorm:"column:total_recharge" json:"total_recharge"`
	TotalConsume  float64      `gorm:"column:total_consume" json:"total_consume"`
	CreateTime    str.DateTime `gorm:"column:create_time" json:"create_time"`
	UpdateTime    str.DateTime `gorm:"column:update_time" json:"update_time"`
}

// BalanceLog 余额明细展示数据
type BalanceLog struct {
	Id           int64        `json:"id"`
	Type         int          `json:"type"`
	Money        float64      `json:"money"`
	MoneyBefore  float64      `json:"money_before"`
	MoneyAfter   float64      `json:"money_after"`
	FrozenBefore float64      `json:"frozen_before"`
	FrozenAfter  float64      `json:"frozen_after"`
	Describe     string       `json:"describe"`
	CreateTime   str.DateTime `json:"create_time"`
}
