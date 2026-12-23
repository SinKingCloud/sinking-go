package person

import (
	"server/app/enum/user_log_type"
	repositoryUser "server/app/repository/user"
	"server/app/util/context"
)

// Account 修改账号
func Account(c *context.Context) {
	var form struct {
		Account string `json:"account" default:"" validate:"required,alphanum,min=5,max=20" label:"账号"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	u := c.GetUserInfo()
	if u.Account != "" {
		c.Error("您的账户已修改过账号,无需修改")
		return
	}
	if err := updateUser(c, &repositoryUser.UpdateUser{
		Account: &form.Account,
	}); err == nil {
		createLog(c, user_log_type.EventEdit, "修改账户账号", "修改账户账号为["+form.Account+"]")
		c.Success("修改账号成功")
	} else {
		c.Error("修改账号失败")
	}
}
