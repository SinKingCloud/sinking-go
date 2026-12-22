package config

import (
	"server/app/enum/config_status"
	"server/app/model"
)

// DeleteByGroupAndName 清空内容并保留删除版本，避免旧节点重新同步已删除的配置。
func (s *service) DeleteByGroupAndName(keys []*model.Config) error {
	return s.change(keys, func(item *model.Config) {
		item.Status = config_status.Deleted
		item.Content, item.Hash = "", ""
	})
}
