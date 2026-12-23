package app

import (
	"server/app/http/route"
	"server/app/queue"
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

	if err := queue.Init(); err != nil {
		return err
	}
	service.Init()
	if err := service.Rbac.RegisterPermissions(); err != nil {
		return err
	}
	if err := service.Start(stop); err != nil {
		return err
	}
	return server.Run(stop)
}
