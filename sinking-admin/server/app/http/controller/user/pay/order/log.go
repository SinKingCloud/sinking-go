package order

import (
	repositoryPayOrderLog "server/app/repository/pay_order_log"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Log 订单日志
func Log(c *context.Context) {
	query := c.ValidatePage("id", "desc", "id,create_time", "id,type,create_time")
	var form struct {
		OrderId         int64  `json:"order_id" default:"0" validate:"numeric,min=1" label:"订单ID"`
		Type            string `json:"type" default:"" validate:"omitempty,numeric" label:"日志类型"`
		CreateTimeStart string `json:"create_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建起始时间"`
		CreateTimeEnd   string `json:"create_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建结束时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	where := &repositoryPayOrderLog.SelectOrderLog{
		OrderId: &form.OrderId,
	}
	if form.Type != "" {
		types, err := strconv.Atoi(form.Type)
		if err != nil {
			c.Error("日志类型参数错误")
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
	data, err := service.Pay.SelectOrderLogByUserId(c.GetUserInfo().Id, where, query)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("获取数据成功", data)
}
