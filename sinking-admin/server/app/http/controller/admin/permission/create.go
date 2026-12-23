package permission

import (
	"server/app/enum/user_log_type"
	"server/app/model"
	"server/app/service"
	"server/app/util/context"
)

// Create 创建权限
func Create(c *context.Context) {
	var form struct {
		Code string `json:"code" default:"" validate:"required,max=50" label:"标识"`
		Name string `json:"name" default:"" validate:"required,max=20" label:"名称"`
		Path string `json:"path" default:"" validate:"required,max=100" label:"路径"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	err := service.Rbac.CreatePermission(&model.RbacPermission{
		Name: form.Name,
		Code: form.Code,
		Path: form.Path,
	})
	if err == nil {
		_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventCreate, "创建权限", "创建权限["+form.Name+"]")
		c.Success("创建数据成功")
	} else {
		c.Error(err.Error())
	}
}
