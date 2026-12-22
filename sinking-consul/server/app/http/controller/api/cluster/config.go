package cluster

import (
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Config 配置列表
func Config(c *context.Context) {
	var form struct {
		Sync        bool            `json:"sync" label:"集群同步"`
		Keys        []*model.Config `json:"keys" label:"配置列表"`
		ShowContent bool            `json:"show_content" default:"" validate:"omitempty" label:"是否返回内容"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Sync {
		c.SuccessWithData("获取成功", service.Config.SyncConfigs(form.Keys, form.ShowContent))
		return
	}
	c.SuccessWithData("获取成功", service.Config.GetAllConfigs("*", form.ShowContent, false))
}
