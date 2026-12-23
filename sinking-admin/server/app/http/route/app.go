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
	"server/app/util/context"
	"server/public"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

func loadApp(s *sinking_web.Engine) {
	loadMiddleware(s)
	loadSystemRoute(s)
	loadAuthRoute(s)
	loadAdminRoute(s)
	loadUserRoute(s)
	loadStorageRoute(s)
	loadPayRoute(s)
	loadCallbackRoute(s)
	loadSocketRoute(s)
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

// loadAdminRoute 后台路由
func loadAdminRoute(s *sinking_web.Engine) {
	g := s.Group("/admin")
	g.Use(
		context.HandleFunc(middleware.CheckLogin(true)),
		context.HandleFunc(middleware.Rbac),
	)
	config := g.Group("/config")
	{
		config.ANY("/ui", context.HandleFunc(adminConfig.Ui))         //界面配置
		config.ANY("/web", context.HandleFunc(adminConfig.Web))       //网站配置
		config.ANY("/aliyun", context.HandleFunc(adminConfig.Aliyun)) //阿里云配置
	}
	cron := g.Group("/cron")
	{
		cron.ANY("/list", context.HandleFunc(adminCron.List))     //任务列表
		cron.ANY("/update", context.HandleFunc(adminCron.Update)) //更新任务
		cron.ANY("/delete", context.HandleFunc(adminCron.Delete)) //删除任务
		cron.ANY("/create", context.HandleFunc(adminCron.Create)) //创建任务
		cron.ANY("/info", context.HandleFunc(adminCron.Info))     //任务详情
		cron.ANY("/run", context.HandleFunc(adminCron.Run))       //执行任务
		cron.ANY("/log", context.HandleFunc(adminCron.Log))       //任务日志
	}
	dashboard := g.Group("/dashboard")
	{
		dashboard.ANY("/service", context.HandleFunc(adminDashboard.Service)) //服务数量
	}
	storageChannel := g.Group("/storage/channel")
	{
		storageChannel.ANY("/list", context.HandleFunc(adminStorageChannel.List))     //存储列表
		storageChannel.ANY("/info", context.HandleFunc(adminStorageChannel.Info))     //存储详情
		storageChannel.ANY("/create", context.HandleFunc(adminStorageChannel.Create)) //创建存储
		storageChannel.ANY("/delete", context.HandleFunc(adminStorageChannel.Delete)) //删除存储
		storageChannel.ANY("/update", context.HandleFunc(adminStorageChannel.Update)) //更新存储
	}
	storageFile := g.Group("/storage/file")
	{
		storageFile.ANY("/list", context.HandleFunc(adminStorageFile.List))     //文件列表
		storageFile.ANY("/delete", context.HandleFunc(adminStorageFile.Delete)) //删除文件
		storageFile.ANY("/update", context.HandleFunc(adminStorageFile.Update)) //修改文件
	}
	storageScene := g.Group("/storage/scene")
	{
		storageScene.ANY("/list", context.HandleFunc(adminStorageScene.List))     //场景列表
		storageScene.ANY("/create", context.HandleFunc(adminStorageScene.Create)) //创建场景
		storageScene.ANY("/delete", context.HandleFunc(adminStorageScene.Delete)) //删除场景
		storageScene.ANY("/update", context.HandleFunc(adminStorageScene.Update)) //更新场景
	}
	master := g.Group("/master")
	{
		master.ANY("/role", context.HandleFunc(adminMaster.Role))       //分配角色
		master.ANY("/list", context.HandleFunc(adminMaster.List))       //管理员列表
		master.ANY("/create", context.HandleFunc(adminMaster.Create))   //创建管理员
		master.ANY("/update", context.HandleFunc(adminMaster.Update))   //修改管理员
		master.ANY("/delete", context.HandleFunc(adminMaster.Delete))   //删除管理员
		master.ANY("/session", context.HandleFunc(adminMaster.Session)) //管理员会话列表
		master.ANY("/log", context.HandleFunc(adminMaster.Log))         //管理员操作日志
		master.ANY("/logout", context.HandleFunc(adminMaster.Logout))   //注销管理员会话
	}
	menu := g.Group("/menu")
	{
		menu.ANY("/list", context.HandleFunc(adminMenu.List))         //菜单列表
		menu.ANY("/info", context.HandleFunc(adminMenu.Info))         //菜单或控件详情
		menu.ANY("/controls", context.HandleFunc(adminMenu.Controls)) //查看页面控件列表
		menu.ANY("/create", context.HandleFunc(adminMenu.Create))     //创建页面或控件
		menu.ANY("/update", context.HandleFunc(adminMenu.Update))     //修改页面或控件
		menu.ANY("/delete", context.HandleFunc(adminMenu.Delete))     //删除页面或控件
	}
	page := g.Group("/page")
	{
		page.ANY("/menu", context.HandleFunc(adminPage.Menu))       //菜单列表
		page.ANY("/control", context.HandleFunc(adminPage.Control)) //控件列表
	}
	pay := g.Group("/pay")
	{
		pay.ANY("/config", context.HandleFunc(adminPayConfig.Pay)) //支付配置
	}
	payBalance := g.Group("/pay/balance")
	{
		payBalance.ANY("/info", context.HandleFunc(adminPayBalance.Info))       //用户余额详情
		payBalance.ANY("/operate", context.HandleFunc(adminPayBalance.Operate)) //用户余额操作
		payBalance.ANY("/log", context.HandleFunc(adminPayBalance.Log))         //用户余额明细
	}
	payChannel := g.Group("/pay/channel")
	{
		payChannel.ANY("/list", context.HandleFunc(adminPayChannel.List))     //支付通道列表
		payChannel.ANY("/update", context.HandleFunc(adminPayChannel.Update)) //更新支付通道
		payChannel.ANY("/create", context.HandleFunc(adminPayChannel.Create)) //创建支付通道
		payChannel.ANY("/delete", context.HandleFunc(adminPayChannel.Delete)) //删除支付通道
		payChannel.ANY("/info", context.HandleFunc(adminPayChannel.Info))     //支付通道详情
	}
	payLog := g.Group("/pay/log")
	{
		payLog.ANY("/list", context.HandleFunc(adminPayLog.List)) //订单日志列表
		payLog.ANY("/info", context.HandleFunc(adminPayLog.Info)) //订单日志详情
	}
	payOrder := g.Group("/pay/order")
	{
		payOrder.ANY("/list", context.HandleFunc(adminPayOrder.List))       //系统订单列表
		payOrder.ANY("/info", context.HandleFunc(adminPayOrder.Info))       //系统订单详情
		payOrder.ANY("/deliver", context.HandleFunc(adminPayOrder.Deliver)) //系统订单发货
		payOrder.ANY("/refound", context.HandleFunc(adminPayOrder.Refound)) //系统订单退款
		payOrder.ANY("/clear", context.HandleFunc(adminPayOrder.Clear))     //系统订单清理
	}
	permission := g.Group("/permission")
	{
		permission.ANY("/list", context.HandleFunc(adminPermission.List))     //权限列表
		permission.ANY("/create", context.HandleFunc(adminPermission.Create)) //创建权限
		permission.ANY("/update", context.HandleFunc(adminPermission.Update)) //修改权限
		permission.ANY("/delete", context.HandleFunc(adminPermission.Delete)) //删除权限
	}
	person := g.Group("/person")
	{
		person.ANY("/info", context.HandleFunc(controllerPerson.Info))     //个人信息
		person.ANY("/log", context.HandleFunc(adminPerson.Log))            //操作日志
		person.ANY("/update", context.HandleFunc(controllerPerson.Update)) //修改资料
	}
	role := g.Group("/role")
	{
		role.ANY("/list", context.HandleFunc(adminRole.List))     //角色列表
		role.ANY("/info", context.HandleFunc(adminRole.Info))     //角色详情
		role.ANY("/menu", context.HandleFunc(adminRole.Menu))     //角色菜单
		role.ANY("/create", context.HandleFunc(adminRole.Create)) //创建角色
		role.ANY("/update", context.HandleFunc(adminRole.Update)) //修改角色
		role.ANY("/delete", context.HandleFunc(adminRole.Delete)) //删除角色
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
	user := g.Group("/user")
	{
		user.ANY("/list", context.HandleFunc(adminUser.List))               //用户列表数据
		user.ANY("/update", context.HandleFunc(adminUser.Update))           //修改用户信息
		user.ANY("/session", context.HandleFunc(adminUser.Session))         //用户会话列表
		user.ANY("/logout", context.HandleFunc(adminUser.Logout))           //注销用户会话
		user.ANY("/certificate", context.HandleFunc(adminUser.Certificate)) //用户实名信息
	}
}

// loadUserRoute 用户路由
func loadUserRoute(s *sinking_web.Engine) {
	g := s.Group("/user")
	message := g.Group("/message")
	message.Use(context.HandleFunc(middleware.CheckLogin(false)))
	{
		message.ANY("/list", context.HandleFunc(userMessage.List))     //消息列表
		message.ANY("/info", context.HandleFunc(userMessage.Info))     //消息详情
		message.ANY("/read", context.HandleFunc(userMessage.Read))     //消息已读
		message.ANY("/delete", context.HandleFunc(userMessage.Delete)) //删除消息
		message.ANY("/clear", context.HandleFunc(userMessage.Clear))   //清空消息
	}
	payBalance := g.Group("/pay/balance")
	payBalance.Use(context.HandleFunc(middleware.CheckLogin(false)))
	{
		payBalance.ANY("/info", context.HandleFunc(userPayBalance.Info))         //余额信息
		payBalance.ANY("/log", context.HandleFunc(userPayBalance.Log))           //余额日志
		payBalance.ANY("/recharge", context.HandleFunc(userPayBalance.Recharge)) //在线充值
	}
	payOrder := g.Group("/pay/order")
	payOrder.Use(context.HandleFunc(middleware.CheckLogin(false)))
	{
		payOrder.ANY("/list", context.HandleFunc(userPayOrder.List)) //订单列表
		payOrder.ANY("/log", context.HandleFunc(userPayOrder.Log))   //订单日志
	}
	person := g.Group("/person")
	person.Use(context.HandleFunc(middleware.CheckLogin(false)))
	{
		person.ANY("/info", context.HandleFunc(controllerPerson.Info))     //个人信息
		person.ANY("/update", context.HandleFunc(controllerPerson.Update)) //修改资料
	}
	security := g.Group("/security")
	security.Use(context.HandleFunc(middleware.CheckLogin(false)))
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
