package user

import (
	"errors"
	"server/app/constant"
	"server/app/enum/real_auth_status"
	"server/app/enum/real_auth_type"
	repositoryUser "server/app/repository/user"
	"strconv"
)

// UpdateUser 更新用户信息
func (s *service) UpdateUser(id int64, data *repositoryUser.UpdateUser) error {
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
	if data.RealAuthType != nil && *data.RealAuthType == info.RealAuthType {
		data.RealAuthType = nil
	}
	if data.RealAuthStatus != nil && *data.RealAuthStatus == info.RealAuthStatus {
		data.RealAuthStatus = nil
	}
	if data.Password != nil && *data.Password == "" {
		return errors.New("密码不能为空")
	}
	if err = s.verifyService.CheckAccount(false, data.Account, data.Phone, data.Email, data.Status); err != nil {
		return err
	}
	if data.RealAuthType != nil {
		if _, ok := real_auth_type.Map()[*data.RealAuthType]; !ok {
			return errors.New("实名类型数据不合法")
		}
	}
	if data.RealAuthStatus != nil {
		if _, ok := real_auth_status.Map()[*data.RealAuthStatus]; !ok {
			return errors.New("实名状态数据不合法")
		}
	}
	realAuthUpdated := data.RealAuthType != nil || data.RealAuthStatus != nil
	if changes == (repositoryUser.UpdateUser{}) {
		return nil
	}
	err = s.repositoryUser.UpdateById(id, data)
	if err == nil {
		_, _ = s.GetInfo(id, true)
		if realAuthUpdated {
			s.cache.Delete(constant.CacheNameWithRealAuthInfo + strconv.FormatInt(id, 10))
		}
	}
	return err
}

// UpdateUsers 批量更新用户信息
func (s *service) UpdateUsers(ids []int64, data *repositoryUser.UpdateUser) error {
	if len(ids) == 0 || data == nil {
		return errors.New("参数错误")
	}
	if len(ids) == 1 {
		return s.UpdateUser(ids[0], data)
	}
	err := s.repositoryUser.UpdateByIds(ids, data)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(ids))
	userMap := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := userMap[id]; ok {
			continue
		}
		userMap[id] = struct{}{}
		keyId := strconv.FormatInt(id, 10)
		keys = append(keys, constant.CacheNameWithUserInfo+keyId)
		if data.RealAuthType != nil || data.RealAuthStatus != nil {
			keys = append(keys, constant.CacheNameWithRealAuthInfo+keyId)
		}
	}
	if len(keys) > 0 {
		s.cache.Delete(keys...)
	}
	return nil
}
