package config

import (
	"errors"

	"server/app/constant"
	"server/app/enum/config_status"
	"server/app/enum/config_type"
	"server/app/model"
	"server/app/util/str"
)

// Create 插入数据
func (s *service) Create(data *model.Config) (err error) {
	if data == nil {
		return errors.New("创建数据不能为空")
	}
	if _, ok := config_type.Map()[data.Type]; !ok {
		return errors.New("配置类型不合法")
	}
	if _, ok := config_status.Map()[data.Status]; !ok {
		return errors.New("配置状态不合法")
	}
	if data.Group == "" || data.Name == "" {
		return errors.New("配置分组和名称不能为空")
	}
	key := constant.LockConfigCreate + data.Group + "\x00" + data.Name
	if !s.cache.Lock(key, constant.LockTimeConfigCreate) {
		return errors.New("系统繁忙,请稍后重试")
	}
	defer s.cache.UnLock(key)
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	previous := s.configPool[data.Group][data.Name]
	if previous != nil && previous.Status != config_status.Deleted {
		return errors.New("配置已存在")
	}
	item := *data
	item.Hash = str.NewStringTool().Md5(item.Content)
	s.stamp(&item, previous)
	item.CreateTime = item.UpdateTime
	if err := s.save([]*model.Config{&item}); err != nil {
		return err
	}
	*data = item
	return nil
}
