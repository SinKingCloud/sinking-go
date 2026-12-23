package constant

const (
	LockConfigSet      = "LockConfigSet_Sys"   //修改系统配置并发锁
	LockAdminConfigSet = "LockConfigSet_User_" //修改管理员配置并发锁
	LockTimeConfigSet  = 1 * 60 * 1000         //修改配置并发锁最大时间

	LockRole     = "LockRole_"   //角色业务并发锁
	LockTimeRole = 1 * 60 * 1000 //角色业务并发锁最大时间

	LockPermissionRegister     = "LockPermissionRegister" //后台权限注册锁
	LockTimePermissionRegister = 60 * 1000                //后台权限注册锁最大时间

	LockMenuOperate     = "LockMenuOperate" //菜单操作并发锁
	LockTimeMenuOperate = 1 * 60 * 1000     //菜单操作并发锁最大时间

	LockUserOperate     = "LockUserOperate_" //用户操作并发锁
	LockTimeUserOperate = 1 * 60 * 1000      //用户操作并发锁最大时间

	LockUserConfigSet     = "ConfigSet_"  //修改配置并发锁
	LockTimeUserConfigSet = 1 * 60 * 1000 //修改配置并发锁最大时间

	LockUserCreate     = "UserCreate_" //修改配置并发锁
	LockTimeUserCreate = 1 * 60 * 1000 //修改配置并发锁最大时间

	LockRealAuth     = "RealAuth_"   //实名认证并发锁
	LockTimeRealAuth = 5 * 60 * 1000 //实名认证并发锁最大时间

	LockBalanceOperate     = "BalanceOperate_" //余额操作并发锁
	LockTimeBalanceOperate = 1 * 60 * 1000     //余额操作并发锁最大时间

	LockOrderCallback     = "OrderCallback_" //订单回调并发锁
	LockTimeOrderCallback = 1 * 60 * 1000    //订单回调并发锁最大时间

	LockOrderCleanExpiredUnPay     = "OrderCleanExpiredUnPay" //清理过期未支付订单锁
	LockTimeOrderCleanExpiredUnPay = 10 * 60 * 1000           //清理过期未支付订单锁最大时间

	LockTask     = "LockTask_"    // 任务执行并发锁
	LockTimeTask = 60 * 60 * 1000 // 任务执行并发锁最大时间

	LockTaskDispatch     = "LockTaskDispatch_" // 任务派发并发锁
	LockTimeTaskDispatch = 60 * 1000           // 任务派发并发锁最大时间

	LockTaskRun     = LockTask + "Run_" //任务执行去重标记
	LockTimeTaskRun = 60 * 60 * 1000    //任务执行去重标记有效期

	LockVerify     = "LockVerify_" //验证码发送和校验
	LockTimeVerify = 10000

	LockSocketToken     = "Lock" + CacheNameWithSocketToken //连接凭证校验
	LockTimeSocketToken = 30 * 1000

	LockFileUpload     = "LockFileUpload_" //同场景同一文件的上传锁
	LockTimeFileUpload = 30000
)
