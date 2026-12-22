package node

import (
	"errors"
	"time"

	"server/app/enum/node_online_status"
	"server/app/enum/node_status"
	"server/app/util/str"
)

var ErrSyncReset = errors.New("缺少节点信息，下次重新同步")

// GetSyncNodes 兼容旧版集群接口，返回全部已知节点。
func (s *service) GetSyncNodes() []*Node {
	return s.SyncNodes(SyncCursor{}).Nodes
}

// SyncNodes 每个地址只保留最新变更，无需保存历史日志或为每个邻居复制节点表。
func (s *service) SyncNodes(cursor SyncCursor) *SyncResult {
	s.nodeLock.RLock()
	defer s.nodeLock.RUnlock()
	result := &SyncResult{Cursor: s.cursor}
	if cursor == s.cursor {
		return result
	}
	if cursor.Epoch != s.cursor.Epoch || cursor.Revision > s.cursor.Revision {
		cursor.Revision = 0
	}
	if cursor.Revision == 0 {
		result.Nodes = make([]*Node, 0, len(s.byAddress))
	}
	for _, item := range s.byAddress {
		if item.revision > cursor.Revision {
			result.Nodes = append(result.Nodes, item.clone())
		} else if item.heartRevision > cursor.Revision {
			if result.Hearts == nil {
				result.Hearts = make(map[string]Heartbeat)
			}
			result.Hearts[item.Address] = Heartbeat{
				Group: item.Group, Name: item.Name,
				LastHeart: item.LastHeart, RegisteredAt: item.RegisteredAt,
			}
		}
	}
	if cursor.Revision >= s.deleteRevision {
		return result
	}
	for address, item := range s.deleted {
		if item.revision > cursor.Revision {
			if result.Deleted == nil {
				result.Deleted = make(map[string]int64)
			}
			result.Deleted[address] = item.version
		}
	}
	return result
}

// ApplySync 合并邻居变化，缺失基础信息时让对端下次补发快照。
func (s *service) ApplySync(data *SyncResult) error {
	if len(data.Deleted) > 0 {
		if err := s.deleteVersions(data.Deleted); err != nil {
			return err
		}
	}
	if len(data.Nodes) > 0 {
		s.Sets(data.Nodes)
	}
	if len(data.Hearts) == 0 {
		return nil
	}
	now := time.Now().Unix()
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	var err error
	for address, heart := range data.Hearts {
		if address == "" || heart.Group == "" || heart.Name == "" || heart.LastHeart <= 0 {
			err = ErrSyncReset
			continue
		}
		item := s.byAddress[address]
		if item == nil {
			if removed, ok := s.deleted[address]; !ok || heart.LastHeart > removed.version/1e6 {
				err = ErrSyncReset
			}
			continue
		}
		if heart.LastHeart < item.LastHeart || heart.LastHeart == item.LastHeart && heart.RegisteredAt <= item.RegisteredAt {
			continue
		}
		if item.Group == heart.Group && item.Name == heart.Name && item.RegisteredAt == heart.RegisteredAt {
			s.heartbeatLocked(item, heart.LastHeart, now)
			continue
		}
		next := item.clone()
		next.Group, next.Name = heart.Group, heart.Name
		next.RegisteredAt = heart.RegisteredAt
		if heart.LastHeart > item.LastHeart {
			next.LastHeart, next.seenAt = heart.LastHeart, now
			next.OnlineStatus = node_online_status.Online
		}
		s.putLocked(next, true)
	}
	return err
}

// Sets 按地址独立合并注册信息与管理状态，较旧的心跳也可能携带较新的暂停操作。
func (s *service) Sets(list []*Node) {
	now := time.Now().Unix()
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	for _, item := range list {
		if item == nil || item.Node == nil || item.Address == "" || item.Group == "" || item.Name == "" {
			continue
		}
		if _, ok := node_status.Map()[item.Status]; !ok {
			continue
		}
		if _, ok := node_online_status.Map()[item.OnlineStatus]; !ok {
			continue
		}
		version := item.Version
		if version == 0 {
			version = max(0, time.Time(item.UpdateTime.DateTime).UnixMicro())
		}
		if removed, ok := s.deleted[item.Address]; ok && item.LastHeart <= removed.version/1e6 && version <= removed.version {
			continue
		}
		current := s.byAddress[item.Address]
		var next *Node
		if current == nil {
			next = item.clone()
			next.seenAt = now
		} else {
			newHeart := item.LastHeart > current.LastHeart
			newStatus := version > current.Version || version == current.Version && item.Status > current.Status
			newRegistration := item.LastHeart == current.LastHeart && item.RegisteredAt > current.RegisteredAt
			if !newStatus && !newHeart && !newRegistration {
				continue
			}
			if newHeart && !newStatus && item.OnlineStatus == node_online_status.Online &&
				item.RegisteredAt == current.RegisteredAt && current.Group == item.Group && current.Name == item.Name {
				s.heartbeatLocked(current, item.LastHeart, now)
				continue
			}
			next = current.clone()
			if newHeart || newRegistration {
				next.Group, next.Name = item.Group, item.Name
				next.RegisteredAt = item.RegisteredAt
			}
			if newHeart {
				next.LastHeart, next.OnlineStatus = item.LastHeart, item.OnlineStatus
				next.seenAt = now
			}
			if !newStatus {
				s.putLocked(next, true)
				continue
			}
		}
		next.Status = item.Status
		next.setVersion(version)
		s.putLocked(next, true)
	}
}

func (n *Node) setVersion(version int64) {
	n.Version = version
	if version > 0 {
		n.UpdateTime.DateTime = str.DateTime(time.UnixMicro(version))
	}
}
