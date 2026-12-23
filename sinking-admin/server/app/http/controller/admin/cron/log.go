package cron

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Log 任务日志
func Log(c *context.Context) {
	query := c.ValidatePage("id", "desc", "id,create_time", "id,create_time")
	var form struct {
		Id int64 `json:"id" default:"" validate:"numeric,min=1" label:"任务ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data, err := service.Task.SelectLog(form.Id, query)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventShow, "查看计划任务执行日志", fmt.Sprintf("查看计划任务[%d]执行日志", form.Id))
	c.SuccessWithData("获取数据成功", data)
}
