package admin

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/model"
	"strconv"
)

// GetInfo 获取用户信息
func (s *service) GetInfo(userId int64, refresh bool) (user *model.Admin, err error) {
	cacheKey := constant.CacheNameWithAdminUserInfo + strconv.FormatInt(userId, 10)
	if !refresh {
		if data, exists := s.cache.Get(cacheKey); exists && data != "" {
			if err = json.Unmarshal([]byte(data), &user); err == nil {
				return user, nil
			}
		}
	}
	user, err = s.repositoryAdmin.FindById(userId)
	if err != nil {
		return nil, err
	}
	if user == nil || user.Id <= 0 {
		return nil, errors.New("未查询到用户信息")
	}
	if data, err2 := json.Marshal(user); err2 == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithAdminUserInfo)
	}
	return user, nil
}
