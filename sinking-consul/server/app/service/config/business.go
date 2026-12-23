package config

import (
	"errors"
	"fmt"
	"time"

	"server/app/enum/config_status"
	"server/app/enum/config_type"
	"server/app/model"
	"server/app/util/str"
)

// initialize 一次加载配置和删除记录
func (s *service) initialize() error {
	list, err := s.repository.SelectAll()
	if err != nil {
		return fmt.Errorf("加载服务配置失败: %w", err)
	}
	for _, item := range list {
		item.Version = s.version(item)
	}
	s.store(list)
	return nil
}

// version 兼容旧数据，新建后尚未编辑的配置使用创建时间。
func (s *service) version(item *model.Config) int64 {
	if item.Version > 0 {
		return item.Version
	}
	return max(time.Time(item.UpdateTime).UnixMicro(), time.Time(item.CreateTime).UnixMicro())
}

// newer 同一版本优先保留删除记录，其余按状态、类型和哈希确定顺序。
func (s *service) newer(item, local *model.Config) bool {
	if local == nil {
		return true
	}
	if v := s.version(item); v != local.Version {
		return v > local.Version
	}
	if item.Status != local.Status {
		return item.Status > local.Status
	}
	if item.Type != local.Type {
		return item.Type > local.Type
	}
	return item.Hash > local.Hash
}

// ChangedKeys 只拉取对端更新过的配置内容
func (s *service) ChangedKeys(list []*model.Config) []*model.Config {
	s.configLock.RLock()
	defer s.configLock.RUnlock()
	var keys []*model.Config
	for _, item := range list {
		if item != nil && s.newer(item, s.configPool[item.Group][item.Name]) {
			keys = append(keys, &model.Config{Group: item.Group, Name: item.Name})
		}
	}
	return keys
}

// Sets 合并集群变更，拉取期间本地可能已有更新。
func (s *service) Sets(list []*model.Config) error {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	changes := make([]*model.Config, 0, len(list))
	seen := make(map[[2]string]bool, len(list))
	for _, item := range list {
		if item == nil || item.Group == "" || item.Name == "" {
			return errors.New("配置分组和名称不能为空")
		}
		key := [2]string{item.Group, item.Name}
		if seen[key] {
			return errors.New("配置分组和名称重复")
		}
		seen[key] = true
		if !s.newer(item, s.configPool[item.Group][item.Name]) {
			continue
		}
		data := *item
		data.Version = s.version(item)
		data.UpdateTime = str.DateTime(time.UnixMicro(data.Version))
		if data.Status == config_status.Deleted {
			data.Content, data.Hash = "", ""
		} else {
			if _, ok := config_status.Map()[data.Status]; !ok {
				return errors.New("配置状态不合法")
			}
			if _, ok := config_type.Map()[data.Type]; !ok {
				return errors.New("配置类型不合法")
			}
		}
		changes = append(changes, &data)
	}
	return s.save(changes)
}

// GetOperateTime 获取上次操作时间
func (s *service) GetOperateTime(group string) int64 {
	s.configLock.RLock()
	defer s.configLock.RUnlock()
	return s.configLastOperateTime[group]
}

// GetAllConfigs 按组获取配置，不向客户端返回删除记录。
func (s *service) GetAllConfigs(group string, showContent bool, filterStatus bool) []*model.Config {
	s.configLock.RLock()
	defer s.configLock.RUnlock()
	list := make([]*model.Config, 0, len(s.configPool[group]))
	appendGroup := func(items map[string]*model.Config) {
		for _, item := range items {
			if item.Status == config_status.Deleted || filterStatus && item.Status != config_status.Normal {
				continue
			}
			data := *item
			if !showContent {
				data.Content = ""
			}
			data.Version = 0
			list = append(list, &data)
		}
	}
	if group != "" && group != "*" {
		appendGroup(s.configPool[group])
	} else {
		for _, items := range s.configPool {
			appendGroup(items)
		}
	}
	return list
}

// SyncConfigs 仅集群增量同步包含删除记录和版本信息。
func (s *service) SyncConfigs(keys []*model.Config, showContent bool) []*model.Config {
	s.configLock.RLock()
	defer s.configLock.RUnlock()
	list := make([]*model.Config, 0, len(keys))
	appendConfig := func(item *model.Config) {
		data := *item
		if !showContent {
			data.Content = ""
		}
		list = append(list, &data)
	}
	if keys == nil {
		for _, items := range s.configPool {
			for _, item := range items {
				appendConfig(item)
			}
		}
	} else {
		for _, key := range keys {
			if key != nil {
				if item := s.configPool[key.Group][key.Name]; item != nil {
					appendConfig(item)
				}
			}
		}
	}
	return list
}
