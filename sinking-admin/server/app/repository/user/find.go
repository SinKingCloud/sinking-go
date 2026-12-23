package user

import (
	"errors"
	"server/app/model"

	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// FindByIdentifier 根据标识（手机号/邮箱/账户名）查询用户
func (r *Repository) FindByIdentifier(identifier string) (*model.User, error) {
	var data *model.User
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.User{}).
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

// FindById 根据id查询用户
func (r *Repository) FindById(id int64) (*model.User, error) {
	var data *model.User
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.User{}).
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

// exists 判断账号标识是否已被使用
func (r *Repository) exists(condition string, value string) (bool, error) {
	var data *model.User
	err := r.Database.Db.Clauses(dbresolver.Write).
		Model(&model.User{}).
		Select("id").
		Where(condition, value).
		First(&data).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	return data != nil && data.Id > 0, nil
}
