package callback

import (
	"server/app/service"
	"server/app/util/context"
)

// Certificate 实名回调
func Certificate(c *context.Context) {
	var form struct {
		CertifyId string `json:"certifyId" default:"" validate:"required" label:"认证ID"`
	}
	if ok, msg := c.ValidatorAll(&form); !ok {
		c.Error(msg)
		return
	}
	_, _, err := service.User.VerifyRealAuth(form.CertifyId)
	if err != nil {
		c.Error(err.Error())
		return
	}
	c.Success("实名成功")
}
