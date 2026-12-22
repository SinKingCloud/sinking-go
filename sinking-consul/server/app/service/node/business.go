package node

import (
	"fmt"
	"time"

	"server/app/enum/node_online_status"
	"server/app/enum/node_status"
	"server/app/model"
	repositoryNode "server/app/repository/node"
	"server/app/util/str"
)

// initialize 初始化节点，等待新的心跳确认在线状态。
func (s *service) initialize() {
	s.once.Do(func() {
		offline := node_online_status.Offline
		if err := s.UpdateAll(&repositoryNode.UpdateNode{OnlineStatus: &offline}); err != nil {
			panic(fmt.Errorf("初始化节点状态失败: %w", err))
		}
		all, err := s.repository.SelectAll()
		if err != nil {
			panic(fmt.Errorf("加载节点失败: %w", err))
		}
		for _, item := range all {
			item.OnlineStatus = offline
			entry := &Node{Node: item, Version: max(0, time.Time(item.UpdateTime.DateTime).UnixMicro())}
			if item.Status == node_status.Deleted {
				s.markDeletedLocked(item.Address, entry.Version)
				continue
			}
			s.putLocked(entry, false)
		}
	})
}

// clone 复制节点，避免把缓存中的指针传给调用方。
func (n *Node) clone() *Node {
	if n == nil || n.Node == nil {
		return nil
	}
	data := *n.Node
	item := *n
	item.Node = &data
	return &item
}

// GetGroup 获取分组下的节点快照。
func (s *service) GetGroup(group string) map[string]*Node {
	s.nodeLock.RLock()
	defer s.nodeLock.RUnlock()
	result := make(map[string]*Node, len(s.nodePool[group]))
	for address, value := range s.nodePool[group] {
		result[address] = value.clone()
	}
	return result
}

// Get 获取节点快照。
func (s *service) Get(group string, key string) *Node {
	s.nodeLock.RLock()
	defer s.nodeLock.RUnlock()
	return s.nodePool[group][key].clone()
}

// Each 遍历节点快照，回调不占用读锁。
func (s *service) Each(group string, fun func(value *Node)) {
	s.nodeLock.RLock()
	pool := s.nodePool[group]
	if group == "*" || group == "" {
		pool = s.byAddress
	}
	list := make([]*Node, 0, len(pool))
	for _, value := range pool {
		list = append(list, value.clone())
	}
	s.nodeLock.RUnlock()
	for _, item := range list {
		fun(item)
	}
}

// putLocked 按地址维护唯一节点和分组索引，调用方持有写锁。
func (s *service) putLocked(item *Node, dirty bool) {
	current := s.byAddress[item.Address]
	if current != nil && current.Group != item.Group {
		_, pending := s.dirty[item.Address]
		dirty = dirty || pending
		s.deleteLocked(current)
	}
	if s.nodePool[item.Group] == nil {
		s.nodePool[item.Group] = make(map[string]*Node)
	}
	if current == nil || current.Group != item.Group || current.Name != item.Name ||
		current.Status != item.Status || current.OnlineStatus != item.OnlineStatus {
		s.SetOperateTime(item.Group)
	}
	if current == nil {
		delete(s.deleted, item.Address)
	}
	s.cursor.Revision++
	item.revision = s.cursor.Revision
	s.byAddress[item.Address] = item
	s.nodePool[item.Group][item.Address] = item
	if dirty {
		s.dirty[item.Address] = struct{}{}
	}
}

// SetOperateTime 设置分组变更时间。
func (s *service) SetOperateTime(group string) {
	s.nodeLastOperateTimeLock.Lock()
	defer s.nodeLastOperateTimeLock.Unlock()
	s.nodeLastOperateTime[group] = max(time.Now().UnixMicro(), s.nodeLastOperateTime[group]+1)
}

// GetOperateTime 获取分组变更时间。
func (s *service) GetOperateTime(group string) int64 {
	s.nodeLastOperateTimeLock.RLock()
	defer s.nodeLastOperateTimeLock.RUnlock()
	return s.nodeLastOperateTime[group]
}

func (s *service) deleteLocked(item *Node) {
	delete(s.byAddress, item.Address)
	delete(s.nodePool[item.Group], item.Address)
	if len(s.nodePool[item.Group]) == 0 {
		delete(s.nodePool, item.Group)
	}
	delete(s.dirty, item.Address)
	s.SetOperateTime(item.Group)
}

// Register 注册节点或刷新心跳。
func (s *service) Register(group string, name string, address string) {
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	now := time.Now()
	current := s.byAddress[address]
	if current == nil {
		current = &Node{Node: &model.Node{Address: address, Status: node_status.Normal, CreateTime: str.DateTime(now)}}
		if removed, ok := s.deleted[address]; ok {
			current.setVersion(max(now.UnixMicro(), removed.version+1))
			current.RegisteredAt = current.Version
		}
	} else if current.Group == group && current.Name == name && current.OnlineStatus == node_online_status.Online {
		s.heartbeatLocked(current, now.Unix(), now.Unix())
		return
	} else {
		current = current.clone()
		if current.Group != group || current.Name != name {
			current.RegisteredAt = max(now.UnixMicro(), current.RegisteredAt+1)
		}
	}
	current.Group = group
	current.Name = name
	current.seenAt = now.Unix()
	current.OnlineStatus = node_online_status.Online
	current.LastHeart = max(current.LastHeart, now.Unix())
	s.putLocked(current, true)
}

// MarkOfflineBefore 将心跳超时的节点标记为离线。
func (s *service) MarkOfflineBefore(cutoff int64) {
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	for address, item := range s.byAddress {
		if item.OnlineStatus == node_online_status.Online && item.seenAt < cutoff {
			item.OnlineStatus = node_online_status.Offline
			s.cursor.Revision++
			item.revision = s.cursor.Revision
			s.dirty[address] = struct{}{}
			s.SetOperateTime(item.Group)
		}
	}
}

// heartbeatLocked 只接受严格递增的原始心跳，重复转发不延长存活时间。
func (s *service) heartbeatLocked(item *Node, heart, now int64) {
	if heart <= item.LastHeart {
		return
	}
	item.LastHeart = heart
	item.seenAt = now
	s.cursor.Revision++
	item.heartRevision = s.cursor.Revision
	if item.OnlineStatus != node_online_status.Online {
		item.OnlineStatus = node_online_status.Online
		item.revision = s.cursor.Revision
		s.SetOperateTime(item.Group)
	}
	s.dirty[item.Address] = struct{}{}
}

// GetAllOnlineNodes 获取指定分组正常在线的节点。
func (s *service) GetAllOnlineNodes(group string) []*model.Node {
	s.nodeLock.RLock()
	defer s.nodeLock.RUnlock()
	pool := s.nodePool[group]
	list := make([]*model.Node, 0, len(pool))
	for _, value := range pool {
		if value.OnlineStatus == node_online_status.Online && value.Status == node_status.Normal {
			item := *value.Node
			list = append(list, &item)
		}
	}
	return list
}
