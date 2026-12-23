package callback

import (
	"net/http"
	"server/app/service"
	"server/app/util/context"
	"strconv"
)

// Pay 支付回调
func Pay(c *context.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	method := c.Param("method")
	if id <= 0 || method == "" {
		c.Error("参数错误")
		return
	}
	code, header, body, err := service.Pay.Callback(id, c.Request)
	if method == "return" {
		res := 200
		if err != nil {
			res = 500
		}
		c.Redirect(http.StatusFound, service.Pay.GetPayResultPageUrl(res))
	} else {
		for k, v := range header {
			if len(v) > 0 {
				c.SetHeader(k, v[0])
			}
		}
		c.String(code, "%s", body)
	}
}
