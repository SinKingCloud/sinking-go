package config

import "server/app/model"

// FindByGroupAndName 通过分组和名称查询配置信息
func (s *service) FindByGroupAndName(group string, name string) (data *model.Config, err error) {
	return s.repository.FindByGroupAndName(group, name)
}
