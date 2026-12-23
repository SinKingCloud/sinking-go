package person

import (
	"server/app/enum/user_log_type"
	repositoryAdmin "server/app/repository/admin"
	repositoryUser "server/app/repository/user"
	"server/app/service"
	"server/app/util/context"
)

// Update 更新信息
func Update(c *context.Context) {
	var form struct {
		NickName string `json:"nick_name" default:"" validate:"omitempty,min=1,max=15" label:"用户昵称"`
		Avatar   string `json:"avatar" default:"" validate:"omitempty,uri" label:"用户头像"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	data := &repositoryUser.UpdateUser{}
	if form.Avatar != "" {
		data.Avatar = &form.Avatar
	}
	if form.NickName != "" {
		data.NickName = &form.NickName
	}
	if err := updateUser(c, data); err == nil {
		createLog(c, user_log_type.EventEdit, "修改账户资料", "修改账户资料")
		c.Success("修改成功")
	} else {
		c.Error("修改失败")
	}
}

// updateUser 只允许修改个人资料和安全信息。
func updateUser(c *context.Context, data *repositoryUser.UpdateUser) error {
	u := c.GetUserInfo()
	if u.IsAdmin {
		return service.Admin.UpdateUser(u.Id, &repositoryAdmin.UpdateAdmin{
			NickName: data.NickName,
			Avatar:   data.Avatar,
			Account:  data.Account,
			Phone:    data.Phone,
			Email:    data.Email,
			Password: data.Password,
		})
	}
	return service.User.UpdateUser(u.Id, data)
}

// createLog 后台账户记录操作日志
func createLog(c *context.Context, event int, title, content string) {
	u := c.GetUserInfo()
	if u.IsAdmin {
		_ = service.Admin.CreateLog(u.Id, c.GetRequestId(), c.GetRequestIp(), event, title, content)
	}
}
