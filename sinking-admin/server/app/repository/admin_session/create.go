package admin_session

import "server/app/model"

// Create 创建会话
func (r *Repository) Create(data *model.UserSession) error {
	return r.Database.Db.Create((*model.AdminSession)(data)).Error
}
