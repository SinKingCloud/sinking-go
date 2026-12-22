package config

import (
	"server/app/enum/log_type"
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Delete 删除配置
func Delete(c *context.Context) {
	var form struct {
		Keys []*model.Config `json:"keys" default:"" validate:"required,min=1,max=1000" label:"配置列表"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if err := service.Cluster.DeleteConfig(form.Keys); err != nil {
		c.Error(err.Error())
		return
	}
	service.Log.Create(c.GetRequestIp(), log_type.EventDelete, "删除服务配置", "删除服务配置数据")
	c.Success("删除成功")
}
