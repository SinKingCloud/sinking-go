package config

import (
	"encoding/json"
	"server/app/constant"
	"server/app/model"
	"strconv"
	"strings"
)

// owner 各类配置的归属、缓存和写入锁。
type owner struct {
	adminId   int64
	userId    int64
	lockKey   string
	lockTime  int64
	cacheKey  string
	cacheTime int64
}

// systemOwner 系统配置使用全局锁和缓存。
func (s *service) systemOwner() owner {
	return owner{
		lockKey:   constant.LockConfigSet,
		lockTime:  constant.LockTimeConfigSet,
		cacheKey:  constant.CacheNameWithSysConfig,
		cacheTime: constant.CacheTimeWithSysConfig,
	}
}

// adminOwner 管理员配置按管理员编号隔离。
func (s *service) adminOwner(adminId int64) owner {
	if adminId <= 0 {
		return owner{}
	}
	id := strconv.FormatInt(adminId, 10)
	return owner{
		adminId:   adminId,
		lockKey:   constant.LockAdminConfigSet + id,
		lockTime:  constant.LockTimeConfigSet,
		cacheKey:  constant.CacheNameWithAdminUserConfig + id + "_",
		cacheTime: constant.CacheTimeWithAdminUserConfig,
	}
}

// userOwner 前台用户配置按用户编号隔离。
func (s *service) userOwner(userId int64) owner {
	if userId <= 0 {
		return owner{}
	}
	id := strconv.FormatInt(userId, 10)
	return owner{
		userId:    userId,
		lockKey:   constant.LockUserConfigSet + id,
		lockTime:  constant.LockTimeUserConfigSet,
		cacheKey:  constant.CacheNameWithUserConfig + id + "_",
		cacheTime: constant.CacheTimeWithUserConfig,
	}
}

// GetSysConfigs 获取系统配置
func (s *service) GetSysConfigs(group string, refresh bool) map[string]string {
	return s.getConfigs(s.systemOwner(), group, refresh)
}

// GetSystemConfigs 批量获取系统配置
func (s *service) GetSystemConfigs(groups []string, refresh bool) map[string]map[string]string {
	data := make(map[string]map[string]string, len(groups))
	for _, group := range groups {
		data[group] = s.GetSysConfigs(group, refresh)
	}
	return data
}

// SetSysConfig 修改系统配置
func (s *service) SetSysConfig(key string, value string) bool {
	return s.SetSysConfigs(map[string]string{key: value})
}

// SetSysConfigs 批量修改系统配置
func (s *service) SetSysConfigs(data map[string]string) bool {
	return s.setConfigs(s.systemOwner(), data)
}

// GetAdminConfigs 获取管理员配置
func (s *service) GetAdminConfigs(adminId int64, group string, refresh bool) map[string]string {
	return s.getConfigs(s.adminOwner(adminId), group, refresh)
}

// SetAdminConfig 修改管理员配置
func (s *service) SetAdminConfig(adminId int64, key string, value string) bool {
	return s.SetAdminConfigs(adminId, map[string]string{key: value})
}

// SetAdminConfigs 批量修改管理员配置
func (s *service) SetAdminConfigs(adminId int64, data map[string]string) bool {
	return s.setConfigs(s.adminOwner(adminId), data)
}

// GetUserConfigs 获取前台用户配置
func (s *service) GetUserConfigs(userId int64, group string, refresh bool) map[string]string {
	return s.getConfigs(s.userOwner(userId), group, refresh)
}

// SetUserConfig 修改前台用户配置
func (s *service) SetUserConfig(userId int64, key string, value string) bool {
	return s.SetUserConfigs(userId, map[string]string{key: value})
}

// SetUserConfigs 批量修改前台用户配置
func (s *service) SetUserConfigs(userId int64, data map[string]string) bool {
	return s.setConfigs(s.userOwner(userId), data)
}

// getConfigs 按分组读取配置，查询失败时返回空映射，不缓存错误结果。
func (s *service) getConfigs(target owner, group string, refresh bool) map[string]string {
	result := make(map[string]string)
	if target.cacheKey == "" {
		return result
	}
	if group == "*" {
		group = ""
	}
	key := target.cacheKey + group
	if !refresh {
		if value, ok := s.cache.Get(key); ok {
			var configs map[string]string
			if json.Unmarshal([]byte(value), &configs) == nil && configs != nil {
				return configs
			}
		}
	}
	switch {
	case target.adminId > 0:
		configs, err := s.repositoryAdminConfig.FindByAdminIdAndKey(target.adminId, group)
		if err != nil {
			return result
		}
		for _, item := range configs {
			result[item.Key] = item.Value
		}
	case target.userId > 0:
		configs, err := s.repositoryUserConfig.FindByUserIdAndKey(target.userId, group)
		if err != nil {
			return result
		}
		for _, item := range configs {
			result[item.Key] = item.Value
		}
	default:
		configs, err := s.repositoryConfig.FindByGroup(group)
		if err != nil {
			return result
		}
		for _, item := range configs {
			result[item.Key] = item.Value
		}
	}
	if data, err := json.Marshal(result); err == nil {
		s.cache.SetWithExpire(key, string(data), target.cacheTime)
	}
	return result
}

// setConfigs 同一用户的配置整批保存，成功后清理全量缓存和涉及的各级分组。
func (s *service) setConfigs(target owner, data map[string]string) bool {
	if target.cacheKey == "" || len(data) == 0 {
		return false
	}
	if !s.cache.Lock(target.lockKey, target.lockTime) {
		return false
	}
	defer s.cache.UnLock(target.lockKey)
	switch {
	case target.adminId > 0:
		list := make([]*model.AdminConfig, 0, len(data))
		for key, value := range data {
			list = append(list, &model.AdminConfig{AdminId: target.adminId, Key: key, Value: value})
		}
		if err := s.repositoryAdminConfig.Save(list); err != nil {
			return false
		}
	case target.userId > 0:
		list := make([]*model.UserConfig, 0, len(data))
		for key, value := range data {
			list = append(list, &model.UserConfig{UserId: target.userId, Key: key, Value: value})
		}
		if err := s.repositoryUserConfig.Save(list); err != nil {
			return false
		}
	default:
		list := make([]*model.Config, 0, len(data))
		for key, value := range data {
			list = append(list, &model.Config{Key: key, Value: value})
		}
		if err := s.repositoryConfig.Save(list); err != nil {
			return false
		}
	}
	groups := map[string]struct{}{"": {}}
	for key := range data {
		for {
			groups[key] = struct{}{}
			index := strings.LastIndexByte(key, '.')
			if index <= 0 {
				break
			}
			key = key[:index]
		}
	}
	keys := make([]string, 0, len(groups))
	for group := range groups {
		keys = append(keys, target.cacheKey+group)
	}
	return s.cache.Delete(keys...)
}
