package config

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// FindByGroup 按分组读取系统配置
func (r *Repository) FindByGroup(group string) ([]*model.Config, error) {
	var configs []*model.Config
	query := r.Database.Db.Model(&model.Config{})
	if group != "" && group != "*" {
		column := clause.Column{Name: "key"}
		query = query.Where("? = ? OR (? >= ? AND ? < ?)", column, group, column, group+".", column, group+"/")
	}
	err := query.Find(&configs).Error
	return configs, err
}
