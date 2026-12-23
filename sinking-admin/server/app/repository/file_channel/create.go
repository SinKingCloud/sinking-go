package file_channel

import "server/app/model"

// Create 创建数据
func (r *Repository) Create(data *model.FileChannel) error {
	if data == nil {
		return nil
	}
	return r.Database.Db.Create(data).Error
}
