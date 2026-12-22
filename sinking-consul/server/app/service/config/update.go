package config

import (
	"errors"

	"server/app/enum/config_status"
	"server/app/enum/config_type"
	"server/app/model"
	repositoryConfig "server/app/repository/config"
	"server/app/util/str"
)

// UpdateByGroupAndName 通过group name更新
func (s *service) UpdateByGroupAndName(keys []*model.Config, data *repositoryConfig.UpdateConfig) (err error) {
	if data == nil {
		return errors.New("更新数据不能为空")
	}
	if data.Type != nil {
		if _, ok := config_type.Map()[*data.Type]; !ok {
			return errors.New("配置类型不合法")
		}
	}
	if data.Status != nil {
		if _, ok := config_status.Map()[*data.Status]; !ok {
			return errors.New("配置状态不合法")
		}
	}
	if data.Type == nil && data.Status == nil && data.Content == nil {
		return errors.New("更新数据不能为空")
	}
	return s.change(keys, func(item *model.Config) {
		if data.Type != nil {
			item.Type = *data.Type
		}
		if data.Status != nil {
			item.Status = *data.Status
		}
		if data.Content != nil {
			item.Content = *data.Content
			item.Hash = str.NewStringTool().Md5(item.Content)
		}
	})
}

func (s *service) change(keys []*model.Config, update func(*model.Config)) error {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	if len(keys) == 0 {
		return errors.New("配置列表不能为空")
	}
	seen := make(map[[2]string]bool, len(keys))
	changes := make([]*model.Config, 0, len(keys))
	for _, key := range keys {
		if key == nil || key.Group == "" || key.Name == "" {
			return errors.New("配置分组和名称不能为空")
		}
		id := [2]string{key.Group, key.Name}
		if seen[id] {
			return errors.New("配置分组和名称重复")
		}
		seen[id] = true
		previous := s.configPool[key.Group][key.Name]
		if previous == nil || previous.Status == config_status.Deleted {
			return errors.New("配置不存在")
		}
		item := *previous
		update(&item)
		if item != *previous {
			s.stamp(&item, previous)
			changes = append(changes, &item)
		}
	}
	return s.save(changes)
}
