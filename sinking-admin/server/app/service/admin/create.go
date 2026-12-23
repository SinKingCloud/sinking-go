package admin

import (
	"errors"
	"server/app/enum/user_status"
	"server/app/model"
)

// CreateUser 创建用户
func (s *service) CreateUser(data *model.Admin) error {
	if data == nil {
		return errors.New("参数错误")
	}
	if data.Account == "" {
		return errors.New("账号不能为空")
	}
	if data.Password == "" {
		return errors.New("密码不能为空")
	}
	if _, ok := user_status.Map()[data.Status]; !ok {
		return errors.New("状态数据不合法")
	}
	var phone, email *string
	if data.Phone != "" {
		phone = &data.Phone
	}
	if data.Email != "" {
		email = &data.Email
	}
	if err := s.verifyService.CheckAccount(true, &data.Account, phone, email, nil); err != nil {
		return err
	}
	return s.repositoryAdmin.Create(data)
}
