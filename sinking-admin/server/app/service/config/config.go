package config

import (
	repositoryAdminConfig "server/app/repository/admin_config"
	repositoryConfig "server/app/repository/config"
	repositoryUserConfig "server/app/repository/user_config"
	"server/app/util/cache"
)

// Service service接口
type Service interface {
	GetSysConfigs(group string, refresh bool) map[string]string                  // 获取系统配置
	GetSystemConfigs(groups []string, refresh bool) map[string]map[string]string // 批量获取系统配置
	SetSysConfig(key string, value string) bool                                  // 设置系统配置
	SetSysConfigs(data map[string]string) bool                                   // 批量设置系统配置
	GetAdminConfigs(adminId int64, group string, refresh bool) map[string]string // 获取管理员配置
	SetAdminConfig(adminId int64, key string, value string) bool                 // 设置管理员配置
	SetAdminConfigs(adminId int64, data map[string]string) bool                  // 批量设置管理员配置
	GetUserConfigs(userId int64, group string, refresh bool) map[string]string   // 获取前台用户配置
	SetUserConfig(userId int64, key string, value string) bool                   // 设置前台用户配置
	SetUserConfigs(userId int64, data map[string]string) bool                    // 批量设置前台用户配置
}

// service 注入结构
type service struct {
	repositoryConfig      repositoryConfig.Interface
	repositoryAdminConfig repositoryAdminConfig.Interface
	repositoryUserConfig  repositoryUserConfig.Interface
	cache                 cache.Interface
}

// NewService 实例化service
func NewService(repositoryConfig repositoryConfig.Interface, repositoryAdminConfig repositoryAdminConfig.Interface, repositoryUserConfig repositoryUserConfig.Interface, cache cache.Interface) *service {
	return &service{
		repositoryConfig:      repositoryConfig,
		repositoryAdminConfig: repositoryAdminConfig,
		repositoryUserConfig:  repositoryUserConfig,
		cache:                 cache,
	}
}
