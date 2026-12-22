package route

import (
	adminCluster "server/app/http/controller/admin/cluster"
	adminConfig "server/app/http/controller/admin/config"
	adminNode "server/app/http/controller/admin/node"
	adminPerson "server/app/http/controller/admin/person"
	adminSystem "server/app/http/controller/admin/system"
	apiCluster "server/app/http/controller/api/cluster"
	apiConfig "server/app/http/controller/api/config"
	apiNode "server/app/http/controller/api/node"
	"server/app/http/controller/auth"
	"server/app/http/middleware"
	"server/app/util/context"
	"server/public"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

func loadApp(s *sinking_web.Engine) {
	loadMiddleware(s)
	loadAuthRoute(s)
	loadApiRoute(s)
	loadAdminRoute(s)
	loadStaticRoute(s)
}

// loadMiddleware 中间件
func loadMiddleware(s *sinking_web.Engine) {
	s.Use(context.HandleFunc(middleware.Cors))
}

// loadStaticRoute 静态资源
func loadStaticRoute(s *sinking_web.Engine) {
	s.ANY("/", context.HandleFunc(public.Static))
	s.ANY("/*", context.HandleFunc(public.Static))
}

// loadAuthRoute 授权路由
func loadAuthRoute(s *sinking_web.Engine) {
	g := s.Group("/auth")
	g.ANY("/login", context.HandleFunc(auth.Login))     // 账号登录
	g.ANY("/logout", context.HandleFunc(auth.Logout))   // 注销登录
	g.ANY("/captcha", context.HandleFunc(auth.Captcha)) // 滑块验证
	g.ANY("/info", context.HandleFunc(auth.Info))       // 站点信息
}

// loadApiRoute 开放接口路由
func loadApiRoute(s *sinking_web.Engine) {
	g := s.Group("/api")
	g.Use(context.HandleFunc(middleware.CheckToken))
	cluster := g.Group("/cluster")
	{
		cluster.ANY("/testing", context.HandleFunc(apiCluster.Testing))   // 节点测试
		cluster.ANY("/register", context.HandleFunc(apiCluster.Register)) // 注册集群
		cluster.ANY("/node", context.HandleFunc(apiCluster.Node))         // 服务列表
		cluster.ANY("/config", context.HandleFunc(apiCluster.Config))     // 配置列表
		cluster.ANY("/lock", context.HandleFunc(apiCluster.Lock))         // 分布式锁
		cluster.ANY("/delete", context.HandleFunc(apiCluster.Delete))     // 删除数据
		cluster.ANY("/create", context.HandleFunc(apiCluster.Create))     // 创建数据
		cluster.ANY("/update", context.HandleFunc(apiCluster.Update))     // 更新数据
	}
	node := g.Group("/node")
	{
		node.ANY("/register", context.HandleFunc(apiNode.Register)) // 注册服务
		node.ANY("/sync", context.HandleFunc(apiNode.Sync))         // 同步服务
	}
	config := g.Group("/config")
	{
		config.ANY("/sync", context.HandleFunc(apiConfig.Sync)) // 同步配置
	}
}

// loadAdminRoute 后台管理路由
func loadAdminRoute(s *sinking_web.Engine) {
	g := s.Group("/admin")
	g.Use(context.HandleFunc(middleware.CheckLogin))
	person := g.Group("/person")
	{
		person.ANY("/info", context.HandleFunc(adminPerson.Info))         // 个人信息
		person.ANY("/password", context.HandleFunc(adminPerson.Password)) // 修改密码
		person.ANY("/log", context.HandleFunc(adminPerson.Log))           // 操作日志
	}
	system := g.Group("/system")
	{
		system.ANY("/overview", context.HandleFunc(adminSystem.Overview)) // 统计数据
		system.ANY("/enum", context.HandleFunc(adminSystem.Enum))         // 枚举类型
		system.ANY("/config", context.HandleFunc(adminSystem.Config))     // 系统配置
	}
	cluster := g.Group("/cluster")
	{
		cluster.ANY("/list", context.HandleFunc(adminCluster.List)) // 集群列表
	}
	node := g.Group("/node")
	{
		node.ANY("/list", context.HandleFunc(adminNode.List))     // 节点列表
		node.ANY("/update", context.HandleFunc(adminNode.Update)) // 编辑节点
		node.ANY("/delete", context.HandleFunc(adminNode.Delete)) // 删除节点
	}
	config := g.Group("/config")
	{
		config.ANY("/list", context.HandleFunc(adminConfig.List))     // 配置列表
		config.ANY("/info", context.HandleFunc(adminConfig.Info))     // 配置信息
		config.ANY("/update", context.HandleFunc(adminConfig.Update)) // 编辑配置
		config.ANY("/create", context.HandleFunc(adminConfig.Create)) // 创建配置
		config.ANY("/delete", context.HandleFunc(adminConfig.Delete)) // 删除配置
	}
}
