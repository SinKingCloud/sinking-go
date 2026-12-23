package file_scene

import "server/app/model"

// Create 创建数据
func (r *Repository) Create(data *model.FileScene) error {
	if data == nil {
		return nil
	}
	return r.Database.Db.Create(data).Error
}
