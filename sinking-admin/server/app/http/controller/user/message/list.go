package message

import (
	repositoryUserMessage "server/app/repository/user_message"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// List 消息列表
func List(c *context.Context) {
	query := c.ValidatePage("id", "desc", "id,create_time,update_time", "id,status,read_time,create_time,update_time")
	var form struct {
		Keyword         string `json:"keyword" default:"" validate:"omitempty,max=100" label:"关键词"`
		Title           string `json:"title" default:"" validate:"omitempty,max=100" label:"消息标题"`
		Content         string `json:"content" default:"" validate:"omitempty,max=100" label:"消息内容"`
		Status          string `json:"status" default:"" validate:"omitempty,numeric" label:"消息状态"`
		ReadTimeStart   string `json:"read_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"已读起始时间"`
		ReadTimeEnd     string `json:"read_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"已读结束时间"`
		CreateTimeStart string `json:"create_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建起始时间"`
		CreateTimeEnd   string `json:"create_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"创建结束时间"`
		UpdateTimeStart string `json:"update_time_start" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新起始时间"`
		UpdateTimeEnd   string `json:"update_time_end" default:"" validate:"omitempty,datetime=2006-01-02 15:04:05" label:"更新结束时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	where := &repositoryUserMessage.SelectMessage{}
	if form.Keyword != "" {
		where.Keyword = &form.Keyword
	}
	if form.Title != "" {
		where.Title = &form.Title
	}
	if form.Content != "" {
		where.Content = &form.Content
	}
	if form.Status != "" {
		status, err := strconv.Atoi(form.Status)
		if err != nil {
			c.Error("消息状态参数错误")
			return
		}
		where.Status = &status
	}
	if form.ReadTimeStart != "" {
		where.ReadTimeStart = &form.ReadTimeStart
	}
	if form.ReadTimeEnd != "" {
		where.ReadTimeEnd = &form.ReadTimeEnd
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
	data, err := service.User.SelectMessages(c.GetUserInfo().Id, where, query)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.SuccessWithData("获取数据成功", data)
}
