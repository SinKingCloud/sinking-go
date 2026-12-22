package system

import (
	"server/app/enum/log_type"
	"server/app/service"
	"server/app/service/setting"
	"server/app/util/context"
)

// Config 系统配置
func Config(c *context.Context) {
	type Config struct {
		Key   string `json:"key" default:"" validate:"required,max=50" label:"配置标识"`
		Value string `json:"value" default:"" validate:"omitempty" label:"配置内容"`
	}
	var form struct {
		Action  string    `json:"action" default:"get" validate:"oneof=get set" label:"操作类型"`
		Group   string    `json:"group" default:"web" validate:"oneof=web ui" label:"配置分组"`
		Configs []*Config `json:"configs" default:"" validate:"omitempty,gte=1" label:"配置标识"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	if form.Action == "set" {
		var list []*setting.Config
		for _, v := range form.Configs {
			if v.Key != "" {
				list = append(list, &setting.Config{
					Key:   form.Group + "." + v.Key,
					Value: v.Value,
				})
			}
		}
		err := service.Setting.Sets(list)
		if err == nil {
			service.Log.Create(c.GetRequestIp(), log_type.EventUpdate, "修改系统配置", "修改系统配置["+form.Group+"]数据")
			c.Success("保存成功")
		} else {
			c.Error("保存失败")
		}
	} else {
		service.Log.Create(c.GetRequestIp(), log_type.EventShow, "查看系统配置", "查看系统配置["+form.Group+"]列表")
		c.SuccessWithData("获取成功", service.Setting.GetByGroup(form.Group))
	}
}
