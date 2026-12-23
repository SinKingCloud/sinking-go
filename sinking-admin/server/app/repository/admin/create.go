package admin

import "server/app/model"

// Create 创建管理员
func (r *Repository) Create(data *model.Admin) error {
	return r.Database.Db.Create(data).Error
}
