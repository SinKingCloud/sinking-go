package app

import (
	"server/app/http/route"
	"server/app/service"
)

// Run 启动应用，退出时先关闭 HTTP，再释放业务资源。
func Run(stop <-chan struct{}) error {
	server, err := route.Init()
	if err != nil {
		return err
	}
	defer service.Close()
	defer server.Close()

	if err := service.Init(stop); err != nil {
		return err
	}
	return server.Run(stop)
}
