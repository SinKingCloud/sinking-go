package order

import (
	"server/app/enum/user_log_type"
	repositoryPayOrder "server/app/repository/pay_order"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// List 订单列表
func List(c *context.Context) {
	query := c.ValidatePage("id", "desc", "id,create_time,update_time", "id,user_id,channel_id,type,status,pay_status,pay_type,pay_time,expired_time,complete_time,create_time,update_time")
	var form struct {
		Id                string `json:"id" default:"" validate:"omitempty,numeric" label:"订单ID"`
		UserId            string `json:"user_id" default:"" validate:"omitempty,numeric" label:"用户ID"`
		ChannelId         string `json:"channel_id" default:"" validate:"omitempty,numeric" label:"通道ID"`
		Type              string `json:"type" default:"" validate:"omitempty,numeric" label:"订单类型"`
		Status            string `json:"status" default:"" validate:"omitempty,numeric" label:"订单状态"`
		TradeNo           string `json:"trade_no" default:"" validate:"omitempty" label:"第三方支付订单号"`
		PayStatus         string `json:"pay_status" default:"" validate:"omitempty,numeric" label:"支付状态"`
		PayType           string `json:"pay_type" default:"" validate:"omitempty" label:"支付类型"`
		PayTimeStart      string `json:"pay_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"支付起始时间"`
		PayTimeEnd        string `json:"pay_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"支付结束时间"`
		CompleteTimeStart string `json:"complete_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"完成起始时间"`
		CompleteTimeEnd   string `json:"complete_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"完成结束时间"`
		CreateTimeStart   string `json:"create_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建起始时间"`
		CreateTimeEnd     string `json:"create_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建结束时间"`
		UpdateTimeStart   string `json:"update_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新起始时间"`
		UpdateTimeEnd     string `json:"update_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新结束时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	where := &repositoryPayOrder.SelectOrder{}
	if form.Id != "" {
		id, err := strconv.ParseInt(form.Id, 10, 64)
		if err != nil {
			c.Error("订单ID参数错误")
			return
		}
		where.Id = &id
	}
	if form.UserId != "" {
		userId, err := strconv.ParseInt(form.UserId, 10, 64)
		if err != nil {
			c.Error("用户ID参数错误")
			return
		}
		where.UserId = &userId
	}
	if form.ChannelId != "" {
		channelId, err := strconv.ParseInt(form.ChannelId, 10, 64)
		if err != nil {
			c.Error("通道ID参数错误")
			return
		}
		where.ChannelId = &channelId
	}
	if form.Type != "" {
		types, err := strconv.Atoi(form.Type)
		if err != nil {
			c.Error("订单类型参数错误")
			return
		}
		where.Type = &types
	}
	if form.Status != "" {
		status, err := strconv.Atoi(form.Status)
		if err != nil {
			c.Error("订单状态参数错误")
			return
		}
		where.Status = &status
	}
	if form.TradeNo != "" {
		where.TradeNo = &form.TradeNo
	}
	if form.PayStatus != "" {
		payStatus, err := strconv.Atoi(form.PayStatus)
		if err != nil {
			c.Error("支付状态参数错误")
			return
		}
		where.PayStatus = &payStatus
	}
	if form.PayType != "" {
		where.PayType = &form.PayType
	}
	if form.PayTimeStart != "" {
		where.PayTimeStart = &form.PayTimeStart
	}
	if form.PayTimeEnd != "" {
		where.PayTimeEnd = &form.PayTimeEnd
	}
	if form.CompleteTimeStart != "" {
		where.CompleteTimeStart = &form.CompleteTimeStart
	}
	if form.CompleteTimeEnd != "" {
		where.CompleteTimeEnd = &form.CompleteTimeEnd
	}
	if form.CreateTimeStart != "" {
		where.CreateTimeStart = &form.CreateTimeStart
	}
	if form.CreateTimeEnd != "" {
		where.CreateTimeEnd = &form.CreateTimeEnd
	}
	if form.UpdateTimeStart != "" {
		where.UpdateTimeStart = &form.UpdateTimeStart
	}
	if form.UpdateTimeEnd != "" {
		where.UpdateTimeEnd = &form.UpdateTimeEnd
	}
	data, err := service.Pay.SelectOrder(where, query)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看系统订单列表", "查看系统订单列表")
	c.SuccessWithData("获取数据成功", data)
}
