package rbac_role

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindById 根据ID查询记录
func (r *Repository) FindById(id int64) (*model.RbacRole, error) {
	var data *model.RbacRole
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacRole{}).
		Where("id = ?", id).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}
