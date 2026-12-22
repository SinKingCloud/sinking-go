package cluster

import (
	"errors"
	"strconv"

	"server/app/model"
	"server/app/repository/config"
	"server/app/repository/node"
)

// CreateConfig 创建配置并同步
func (s *service) CreateConfig(data *model.Config) error {
	if data == nil || s.configService == nil {
		return errors.New("配置服务或数据为空")
	}
	return s.withLock(func() error {
		return s.configService.Create(data)
	}, "create", func() interface{} {
		return map[string]interface{}{"config": data}
	})
}

// UpdateConfig 编辑配置并同步
func (s *service) UpdateConfig(data *ConfigUpdateValidate) error {
	if data == nil || s.configService == nil {
		return errors.New("配置服务或数据为空")
	}
	updates, err := data.Updates()
	if err != nil {
		return err
	}
	return s.withLock(func() error {
		return s.configService.UpdateByGroupAndName(data.Keys, updates)
	}, "update", func() interface{} {
		return map[string]interface{}{"configs": data, "changes": s.configService.SyncConfigs(data.Keys, true)}
	})
}

// DeleteConfig 同步配置删除版本
func (s *service) DeleteConfig(keys []*model.Config) error {
	if s.configService == nil {
		return errors.New("配置服务未初始化")
	}
	return s.withLock(func() error {
		return s.configService.DeleteByGroupAndName(keys)
	}, "delete", func() interface{} {
		return map[string]interface{}{"configs": s.configService.SyncConfigs(keys, true)}
	})
}

// UpdateNode 编辑节点状态并同步
func (s *service) UpdateNode(data *NodeUpdateValidate) error {
	if data == nil || s.nodeService == nil {
		return errors.New("节点服务或数据为空")
	}
	updates, err := data.Updates()
	if err != nil {
		return err
	}
	return s.withLock(func() error {
		version := s.nodeService.NextVersion(data.Addresses)
		updates.Version = &version
		return s.nodeService.UpdateByAddresses(data.Addresses, updates)
	}, "update", func() interface{} {
		return map[string]interface{}{"nodes": data, "node_version": updates.Version}
	})
}

// DeleteNode 按地址删除节点并同步
func (s *service) DeleteNode(addresses []string) error {
	if s.nodeService == nil {
		return errors.New("节点服务未初始化")
	}
	var version int64
	return s.withLock(func() error {
		version = s.nodeService.NextVersion(addresses)
		return s.nodeService.DeleteByAddress(addresses, version)
	}, "delete", func() interface{} {
		list := make([]*model.Node, 0, len(addresses))
		for _, address := range addresses {
			list = append(list, &model.Node{Address: address})
		}
		return map[string]interface{}{"nodes": list, "node_version": version}
	})
}

// Updates 转换配置更新参数
func (data *ConfigUpdateValidate) Updates() (*config.UpdateConfig, error) {
	updates := &config.UpdateConfig{Content: data.Content}
	if data.Type != "" {
		updates.Type = &data.Type
	}
	if data.Status != "" {
		status, err := strconv.Atoi(data.Status)
		if err != nil {
			return nil, errors.New("配置状态参数错误")
		}
		updates.Status = &status
	}
	return updates, nil
}

// Updates 转换节点更新参数
func (data *NodeUpdateValidate) Updates() (*node.UpdateNode, error) {
	status, err := strconv.Atoi(data.Status)
	if err != nil {
		return nil, errors.New("节点状态参数错误")
	}
	return &node.UpdateNode{Status: &status}, nil
}
