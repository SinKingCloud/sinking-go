package app

import (
	"server/app/http/route"
	"server/app/service"
	"server/app/util/daemon"
)

// Run 启动应用，退出时先关闭 HTTP，再释放业务资源。
func Run(lifecycle daemon.Lifecycle) error {
	server, err := route.Init()
	if err != nil {
		return err
	}
	defer service.Close()
	defer server.Close()

	if err := service.Init(lifecycle.Stop); err != nil {
		return err
	}
	return server.Run(lifecycle)
}
