package service

import (
	repositoryCluster "server/app/repository/cluster"
	repositoryConfig "server/app/repository/config"
	repositoryLog "server/app/repository/log"
	repositoryNode "server/app/repository/node"
	serviceAuth "server/app/service/auth"
	serviceCluster "server/app/service/cluster"
	serviceConfig "server/app/service/config"
	serviceLog "server/app/service/log"
	serviceNode "server/app/service/node"
	serviceSetting "server/app/service/setting"
	serviceTask "server/app/service/task"
	"server/global"
)

// service实例
var (
	Log     serviceLog.Service
	Auth    serviceAuth.Service
	Setting serviceSetting.Service
	Cluster serviceCluster.Service
	Node    serviceNode.Service
	Config  serviceConfig.Service
	Task    serviceTask.Service
)

// Init 初始化服务
func Init() {
	conf := global.App.Config
	cache := global.App.Cache
	database := global.App.Database
	logRepository := repositoryLog.NewRepository(database)
	clusterRepository := repositoryCluster.NewRepository(database)
	nodeRepository := repositoryNode.NewRepository(database)
	configRepository := repositoryConfig.NewRepository(database)

	Setting = serviceSetting.NewService(conf)
	Auth = serviceAuth.NewService(Setting, cache)
	Config = serviceConfig.NewService(configRepository, cache)
	Node = serviceNode.NewService(nodeRepository, cache)
	Cluster = serviceCluster.NewService(clusterRepository, cache, Setting, Node, Config)
	Task = serviceTask.NewService(Cluster, Node)
	Log = serviceLog.NewService(logRepository)
}

// Boot 启动服务运行时，并返回统一的清理函数。
func Boot() func() {
	if Task != nil {
		Task.Start()
	}
	return Close
}

// Close 停止后台任务并等待操作日志写入完成。
func Close() {
	if Task != nil {
		Task.Close()
	}
	if Log != nil {
		Log.Close()
	}
}
