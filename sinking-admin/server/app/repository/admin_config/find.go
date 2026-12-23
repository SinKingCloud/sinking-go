package admin_config

import "server/app/model"

// FindByAdminIdAndKey 根据adminId和key查询
func (r *Repository) FindByAdminIdAndKey(adminId int64, key string) ([]*model.AdminConfig, error) {
	var configs []*model.AdminConfig
	query := r.Database.Db.Model(&model.AdminConfig{}).Where("admin_id = ?", adminId)
	if key != "" && key != "*" {
		query = query.Where("`key` = ? OR (`key` >= ? AND `key` < ?)", key, key+".", key+"/")
	}
	err := query.Find(&configs).Error
	return configs, err
}
