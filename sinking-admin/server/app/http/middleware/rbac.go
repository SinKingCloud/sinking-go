package middleware

import (
	"strings"

	"server/app/service"
	"server/app/util/context"
)

// Rbac rbac权限拦截
func Rbac(c *context.Context) {
	user := c.GetUserInfo()
	if user != nil && user.Id > 0 {
		err := service.Rbac.CheckUserHasPermission(user.Id, strings.TrimRight(c.Request.URL.Path, "/"))
		if err != nil {
			c.NotAllow("暂无权限访问此内容")
			c.Abort()
			return
		}
	}
	c.Next()
}
