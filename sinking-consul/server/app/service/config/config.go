package config

import (
	"sync"

	"server/app/model"
	"server/app/repository/config"
	"server/app/util/cache"
	"server/app/util/page"
)

// Service 配置服务接口
type Service interface {
	Select(where *config.SelectConfig, queryPage *page.Query) (*page.Result[*config.Config], error)
	CountByStatus(status int) (int64, error)
	CountAll() (int64, error)
	Sets(list []*model.Config) error
	GetOperateTime(group string) int64
	ChangedKeys(list []*model.Config) []*model.Config
	SyncConfigs(keys []*model.Config, showContent bool) []*model.Config
	GetAllConfigs(group string, showContent bool, filterStatus bool) []*model.Config
	FindByGroupAndName(group string, name string) (*model.Config, error)
	DeleteByGroupAndName(keys []*model.Config) error
	UpdateByGroupAndName(keys []*model.Config, data *config.UpdateConfig) error
	Create(data *model.Config) error
}

// service 配置服务
type service struct {
	repository config.Interface
	cache      cache.Interface

	operationMu           sync.Mutex
	configPool            map[string]map[string]*model.Config
	configLock            sync.RWMutex
	configLastOperateTime map[string]int64
}

// NewService 创建配置服务
func NewService(repository config.Interface, cache cache.Interface) (Service, error) {
	s := &service{
		repository:            repository,
		cache:                 cache,
		configPool:            make(map[string]map[string]*model.Config),
		configLastOperateTime: make(map[string]int64),
	}
	if err := s.initialize(); err != nil {
		return nil, err
	}
	return s, nil
}
