package admin_session

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindByToken 根据token查询记录
func (r *Repository) FindByToken(token string) (*model.UserSession, error) {
	var data *model.AdminSession
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.AdminSession{}).
		Where("token = ?", token).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Token == "" {
		return nil, nil
	}
	return (*model.UserSession)(data), nil
}
