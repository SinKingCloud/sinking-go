package config

import (
	"server/app/model"
	"server/app/service"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Sync 同步配置
func Sync(c *context.Context) {
	var form struct {
		Group        string `json:"group" default:"" validate:"required" label:"服务组"`
		LastSyncTime int64  `json:"last_sync_time" default:"" validate:"" label:"上次同步时间"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	var list []*model.Config
	lastOperateTime := service.Config.GetOperateTime(form.Group)
	if form.LastSyncTime <= 0 || form.LastSyncTime != lastOperateTime {
		list = service.Config.GetAllConfigs(form.Group, true, true)
	}
	c.SuccessWithData("获取成功", sinking_web.H{
		"last_operate_time": lastOperateTime,
		"list":              list,
	})
}
