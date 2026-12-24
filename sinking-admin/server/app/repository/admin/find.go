package admin

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindById 根据id查询管理员
func (r *Repository) FindById(id int64, tx ...*gorm.DB) (*model.Admin, error) {
	db := r.Database.Db
	if len(tx) > 0 && tx[0] != nil {
		db = tx[0]
	}
	var data *model.Admin
	err := db.Clauses(dbresolver.Write).
		Model(&model.Admin{}).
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

// FindByIdentifier 根据标识（手机号/邮箱/账户名）查询管理员
func (r *Repository) FindByIdentifier(identifier string) (*model.Admin, error) {
	var data *model.Admin
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.Admin{}).
		Where("phone = ? OR email = ? OR account = ?", identifier, identifier, identifier).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if data == nil || data.Id <= 0 {
		return nil, nil
	}
	return data, nil
}

// ExistsByPhone 判断手机号是否存在
func (r *Repository) ExistsByPhone(phone string) (bool, error) {
	return r.exists("phone = ?", phone)
}

// ExistsByEmail 判断邮箱是否存在
func (r *Repository) ExistsByEmail(email string) (bool, error) {
	return r.exists("email = ?", email)
}

// ExistsByAccount 判断账号是否存在
func (r *Repository) ExistsByAccount(account string) (bool, error) {
	return r.exists("account = ?", account)
}

// ExistsByAccountExceptId 判断账号是否已被其他管理员使用
func (r *Repository) ExistsByAccountExceptId(account string, id int64) (bool, error) {
	var count int64
	err := r.Database.Db.Clauses(dbresolver.Write).Model(&model.Admin{}).
		Where("account = ? AND id <> ?", account, id).
		Count(&count).Error
	return count > 0, err
}

// exists 判断账号标识是否已被使用
func (r *Repository) exists(condition string, value string) (bool, error) {
	var data *model.Admin
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.Admin{}).
		Select("id").
		Where(condition, value).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return data != nil && data.Id > 0, nil
}
