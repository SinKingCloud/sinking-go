package config

import "server/app/model"

// FindByGroup 按分组读取系统配置
func (r *Repository) FindByGroup(group string) ([]*model.Config, error) {
	var configs []*model.Config
	query := r.Database.Db.Model(&model.Config{})
	if group != "" && group != "*" {
		query = query.Where("`key` = ? OR (`key` >= ? AND `key` < ?)", group, group+".", group+"/")
	}
	err := query.Find(&configs).Error
	return configs, err
}
