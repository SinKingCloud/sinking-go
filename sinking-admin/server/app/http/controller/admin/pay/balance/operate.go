package balance

import (
	"fmt"
	"server/app/enum/user_log_type"
	"server/app/service"
	"server/app/util/context"
)

// Operate 操作用户余额
func Operate(c *context.Context) {
	var form struct {
		UserId          int64   `json:"user_id" default:"0" validate:"numeric,min=1" label:"用户ID"`
		Money           float64 `json:"money" default:"0" validate:"numeric" label:"金额"`
		IsOperateFrozen bool    `json:"is_operate_frozen" default:"false" label:"是否操作冻结余额"`
		Describe        string  `json:"describe" default:"" validate:"omitempty" label:"描述"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	name, err := service.Pay.OperateBalance(form.UserId, form.Money, form.IsOperateFrozen, c.GetUserInfo().Id, form.Describe)
	if err != nil {
		c.Error(err.Error())
		return
	}
	_ = service.Admin.CreateLog(c.GetUserInfo().Id, c.GetRequestId(), c.GetRequestIp(), user_log_type.EventEdit, name, fmt.Sprintf("%s：用户[%d]，金额[%.4f]", name, form.UserId, form.Money))
	c.Success("操作成功")
}
