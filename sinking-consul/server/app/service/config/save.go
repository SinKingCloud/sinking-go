package config

import (
	"time"

	"server/app/model"
	"server/app/util/str"
)

// stamp 同一配置的版本严格递增，避免同一秒内的多次修改相互覆盖。
func (s *service) stamp(data, previous *model.Config) {
	data.Version = time.Now().UnixMicro()
	if previous != nil {
		data.Version = max(data.Version, previous.Version+1)
	}
	data.UpdateTime = str.DateTime(time.UnixMicro(data.Version))
}

// save 写操作由 operationMu 串行控制，事务成功后再发布到缓存。
func (s *service) save(list []*model.Config) error {
	if len(list) == 0 {
		return nil
	}
	if err := s.repository.Save(list); err != nil {
		return err
	}
	s.store(list)
	return nil
}

func (s *service) store(list []*model.Config) {
	s.configLock.Lock()
	defer s.configLock.Unlock()
	now := time.Now().UnixMicro()
	for _, data := range list {
		if s.configPool[data.Group] == nil {
			s.configPool[data.Group] = make(map[string]*model.Config)
		}
		s.configPool[data.Group][data.Name] = data
		s.configLastOperateTime[data.Group] = max(now, s.configLastOperateTime[data.Group]+1)
	}
}
