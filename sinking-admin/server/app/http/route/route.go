package route

import (
	"server/global"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// New 创建路由引擎，统一调试模式和错误响应。
func New() *sinking_web.Engine {
	s := sinking_web.Default()
	s.SetDebugMode(global.App.IsDebug())
	s.SetErrorHandle(&sinking_web.ErrorHandel{
		//资源不存在错误
		NotFound: func(c *sinking_web.Context) {
			c.JSON(404, sinking_web.H{
				"code":    404,
				"message": "请求资源不存在",
			})
		},
		//系统错误
		Fail: func(c *sinking_web.Context, code int, message string) {
			c.JSON(500, sinking_web.H{
				"code":    code,
				"message": message,
			})
		},
	})
	return s
}
