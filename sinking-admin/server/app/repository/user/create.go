package user

import "server/app/model"

// Create 创建用户
func (r *Repository) Create(data *model.User) error {
	return r.Database.Db.Create(data).Error
}
