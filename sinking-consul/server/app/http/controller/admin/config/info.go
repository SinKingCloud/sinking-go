package config

import (
	"server/app/enum/log_type"
	"server/app/service"
	"server/app/util/context"
)

// Info 配置信息
func Info(c *context.Context) {
	var form struct {
		Group string `json:"group" default:"" validate:"required" label:"配置分组"`
		Name  string `json:"name" default:"" validate:"required" label:"配置名称"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	info, err := service.Config.FindByGroupAndName(form.Group, form.Name)
	if err != nil {
		c.Error("获取失败")
	} else if info == nil {
		c.Error("配置不存在")
	} else {
		service.Log.Create(c.GetRequestIp(), log_type.EventShow, "查看配置详情", "查看配置["+form.Group+":"+form.Name+"]详情")
		c.SuccessWithData("获取成功", info)
	}
}
