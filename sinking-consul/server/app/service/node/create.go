package node

import (
	"errors"
	"time"

	"server/app/constant"
	"server/app/enum/node_online_status"
	"server/app/enum/node_status"
	"server/app/model"
)

// Create 插入数据
func (s *service) Create(data *model.Node) (err error) {
	if data == nil || data.Group == "" || data.Name == "" || data.Address == "" {
		return errors.New("创建数据不能为空")
	}
	if _, ok := node_status.Map()[data.Status]; !ok {
		return errors.New("节点状态不合法")
	}
	if _, ok := node_online_status.Map()[data.OnlineStatus]; !ok {
		return errors.New("节点在线状态不合法")
	}
	key := constant.LockNodeCreate + data.Address
	if !s.cache.Lock(key, constant.LockTimeNodeCreate) {
		return errors.New("系统繁忙,请稍后重试")
	}
	defer s.cache.UnLock(key)
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	s.nodeLock.RLock()
	current := s.byAddress[data.Address]
	removed, deleted := s.deleted[data.Address]
	s.nodeLock.RUnlock()
	if current != nil {
		return errors.New("节点已存在")
	}
	info, err := s.repository.FindByAddress(data.Address)
	if err != nil {
		return err
	}
	if info != nil {
		return errors.New("节点已存在")
	}
	item := &Node{Node: data, seenAt: data.LastHeart, Version: max(0, time.Time(data.UpdateTime.DateTime).UnixMicro())}
	if deleted {
		item.setVersion(max(time.Now().UnixMicro(), removed.version+1))
		err = s.repository.Save([]*model.Node{data})
	} else {
		err = s.repository.Create(data)
	}
	if err != nil {
		return err
	}
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	if s.byAddress[data.Address] == nil {
		s.putLocked(item.clone(), false)
	}
	return nil
}
