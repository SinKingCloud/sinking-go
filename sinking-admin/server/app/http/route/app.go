package route

import (
	adminConfig "server/app/http/controller/admin/config"
	adminCron "server/app/http/controller/admin/cron"
	adminDashboard "server/app/http/controller/admin/dashboard"
	adminMaster "server/app/http/controller/admin/master"
	adminMenu "server/app/http/controller/admin/menu"
	adminPage "server/app/http/controller/admin/page"
	adminPayBalance "server/app/http/controller/admin/pay/balance"
	adminPayChannel "server/app/http/controller/admin/pay/channel"
	adminPayConfig "server/app/http/controller/admin/pay/config"
	adminPayLog "server/app/http/controller/admin/pay/log"
	adminPayOrder "server/app/http/controller/admin/pay/order"
	adminPermission "server/app/http/controller/admin/permission"
	adminPerson "server/app/http/controller/admin/person"
	adminRole "server/app/http/controller/admin/role"
	adminStorageChannel "server/app/http/controller/admin/storage/channel"
	adminStorageFile "server/app/http/controller/admin/storage/file"
	adminStorageScene "server/app/http/controller/admin/storage/scene"
	adminUser "server/app/http/controller/admin/user"
	"server/app/http/controller/auth"
	"server/app/http/controller/callback"
	"server/app/http/controller/pay"
	controllerPerson "server/app/http/controller/person"
	"server/app/http/controller/socket"
	storageFile "server/app/http/controller/storage/file"
	storageUpload "server/app/http/controller/storage/upload"
	"server/app/http/controller/system"
	userMessage "server/app/http/controller/user/message"
	userPayBalance "server/app/http/controller/user/pay/balance"
	userPayOrder "server/app/http/controller/user/pay/order"
	userSecurity "server/app/http/controller/user/security"
	"server/app/http/middleware"
	"server/app/service"
	"server/app/util/context"
	"server/public"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// LoadRoutes 加载应用路由
func (s *Server) LoadRoutes() {
	r := s.engine
	loadErrorHandle(r)
	loadMiddleware(r)
	loadSystemRoute(r)
	loadAuthRoute(r)
	loadAdminRoute(r)
	loadUserRoute(r)
	loadStorageRoute(r)
	loadPayRoute(r)
	loadCallbackRoute(r)
	loadSocketRoute(r)
	loadStaticRoute(r)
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

// loadSystemRoute 系统路由
func loadSystemRoute(s *sinking_web.Engine) {
	s.ANY("/info", context.HandleFunc(system.Info)) //网站信息
	s.ANY("/enum", context.HandleFunc(system.Enum)) //枚举数据
}

// loadAuthRoute 认证路由
func loadAuthRoute(s *sinking_web.Engine) {
	g := s.Group("/auth")
	g.ANY("/login", context.HandleFunc(auth.Login))     //账户登陆
	g.ANY("/logout", context.HandleFunc(auth.Logout))   //登陆注销
	g.ANY("/captcha", context.HandleFunc(auth.Captcha)) //滑块验证
	g.ANY("/sms", context.HandleFunc(auth.Sms))         //发送短信
	g.ANY("/mail", context.HandleFunc(auth.Mail))       //发送邮件
	g.ANY("/socket", context.HandleFunc(auth.Socket))   //获取socket连接信息
}

// loadAdminRoute 加载后台路由
func loadAdminRoute(s *sinking_web.Engine) {
	const prefix = "/admin"
	g := s.Group(prefix)
	g.Use(
		context.HandleFunc(middleware.CheckLogin(true)),
		context.HandleFunc(middleware.Rbac),
	)
	dashboard := g.Group("/dashboard")
	{
		dashboard.ANY("/service", context.HandleFunc(adminDashboard.Service)) //服务数量
	}
	page := g.Group("/page")
	{
		page.ANY("/menu", context.HandleFunc(adminPage.Menu))       //菜单列表
		page.ANY("/control", context.HandleFunc(adminPage.Control)) //控件列表
	}
	person := g.Group("/person")
	{
		person.ANY("/info", context.HandleFunc(controllerPerson.Info))     //个人信息
		person.ANY("/log", context.HandleFunc(adminPerson.Log))            //操作日志
		person.ANY("/update", context.HandleFunc(controllerPerson.Update)) //修改资料
	}
	security := g.Group("/security")
	{
		security.ANY("/session", context.HandleFunc(controllerPerson.Session))   //会话列表
		security.ANY("/logout", context.HandleFunc(controllerPerson.Logout))     //注销会话
		security.ANY("/verify", context.HandleFunc(controllerPerson.Verify))     //安全验证
		security.ANY("/password", context.HandleFunc(controllerPerson.Password)) //修改密码
		security.ANY("/email", context.HandleFunc(controllerPerson.Email))       //修改邮箱
		security.ANY("/phone", context.HandleFunc(controllerPerson.Phone))       //修改手机
		security.ANY("/account", context.HandleFunc(controllerPerson.Account))   //修改账号
	}

	// 注册后台路由并收集接口权限
	permissions := make(map[string]string)
	ANY := func(path, name string, handler func(*context.Context)) {
		g.ANY(path, context.HandleFunc(handler))
		permissions[prefix+path] = name
	}

	// 系统配置与计划任务
	{
		ANY("/config/ui", "界面配置", adminConfig.Ui)
		ANY("/config/web", "网站配置", adminConfig.Web)
		ANY("/config/aliyun", "阿里云配置", adminConfig.Aliyun)

		ANY("/cron/list", "任务列表", adminCron.List)
		ANY("/cron/update", "更新任务", adminCron.Update)
		ANY("/cron/delete", "删除任务", adminCron.Delete)
		ANY("/cron/create", "创建任务", adminCron.Create)
		ANY("/cron/info", "任务详情", adminCron.Info)
		ANY("/cron/run", "执行任务", adminCron.Run)
		ANY("/cron/log", "任务日志", adminCron.Log)
	}
	// 文件存储
	{
		ANY("/storage/channel/list", "存储列表", adminStorageChannel.List)
		ANY("/storage/channel/info", "存储详情", adminStorageChannel.Info)
		ANY("/storage/channel/create", "创建存储", adminStorageChannel.Create)
		ANY("/storage/channel/delete", "删除存储", adminStorageChannel.Delete)
		ANY("/storage/channel/update", "更新存储", adminStorageChannel.Update)

		ANY("/storage/file/list", "文件列表", adminStorageFile.List)
		ANY("/storage/file/delete", "删除文件", adminStorageFile.Delete)
		ANY("/storage/file/update", "修改文件", adminStorageFile.Update)

		ANY("/storage/scene/list", "场景列表", adminStorageScene.List)
		ANY("/storage/scene/create", "创建场景", adminStorageScene.Create)
		ANY("/storage/scene/delete", "删除场景", adminStorageScene.Delete)
		ANY("/storage/scene/update", "更新场景", adminStorageScene.Update)
	}
	// 管理员、菜单与权限
	{
		ANY("/master/role", "分配角色", adminMaster.Role)
		ANY("/master/list", "管理员列表", adminMaster.List)
		ANY("/master/create", "创建管理员", adminMaster.Create)
		ANY("/master/update", "修改管理员", adminMaster.Update)
		ANY("/master/delete", "删除管理员", adminMaster.Delete)
		ANY("/master/session", "管理员会话列表", adminMaster.Session)
		ANY("/master/log", "管理员操作日志", adminMaster.Log)
		ANY("/master/logout", "注销管理员会话", adminMaster.Logout)

		ANY("/menu/list", "菜单列表", adminMenu.List)
		ANY("/menu/info", "菜单或控件详情", adminMenu.Info)
		ANY("/menu/controls", "查看页面控件列表", adminMenu.Controls)
		ANY("/menu/create", "创建页面或控件", adminMenu.Create)
		ANY("/menu/update", "修改页面或控件", adminMenu.Update)
		ANY("/menu/delete", "删除页面或控件", adminMenu.Delete)

		ANY("/permission/list", "权限列表", adminPermission.List)
		ANY("/permission/create", "创建权限", adminPermission.Create)
		ANY("/permission/update", "修改权限", adminPermission.Update)
		ANY("/permission/delete", "删除权限", adminPermission.Delete)

		ANY("/role/list", "角色列表", adminRole.List)
		ANY("/role/info", "角色详情", adminRole.Info)
		ANY("/role/menu", "角色菜单", adminRole.Menu)
		ANY("/role/create", "创建角色", adminRole.Create)
		ANY("/role/update", "修改角色", adminRole.Update)
		ANY("/role/delete", "删除角色", adminRole.Delete)
	}
	// 支付管理
	{
		ANY("/pay/config", "支付配置", adminPayConfig.Pay)

		ANY("/pay/balance/info", "用户余额详情", adminPayBalance.Info)
		ANY("/pay/balance/operate", "用户余额操作", adminPayBalance.Operate)
		ANY("/pay/balance/log", "用户余额明细", adminPayBalance.Log)

		ANY("/pay/channel/list", "支付通道列表", adminPayChannel.List)
		ANY("/pay/channel/update", "更新支付通道", adminPayChannel.Update)
		ANY("/pay/channel/create", "创建支付通道", adminPayChannel.Create)
		ANY("/pay/channel/delete", "删除支付通道", adminPayChannel.Delete)
		ANY("/pay/channel/info", "支付通道详情", adminPayChannel.Info)

		ANY("/pay/log/list", "订单日志列表", adminPayLog.List)
		ANY("/pay/log/info", "订单日志详情", adminPayLog.Info)

		ANY("/pay/order/list", "系统订单列表", adminPayOrder.List)
		ANY("/pay/order/info", "系统订单详情", adminPayOrder.Info)
		ANY("/pay/order/deliver", "系统订单发货", adminPayOrder.Deliver)
		ANY("/pay/order/refound", "系统订单退款", adminPayOrder.Refound)
		ANY("/pay/order/clear", "系统订单清理", adminPayOrder.Clear)
	}
	// 用户管理
	{
		ANY("/user/list", "用户列表数据", adminUser.List)
		ANY("/user/update", "修改用户信息", adminUser.Update)
		ANY("/user/session", "用户会话列表", adminUser.Session)
		ANY("/user/logout", "注销用户会话", adminUser.Logout)
		ANY("/user/certificate", "用户实名信息", adminUser.Certificate)
	}
	service.Rbac.RegisterPermissions(permissions)
}

// loadUserRoute 用户路由
func loadUserRoute(s *sinking_web.Engine) {
	g := s.Group("/user")
	g.Use(context.HandleFunc(middleware.CheckLogin(false)))
	message := g.Group("/message")
	{
		message.ANY("/list", context.HandleFunc(userMessage.List))     //消息列表
		message.ANY("/info", context.HandleFunc(userMessage.Info))     //消息详情
		message.ANY("/read", context.HandleFunc(userMessage.Read))     //消息已读
		message.ANY("/delete", context.HandleFunc(userMessage.Delete)) //删除消息
		message.ANY("/clear", context.HandleFunc(userMessage.Clear))   //清空消息
	}
	payGroup := g.Group("/pay")
	{
		balance := payGroup.Group("/balance")
		{
			balance.ANY("/info", context.HandleFunc(userPayBalance.Info))         //余额信息
			balance.ANY("/log", context.HandleFunc(userPayBalance.Log))           //余额日志
			balance.ANY("/recharge", context.HandleFunc(userPayBalance.Recharge)) //在线充值
		}
		order := payGroup.Group("/order")
		{
			order.ANY("/list", context.HandleFunc(userPayOrder.List)) //订单列表
			order.ANY("/log", context.HandleFunc(userPayOrder.Log))   //订单日志
		}
	}
	person := g.Group("/person")
	{
		person.ANY("/info", context.HandleFunc(controllerPerson.Info))     //个人信息
		person.ANY("/update", context.HandleFunc(controllerPerson.Update)) //修改资料
	}
	security := g.Group("/security")
	{
		security.ANY("/certificate", context.HandleFunc(userSecurity.Certificate)) //实名认证
		security.ANY("/session", context.HandleFunc(controllerPerson.Session))     //会话列表
		security.ANY("/logout", context.HandleFunc(controllerPerson.Logout))       //注销会话
		security.ANY("/verify", context.HandleFunc(controllerPerson.Verify))       //安全验证
		security.ANY("/password", context.HandleFunc(controllerPerson.Password))   //修改密码
		security.ANY("/email", context.HandleFunc(controllerPerson.Email))         //修改邮箱
		security.ANY("/phone", context.HandleFunc(controllerPerson.Phone))         //修改手机
		security.ANY("/account", context.HandleFunc(controllerPerson.Account))     //修改账号
	}
}

// loadStorageRoute 存储路由
func loadStorageRoute(s *sinking_web.Engine) {
	g := s.Group("/storage")
	g.ANY("/preview/:scene_id/:hash", context.HandleFunc(storageFile.Preview)) //文件预览
	upload := g.Group("/upload")
	{
		upload.ANY("/simple", context.HandleFunc(storageUpload.Simple)) //简单上传
		upload.ANY("/chunk", context.HandleFunc(storageUpload.Chunk))   //分片上传
	}
}

// loadPayRoute 支付路由
func loadPayRoute(s *sinking_web.Engine) {
	g := s.Group("/pay")
	g.ANY("/config", context.HandleFunc(pay.Config)) //支付配置
	g.ANY("/submit", context.HandleFunc(pay.Submit)) //支付提交
}

// loadCallbackRoute 第三方回调
func loadCallbackRoute(s *sinking_web.Engine) {
	g := s.Group("/callback")
	g.ANY("/pay/:id/:method", context.HandleFunc(callback.Pay))     //支付回调
	g.ANY("/certificate", context.HandleFunc(callback.Certificate)) //实名认证回调
}

// loadSocketRoute 推送路由
func loadSocketRoute(s *sinking_web.Engine) {
	s.ANY("/socket", context.HandleFunc(socket.Socket)) //消息推送
}
