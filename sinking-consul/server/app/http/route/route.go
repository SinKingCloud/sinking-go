package route

import (
	"net"
	"strconv"

	"server/global"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// loadErrorHandle 设置错误回调
func loadErrorHandle(s *sinking_web.Engine) {
	//设置错误回调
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
}

// Init 注册路由并同步绑定端口，监听失败时不启动后台任务。
func Init() (*Server, error) {
	r := sinking_web.Default()
	r.SetDebugMode(global.App.IsDebug())
	loadErrorHandle(r)
	loadApp(r)
	host, port := global.App.ServerAddr()
	listener, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil, err
	}
	return &Server{listener: listener, engine: r}, nil
}
