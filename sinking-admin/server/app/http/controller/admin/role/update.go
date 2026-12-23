package role

import (
	"server/app/enum/user_log_type"
	repositoryRbacRole "server/app/repository/rbac_role"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Update 修改角色
func Update(c *context.Context) {
	var form struct {
		Id      int64    `json:"id" default:"" validate:"required,min=1" label:"ID列表"`
		Name    string   `json:"name" default:"" validate:"omitempty,max=30" label:"名称"`
		Status  string   `json:"status" default:"" validate:"omitempty,numeric" label:"状态"`
		MenuIds *[]int64 `json:"menu_ids" validate:"omitempty,unique" label:"菜单ID列表"`
	}

	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := &repositoryRbacRole.UpdateRole{}
	if form.Name != "" {
		data.Name = &form.Name
	}
	if form.Status != "" {
		value, err := strconv.Atoi(form.Status)
		if err != nil {
			c.Error("状态参数错误")
			return
		}
		data.Status = &value
	}
	err := service.Rbac.UpdateRole(form.Id, data, form.MenuIds)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, "修改角色", "修改角色["+strconv.FormatInt(form.Id, 10)+"]")
	c.Success("更新数据成功")
}
