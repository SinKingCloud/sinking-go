package rbac_permission

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindByPath 根据路径查询权限
func (r *Repository) FindByPath(path string) (*model.RbacPermission, error) {
	var data *model.RbacPermission
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacPermission{}).
		Where("path = ?", path).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}

// FindByCode 根据 code 查询权限
func (r *Repository) FindByCode(code string) (*model.RbacPermission, error) {
	var data *model.RbacPermission
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.RbacPermission{}).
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
