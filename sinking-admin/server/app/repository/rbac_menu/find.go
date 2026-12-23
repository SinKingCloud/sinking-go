package rbac_menu

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindByCode 根据菜单code查询信息
func (r *Repository) FindByCode(code string) (*model.RbacMenu, error) {
	var data *model.RbacMenu
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacMenu{}).
		Where("code = ?", code).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}

// FindById 根据菜单id查询信息
func (r *Repository) FindById(id int64) (*model.RbacMenu, error) {
	var data *model.RbacMenu
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacMenu{}).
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
