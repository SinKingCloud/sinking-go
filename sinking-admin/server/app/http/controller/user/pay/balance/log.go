package balance

import (
	repositoryPayBalanceLog "server/app/repository/pay_balance_log"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Log 余额明细
func Log(c *context.Context) {
	query := c.ValidatePage("id", "desc", "id,create_time", "id,type,money,create_time")
	var form struct {
		Describe        string `json:"describe" default:"" validate:"omitempty,max=100" label:"描述"`
		Type            string `json:"type" default:"" validate:"omitempty,numeric" label:"类型"`
		CreateTimeStart string `json:"create_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建起始时间"`
		CreateTimeEnd   string `json:"create_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建结束时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	where := &repositoryPayBalanceLog.SelectBalanceLog{
		UserId: &u.Id,
	}
	if form.Describe != "" {
		where.Describe = &form.Describe
	}
	if form.Type != "" {
		types, err := strconv.Atoi(form.Type)
		if err != nil {
			c.Error("类型参数错误")
			return
		}
		where.Type = &types
	}
	if form.CreateTimeStart != "" {
		where.CreateTimeStart = &form.CreateTimeStart
	}
	if form.CreateTimeEnd != "" {
		where.CreateTimeEnd = &form.CreateTimeEnd
	}
	data, err := service.Pay.SelectBalanceLog(where, query)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("获取数据成功", data)
}
