package constant

import "time"

const (
	CacheNameWithAdminUserConfig = "SysUserConfig_" //用户应用配置
	CacheTimeWithAdminUserConfig = 600 * 1000       //用户应用配置储存时间

	CacheNameWithSysConfig = "SysConfig_" //系统配置
	CacheTimeWithSysConfig = 600 * 1000   //系统配置储存时间

	CacheNameWithAdminSession = "SysSession_" //用户登陆会话

	CacheNameWithAdminUserInfo = "SysUserInfo_"    //用户信息
	CacheTimeWithAdminUserInfo = int64(600 * 1000) //用户信息储存时间

	CacheNameWithAdminUserVerify = "SysUserVerify_" //安全验证

	CacheNameWithPermission = "Permission_"     //权限信息缓存
	CacheTimeWithPermission = int64(600 * 1000) //权限信息缓存储存时间

	CacheNameWithPermissionEnum = "Enum_permission" //权限枚举缓存
	CacheTimeWithPermissionEnum = int64(600 * 1000) //权限枚举缓存储存时间

	CacheNameWithRoleNameEnum = "Enum_role_names" //角色名称枚举缓存
	CacheTimeWithRoleNameEnum = int64(600 * 1000) //角色名称枚举缓存储存时间

	CacheNameWithUserRoles = "UserRoles_"      //用户角色
	CacheTimeWithUserRoles = int64(600 * 1000) //用户角色信息储存时间

	CacheNameWithRolePermissions = "RolePermissions_" //角色权限
	CacheTimeWithRolePermissions = int64(600 * 1000)  //角色权限储存时间

	CacheNameWithRoleMenus = "RoleMenus_"      //角色菜单
	CacheTimeWithRoleMenus = int64(600 * 1000) //角色菜单储存时间

	CacheNameWithMenus    = "Menus_"                      //菜单信息
	CacheNameWithMenuList = CacheNameWithMenus + "_list_" //菜单列表
	CacheTimeWithMenus    = int64(600 * 1000)             //菜单信息储存时间

	CacheNameWithUserInfo = "WebUserInfo_"    //用户信息
	CacheTimeWithUserInfo = int64(600 * 1000) //用户信息储存时间

	CacheNameWithUserVerify = "UserVerify_" //安全验证

	CacheNameWithUserConfig = "UserConfig_"     //用户应用配置
	CacheTimeWithUserConfig = int64(600 * 1000) //用户应用配置储存时间

	CacheNameWithSession = "Session_"        //用户登陆会话
	CacheTimeWithSession = int64(600 * 1000) //用户登陆会话储存时间

	CacheNameWithRealAuthInfo = "RealAuthInfo_"   //实名认证信息
	CacheTimeWithRealAuthInfo = int64(600 * 1000) //实名认证信息储存时间

	CacheNameWithRealAuthProcess = "RealAuthProcess_"    //实名认证流程
	CacheTimeWithRealAuthProcess = int64(30 * 60 * 1000) //实名认证流程储存时间

	CacheNameWithCaptcha = "Captcha_" //滑块验证码
	CacheTimeWithCaptcha = 600 * 1000 //滑块验证码缓存时间

	CacheNameWithSms = "Sms_"     //短信验证码
	CacheTimeWithSms = 600 * 1000 //短信验证码缓存时间

	CacheNameWithMail = "Mail_"    //邮箱验证码
	CacheTimeWithMail = 600 * 1000 //邮箱缓存时间

	CacheNameWithPayChannel = "PayChannel_"     //通道缓存
	CacheTimeWithPayChannel = int64(600 * 1000) //通道缓存储存时间

	CacheNameWithPayChannelNameEnum = "PayChannelNameEnum" //枚举缓存
	CacheTimeWithPayChannelNameEnum = int64(600 * 1000)    //枚举缓存储存时间

	CacheNameWithPayConfig = "PayConfig"       //支付配置缓存
	CacheTimeWithPayConfig = int64(600 * 1000) //支付配置缓存储存时间

	CacheNameWithBalance = "Balance_"        //余额缓存
	CacheTimeWithBalance = int64(600 * 1000) //余额缓存储存时间

	CacheNameWithSocketToken = "SocketToken_" //token授权
	CacheTimeWithSocketToken = 10 * 60 * 1000 //token授权储存时间

	CacheNameWithSocketRoutes = "SocketRoutes_" //会话连接路由
	CacheTimeWithSocketRoutes = 5 * time.Minute //连接路由有效期
	CacheTimeWithSocketRenew  = 2 * time.Minute //连接路由续期间隔

	CacheNameWithStorageChannel = "StorageChannel_" //通道缓存
	CacheTimeWithStorageChannel = int64(600 * 1000) //通道缓存储存时间

	CacheNameWithScene = "Scene_"          //场景缓存
	CacheTimeWithScene = int64(600 * 1000) //场景缓存储存时间

	CacheNameWithFile = "File_"                        //文件缓存
	CacheTimeWithFile = int64(7 * 24 * 60 * 60 * 1000) // 文件缓存储存时间

	CacheNameWithFilePreview = "FilePreview_"                 //文件预览缓存
	CacheTimeWithFilePreview = int64(7 * 24 * 60 * 60 * 1000) // 文件预览缓存储存时间

	CacheNameWithStorageChannelNameEnum = "StorageChannelNameEnum" //枚举缓存
	CacheTimeWithStorageChannelNameEnum = int64(600 * 1000)        //枚举缓存储存时间

	CacheNameWithSceneNameEnum = "SceneNameEnum"   //枚举缓存
	CacheTimeWithSceneNameEnum = int64(600 * 1000) //枚举缓存储存时间

	CacheNameWithTaskInfo = "TaskInfo_"       //任务信息
	CacheTimeWithTaskInfo = int64(600 * 1000) //任务信息缓存时间
)
