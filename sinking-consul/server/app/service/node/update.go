package node

import (
	"errors"
	"time"

	"server/app/enum/node_online_status"
	"server/app/enum/node_status"
	repositoryNode "server/app/repository/node"
)

// UpdateAll 更新
func (s *service) UpdateAll(data *repositoryNode.UpdateNode) (err error) {
	if data == nil {
		return errors.New("更新数据不能为空")
	}
	if data.Status != nil {
		if _, ok := node_status.Map()[*data.Status]; !ok {
			return errors.New("节点状态不合法")
		}
	}
	if data.OnlineStatus != nil {
		if _, ok := node_online_status.Map()[*data.OnlineStatus]; !ok {
			return errors.New("节点在线状态不合法")
		}
	}
	return s.repository.UpdateAll(data)
}

// UpdateByAddresses 通过节点地址更新
func (s *service) UpdateByAddresses(addresses []string, data *repositoryNode.UpdateNode) (err error) {
	if data == nil {
		return errors.New("更新数据不能为空")
	}
	if data.Status != nil {
		if _, ok := node_status.Map()[*data.Status]; !ok {
			return errors.New("节点状态不合法")
		}
	}
	if data.OnlineStatus != nil {
		if _, ok := node_online_status.Map()[*data.OnlineStatus]; !ok {
			return errors.New("节点在线状态不合法")
		}
	}
	if data.Address != nil {
		return errors.New("节点地址不允许修改")
	}
	if data.Group == nil && data.Name == nil && data.Status == nil && data.OnlineStatus == nil && data.LastHeart == nil {
		return nil
	}
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	updates := *data
	if updates.Version == nil {
		version := s.NextVersion(addresses)
		updates.Version = &version
	}
	version := *updates.Version
	changed := make([]string, 0, len(addresses))
	s.nodeLock.RLock()
	for _, address := range addresses {
		item := s.byAddress[address]
		if item != nil && (version > item.Version || version == item.Version && data.Status != nil && *data.Status > item.Status) {
			changed = append(changed, address)
		}
	}
	s.nodeLock.RUnlock()
	if len(changed) == 0 {
		return nil
	}
	if err = s.repository.UpdateByAddresses(changed, &updates); err != nil {
		return err
	}
	// 仅更新指定字段，保留尚未写入数据库的心跳。
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	for _, address := range changed {
		item := s.byAddress[address].clone()
		if item == nil || item.Version > version {
			continue
		}
		if data.Group != nil {
			item.Group = *data.Group
		}
		if data.Name != nil {
			item.Name = *data.Name
		}
		if data.Status != nil {
			item.Status = *data.Status
		}
		if data.OnlineStatus != nil {
			item.OnlineStatus = *data.OnlineStatus
		}
		if data.LastHeart != nil {
			item.LastHeart = max(item.LastHeart, *data.LastHeart)
			item.seenAt = item.LastHeart
		}
		item.setVersion(version)
		s.putLocked(item, false)
	}
	return nil
}

// NextVersion 同一批操作共用一个版本，同一微秒内再次编辑仍能区分先后。
func (s *service) NextVersion(addresses []string) int64 {
	s.nodeLock.RLock()
	defer s.nodeLock.RUnlock()
	version := time.Now().UnixMicro()
	for _, address := range addresses {
		if item := s.byAddress[address]; item != nil {
			version = max(version, item.Version+1)
		}
	}
	return version
}
