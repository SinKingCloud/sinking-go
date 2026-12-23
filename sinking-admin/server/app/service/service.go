package service

import (
	"server/app/queue"
	repositoryAdmin "server/app/repository/admin"
	repositoryAdminConfig "server/app/repository/admin_config"
	repositoryAdminLog "server/app/repository/admin_log"
	repositoryAdminRole "server/app/repository/admin_role"
	repositoryAdminSession "server/app/repository/admin_session"
	repositoryConfig "server/app/repository/config"
	repositoryFile "server/app/repository/file"
	repositoryFileChannel "server/app/repository/file_channel"
	repositoryFileScene "server/app/repository/file_scene"
	repositoryPayBalance "server/app/repository/pay_balance"
	repositoryPayBalanceLog "server/app/repository/pay_balance_log"
	repositoryPayChannel "server/app/repository/pay_channel"
	repositoryPayOrder "server/app/repository/pay_order"
	repositoryPayOrderLog "server/app/repository/pay_order_log"
	repositoryRbacMenu "server/app/repository/rbac_menu"
	repositoryRbacMenuPermission "server/app/repository/rbac_menu_permission"
	repositoryRbacPermission "server/app/repository/rbac_permission"
	repositoryRbacRole "server/app/repository/rbac_role"
	repositoryRbacRoleMenu "server/app/repository/rbac_role_menu"
	repositoryTask "server/app/repository/task"
	repositoryTaskLog "server/app/repository/task_log"
	repositoryUser "server/app/repository/user"
	repositoryUserConfig "server/app/repository/user_config"
	repositoryUserMessage "server/app/repository/user_message"
	repositoryUserRealAuth "server/app/repository/user_real_auth"
	repositoryUserSession "server/app/repository/user_session"
	serviceAdmin "server/app/service/admin"
	serviceConfig "server/app/service/config"
	servicePay "server/app/service/pay"
	serviceRbac "server/app/service/rbac"
	serviceSocket "server/app/service/socket"
	serviceStorage "server/app/service/storage"
	serviceTask "server/app/service/task"
	serviceUser "server/app/service/user"
	serviceVerify "server/app/service/verify"
	"server/global"
)

// service实例
var (
	Admin   serviceAdmin.Service
	Config  serviceConfig.Service
	Pay     servicePay.Service
	Rbac    serviceRbac.Service
	Socket  serviceSocket.Service
	Storage serviceStorage.Service
	Task    serviceTask.Service
	User    serviceUser.Service
	Verify  serviceVerify.Service
)

// Init 初始化service
func Init() {
	database := global.App.Database
	cache := global.App.Cache
	adminRepository := repositoryAdmin.NewRepository(database)
	adminConfigRepository := repositoryAdminConfig.NewRepository(database)
	adminLogRepository := repositoryAdminLog.NewRepository(database)
	adminRoleRepository := repositoryAdminRole.NewRepository(database)
	adminSessionRepository := repositoryAdminSession.NewRepository(database)
	configRepository := repositoryConfig.NewRepository(database)
	fileRepository := repositoryFile.NewRepository(database)
	fileChannelRepository := repositoryFileChannel.NewRepository(database)
	fileSceneRepository := repositoryFileScene.NewRepository(database)
	payBalanceRepository := repositoryPayBalance.NewRepository(database)
	payBalanceLogRepository := repositoryPayBalanceLog.NewRepository(database)
	payChannelRepository := repositoryPayChannel.NewRepository(database)
	payOrderRepository := repositoryPayOrder.NewRepository(database)
	payOrderLogRepository := repositoryPayOrderLog.NewRepository(database)
	rbacMenuRepository := repositoryRbacMenu.NewRepository(database)
	rbacMenuPermissionRepository := repositoryRbacMenuPermission.NewRepository(database)
	rbacPermissionRepository := repositoryRbacPermission.NewRepository(database)
	rbacRoleRepository := repositoryRbacRole.NewRepository(database)
	rbacRoleMenuRepository := repositoryRbacRoleMenu.NewRepository(database)
	taskRepository := repositoryTask.NewRepository(database)
	taskLogRepository := repositoryTaskLog.NewRepository(database)
	userRepository := repositoryUser.NewRepository(database)
	userConfigRepository := repositoryUserConfig.NewRepository(database)
	userMessageRepository := repositoryUserMessage.NewRepository(database)
	userRealAuthRepository := repositoryUserRealAuth.NewRepository(database)
	userSessionRepository := repositoryUserSession.NewRepository(database)

	Config = serviceConfig.NewService(configRepository, adminConfigRepository, userConfigRepository, cache)
	Task = serviceTask.NewService(taskLogRepository, taskRepository, cache, database, queue.Task, queue.Reload, queue.Log)
	Verify = serviceVerify.NewService(adminRepository, userRepository, Config, cache)
	Rbac = serviceRbac.NewService(adminRoleRepository, rbacRoleRepository, rbacRoleMenuRepository, rbacMenuRepository, rbacMenuPermissionRepository, rbacPermissionRepository, database, cache)
	Admin = serviceAdmin.NewService(adminRepository, adminSessionRepository, adminLogRepository, adminConfigRepository, adminRoleRepository, Verify, Rbac, Task, database, cache, global.App.Redis.GetClient(), queue.UserLog)
	Socket = serviceSocket.NewService(userSessionRepository, cache, queue.Socket)
	User = serviceUser.NewService(userRepository, userRealAuthRepository, userMessageRepository, userSessionRepository, Verify, Config, Socket, Task, database, cache, queue.Message)
	Storage = serviceStorage.NewService(fileChannelRepository, fileSceneRepository, fileRepository, cache)
	Pay = servicePay.NewService(payChannelRepository, payOrderRepository, payOrderLogRepository, payBalanceRepository, payBalanceLogRepository, Config, Task, database, cache)
}

// Start 启动计划任务和实例心跳
func Start(stop <-chan struct{}) error {
	select {
	case <-stop:
		return nil
	default:
	}
	if err := Task.Start(); err != nil {
		return err
	}
	Admin.Start()
	return nil
}

// Close 停止后台生产者，等队列转发完消息后再断开本机连接。
func Close() {
	if Task != nil {
		Task.Close()
	}
	if Admin != nil {
		Admin.Close()
	}
	queue.Close()
	if Socket != nil {
		Socket.Close()
	}
}
