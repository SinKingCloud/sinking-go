package admin

import (
	"errors"
	repositoryAdmin "server/app/repository/admin"
)

// UpdateUser 更新用户信息
func (s *service) UpdateUser(id int64, data *repositoryAdmin.UpdateAdmin) error {
	if id <= 0 || data == nil {
		return errors.New("参数错误")
	}
	info, err := s.GetInfo(id, false)
	if err != nil {
		return errors.Join(errors.New("查询用户失败"), err)
	}
	if info == nil || info.Id <= 0 {
		return errors.New("该用户不存在")
	}
	// 相同值不重复检查唯一性，也不修改更新时间。
	changes := *data
	data = &changes
	if data.Account != nil && *data.Account == info.Account {
		data.Account = nil
	}
	if data.Phone != nil && *data.Phone == info.Phone {
		data.Phone = nil
	}
	if data.Email != nil && *data.Email == info.Email {
		data.Email = nil
	}
	if data.Avatar != nil && *data.Avatar == info.Avatar {
		data.Avatar = nil
	}
	if data.NickName != nil && *data.NickName == info.NickName {
		data.NickName = nil
	}
	if data.Status != nil && *data.Status == info.Status {
		data.Status = nil
	}
	if data.Password != nil && *data.Password == "" {
		return errors.New("密码不能为空")
	}
	if err = s.verifyService.CheckAccount(true, data.Account, data.Phone, data.Email, data.Status); err != nil {
		return err
	}
	if changes == (repositoryAdmin.UpdateAdmin{}) {
		return nil
	}
	err = s.repositoryAdmin.UpdateById(id, data)
	if err == nil {
		_, _ = s.GetInfo(id, true)
	}
	return err
}
