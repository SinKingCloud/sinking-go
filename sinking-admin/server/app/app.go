package app

import (
	"errors"

	"server/app/http"
	"server/app/service"
	"server/app/util/daemon"
	"server/bootstrap"
)

// Run 先绑定端口，再按配置决定直接启动业务或等待安装。
func Run(lifecycle daemon.Lifecycle) (err error) {
	defer func() {
		err = errors.Join(err, bootstrap.Close())
	}()
	installed, err := bootstrap.Load()
	if err != nil {
		return err
	}
	select {
	case <-lifecycle.Stop:
		return nil
	default:
	}

	server, err := http.NewServer()
	if err != nil {
		return err
	}
	defer service.Close()
	defer server.Close()

	if installed {
		if err := bootstrap.Start(lifecycle.Stop); err != nil {
			return err
		}
	}
	return server.Run(lifecycle, installed)
}
