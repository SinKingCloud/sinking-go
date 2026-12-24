package install

import (
	"net/http"

	"server/app/util/context"
	"server/public"
)

// Index 安装页面
func Index(c *context.Context) {
	c.SetHeader("X-Frame-Options", "DENY")
	http.ServeFileFS(c.Writer, c.Request, public.Install, "install/index.html")
}
