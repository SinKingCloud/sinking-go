package cluster

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"server/app/constant"
	"server/app/enum/cluster_status"
	"server/app/model"
	"server/app/util/ip"
)

// Each 遍历集群信息
func (s *service) Each(fun func(key string, value *model.Cluster) bool) {
	s.clusterPool.Range(func(key, value any) bool {
		data := *value.(*model.Cluster)
		return fun(key.(string), &data)
	})
}

// Register 注册集群信息，已发布的节点只读。
func (s *service) Register(address string) {
	s.clusterPool.Store(address, &model.Cluster{
		Address:   address,
		Status:    cluster_status.Online,
		LastHeart: time.Now().Unix(),
	})
}

// MarkOfflineBefore 标记心跳超时的节点，跳过已重新注册的节点。
func (s *service) MarkOfflineBefore(cutoff int64) {
	s.clusterPool.Range(func(key, value any) bool {
		data := *value.(*model.Cluster)
		if data.Status == cluster_status.Online && data.LastHeart < cutoff {
			data.Status = cluster_status.Offline
			s.clusterPool.CompareAndSwap(key, value, &data)
		}
		return true
	})
}

// initialize 初始化服务
func (s *service) initialize() error {
	if s.setting == nil || s.repository == nil {
		return nil
	}
	list := s.setting.GetStringSlice(constant.ClusterNodes)
	if str := s.setting.GetString(constant.ClusterNodes); str != "" {
		list = strings.Split(str, ",")
	}
	for _, address := range list {
		address = strings.TrimSpace(address)
		if address == "" {
			continue
		}
		if address == s.GetLocalAddr() {
			s.Register(address)
			continue
		}
		s.clusterPool.Store(address, &model.Cluster{Address: address, Status: cluster_status.Offline})
	}
	// 移除配置中不再使用的旧地址，保留其余成员的创建时间。
	all, err := s.repository.SelectAll()
	if err != nil {
		return fmt.Errorf("读取集群信息失败: %w", err)
	}
	for _, data := range all {
		if _, ok := s.clusterPool.Load(data.Address); !ok {
			if err := s.repository.DeleteByAddress(data.Address); err != nil {
				return fmt.Errorf("清理失效集群地址失败: %w", err)
			}
		}
	}
	if err := s.Save(); err != nil {
		return fmt.Errorf("初始化集群失败: %w", err)
	}
	return nil
}

// GetLocalAddr 获取本机地址
func (s *service) GetLocalAddr() string {
	resolve := func() interface{} {
		local := ""
		if s.setting != nil {
			local = s.setting.GetString(constant.ClusterLocal)
		}
		if local == "" {
			_, port := s.serverAddr()
			local = ip.GetLocalIP() + ":" + strconv.Itoa(port)
		}
		return local
	}
	if s.cache == nil {
		return resolve().(string)
	}
	return s.cache.Remember(constant.CacheNameWithLocalIp, resolve, constant.CacheTimeWithLocalIp).(string)
}

func (s *service) serverAddr() (host string, port int) {
	if s.setting != nil {
		host = s.setting.GetString(constant.ServerHost)
		port = s.setting.GetInt(constant.ServerPort)
	}
	if host == "" {
		host = "0.0.0.0"
	}
	if port <= 0 {
		port = 5678
	}
	return host, port
}

// Save 仅写入发生变化的集群节点，成功后更新快照。
func (s *service) Save() error {
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	var changes []*model.Cluster
	s.clusterPool.Range(func(key, value any) bool {
		item := value.(*model.Cluster)
		if s.saved[item.Address] != item {
			data := *item
			changes = append(changes, &data)
		}
		return true
	})
	if len(changes) == 0 {
		return nil
	}
	if err := s.repository.Save(changes); err != nil {
		return err
	}
	for _, item := range changes {
		if current, ok := s.clusterPool.Load(item.Address); ok {
			data := current.(*model.Cluster)
			if data.LastHeart == item.LastHeart && data.Status == item.Status {
				s.saved[item.Address] = data
			}
		}
	}
	return nil
}
