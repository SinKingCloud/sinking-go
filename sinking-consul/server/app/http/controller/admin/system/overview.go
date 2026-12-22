package system

import (
	"server/app/constant"
	"server/app/enum/cluster_status"
	"server/app/enum/config_status"
	"server/app/enum/node_online_status"
	"server/app/service"
	"server/app/util/context"

	"github.com/SinKingCloud/sinking-go/sinking-web"
)

// Overview 统计数据
func Overview(c *context.Context) {
	conf := service.Setting
	clusterNum, _ := service.Cluster.CountAll()
	clusterOnlineNum, _ := service.Cluster.CountByStatus(cluster_status.Online)
	nodeNum, _ := service.Node.CountAll()
	nodeOnlineNum, _ := service.Node.CountByOnlineStatus(node_online_status.Online)
	configNum, _ := service.Config.CountAll()
	configNormalNum, _ := service.Config.CountByStatus(config_status.Normal)
	c.SuccessWithData("获取成功", sinking_web.H{
		"application": sinking_web.H{
			"mode":    c.GetStringWithDefault(conf.GetString(constant.ServerMode), "release"),
			"listen":  conf.GetString(constant.ServerHost) + ":" + c.GetStringWithDefault(conf.GetString(constant.ServerPort), "5678"),
			"address": service.Cluster.GetLocalAddr(),
		},
		"cluster": sinking_web.H{
			"total":   clusterNum,
			"online":  clusterOnlineNum,
			"offline": clusterNum - clusterOnlineNum,
		},
		"node": sinking_web.H{
			"total":   nodeNum,
			"online":  nodeOnlineNum,
			"offline": nodeNum - nodeOnlineNum,
		},
		"config": sinking_web.H{
			"total":    configNum,
			"normal":   configNormalNum,
			"abnormal": configNum - configNormalNum,
		},
	})
}
