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
func Init(stop <-chan struct{}) error {
	conf := global.App.Config
	cache := global.App.Cache
	database := global.App.Database
	logRepository := repositoryLog.NewRepository(database)
	clusterRepository := repositoryCluster.NewRepository(database)
	nodeRepository := repositoryNode.NewRepository(database)
	configRepository := repositoryConfig.NewRepository(database)

	var err error
	Setting = serviceSetting.NewService(conf)
	Auth = serviceAuth.NewService(Setting, cache)
	Config, err = serviceConfig.NewService(configRepository, cache)
	if err != nil {
		return err
	}
	Node, err = serviceNode.NewService(nodeRepository, cache)
	if err != nil {
		return err
	}
	Cluster, err = serviceCluster.NewService(clusterRepository, cache, Setting, Node, Config)
	if err != nil {
		return err
	}
	Task = serviceTask.NewService(Cluster, Node)
	Log = serviceLog.NewService(logRepository)
	select {
	case <-stop:
		return nil
	default:
		return Task.Start()
	}
}

// Close 等待最后一批节点和集群状态保存完成，再关闭集群连接和日志队列。
func Close() {
	if Task != nil {
		Task.Close()
	}
	if Cluster != nil {
		Cluster.Close()
	}
	if Log != nil {
		Log.Close()
	}
}
