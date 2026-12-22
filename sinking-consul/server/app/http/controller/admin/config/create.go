package config

import (
	"strings"

	"server/app/enum/config_status"
	"server/app/enum/config_type"
	"server/app/enum/log_type"
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Create 创建配置
func Create(c *context.Context) {
	var form struct {
		Group   string `json:"group" default:"" validate:"required" label:"配置分组"`
		Name    string `json:"name" default:"" validate:"required" label:"配置名称"`
		Type    string `json:"type" default:"" validate:"required" label:"配置类型"`
		Content string `json:"content" default:"" validate:"omitempty" label:"配置内容"`
		Status  int    `json:"status" default:"" validate:"numeric" label:"状态"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	form.Name = strings.ToLower(form.Name)
	if _, ok := config_status.Map()[form.Status]; !ok {
		c.Error("状态值不合法")
		return
	}
	if _, ok := config_type.Map()[form.Type]; !ok {
		c.Error("配置类型不合法")
		return
	}
	d := &model.Config{
		Group:   form.Group,
		Name:    form.Name,
		Type:    form.Type,
		Status:  form.Status,
		Content: form.Content,
	}
	if err := service.Cluster.CreateConfig(d); err != nil {
		c.Error(err.Error())
		return
	}
	service.Log.Create(c.GetRequestIp(), log_type.EventCreate, "创建服务配置", "创建服务配置["+form.Group+":"+form.Name+"]")
	c.Success("创建成功")
}
