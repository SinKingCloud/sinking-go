package permission

import (
	"fmt"
	"server/app/enum/user_log_type"
	repositoryRbacPermission "server/app/repository/rbac_permission"
	"server/app/service"
	"server/app/util/context"
)

// Update 修改权限
func Update(c *context.Context) {
	var form struct {
		Ids  []int64 `json:"ids" default:"" validate:"required,min=1,max=1000,unique" label:"ID列表"`
		Name string  `json:"name" default:"" validate:"omitempty,max=100" label:"名称"`
		Path string  `json:"path" default:"" validate:"omitempty,max=200" label:"描述"`
	}

	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := &repositoryRbacPermission.UpdatePermission{}
	if form.Name != "" {
		data.Name = &form.Name
	}
	if form.Path != "" {
		data.Path = &form.Path
	}
	err := service.Rbac.UpdatePermissionByIds(form.Ids, data)
	if err != nil {
		c.Error("修改数据失败")
	} else {
		_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, "修改权限", "修改权限"+fmt.Sprint(form.Ids))
		c.Success("修改数据成功")
	}
}
