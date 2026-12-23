package user_config

import "server/app/model"

// FindByUserIdAndKey 根据userId和key查询
func (r *Repository) FindByUserIdAndKey(userId int64, key string) ([]*model.UserConfig, error) {
	var configs []*model.UserConfig
	query := r.Database.Db.Model(&model.UserConfig{}).Where("user_id = ?", userId)
	if key != "" && key != "*" {
		query = query.Where("`key` = ? OR (`key` >= ? AND `key` < ?)", key, key+".", key+"/")
	}
	err := query.Find(&configs).Error
	return configs, err
}
