package admin

import (
	"errors"
	"server/app/constant"
	"server/app/model"
	repositoryAdmin "server/app/repository/admin"
	"server/app/util/str"
	"strconv"

	"gorm.io/gorm"
)

// UpdateAccount 安装或重置超级管理员的登录信息，提交后清理原有会话。
func (s *service) UpdateAccount(account string, password string) error {
	id := constant.SuperAdminUserId
	unlock, ok := s.lockUser(id)
	if !ok {
		return errors.New("系统繁忙,请稍候重试")
	}
	defer unlock()

	admin, err := s.repositoryAdmin.FindById(id)
	if err != nil {
		return err
	}
	if admin == nil {
		if password == "" {
			return errors.New("超级管理员尚未创建，请先执行 server pwd 或 server install")
		}
		if account == "" {
			account = "admin"
		}
	}
	data := &repositoryAdmin.UpdateAdmin{}
	if account != "" {
		exists, err := s.repositoryAdmin.ExistsByAccountExceptId(account, id)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("登录账号已存在")
		}
		data.Account = &account
	}
	if password != "" {
		hash := str.NewStringTool(password).GetPassword()
		if hash == "" {
			return errors.New("生成密码失败")
		}
		if admin == nil {
			return s.repositoryAdmin.Create(&model.Admin{
				Id:       id,
				Account:  account,
				NickName: "超级管理员",
				Password: hash,
			})
		}
		data.Password = &hash
	}
	var tokens []string
	err = s.database.Transaction(func(tx *gorm.DB) error {
		if err := s.repositoryAdmin.UpdateById(id, data, tx); err != nil {
			return err
		}
		var err error
		tokens, err = s.deleteSessionsByUserId(id, tx)
		return err
	})
	if err != nil {
		return err
	}
	s.cache.Delete(constant.CacheNameWithAdminUserInfo + strconv.FormatInt(id, 10))
	s.clearSessionCache(tokens...)
	return nil
}
