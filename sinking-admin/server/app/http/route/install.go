package route

import (
	"server/app/http/controller/install"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// LoadInstall 安装路由
func LoadInstall(r *sinking_web.Engine, stop <-chan struct{}, onSuccess func()) {
	r.ANY("/", context.HandleFunc(install.Index))                           // 安装页面
	r.ANY("/test", context.HandleFunc(install.Test))                        // 测试 MySQL 和 Redis 连接
	r.ANY("/install", context.HandleFunc(install.Install(stop, onSuccess))) // 安装
}
