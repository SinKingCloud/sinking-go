package user_config

import (
	"server/app/model"

	"gorm.io/gorm/clause"
)

// FindByUserIdAndKey 根据userId和key查询
func (r *Repository) FindByUserIdAndKey(userId int64, key string) ([]*model.UserConfig, error) {
	var configs []*model.UserConfig
	query := r.Database.Db.Model(&model.UserConfig{}).Where("user_id = ?", userId)
	if key != "" && key != "*" {
		column := clause.Column{Name: "key"}
		query = query.Where("? = ? OR (? >= ? AND ? < ?)", column, key, column, key+".", column, key+"/")
	}
	err := query.Find(&configs).Error
	return configs, err
}
