package node

import (
	"server/app/enum/node_online_status"
	"server/app/enum/node_status"
	"server/app/model"
)

// DeleteByAddress 删除节点并保留版本，避免邻居重新传回已删除的服务。
func (s *service) DeleteByAddress(addresses []string, sourceVersion ...int64) error {
	var version int64
	if len(sourceVersion) > 0 {
		version = sourceVersion[0]
	}
	if version == 0 {
		version = s.NextVersion(addresses)
	}
	versions := make(map[string]int64, len(addresses))
	for _, address := range addresses {
		versions[address] = version
	}
	return s.deleteVersions(versions)
}

func (s *service) deleteVersions(versions map[string]int64) error {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	var changes []*model.Node
	s.nodeLock.RLock()
	for address, version := range versions {
		if address == "" || version <= 0 {
			continue
		}
		if s.deleted[address].version >= version {
			continue
		}
		if item := s.byAddress[address]; item != nil && (item.LastHeart > version/1e6 || item.Version > version) {
			continue
		}
		removed := &Node{Node: &model.Node{Address: address, Status: node_status.Deleted, OnlineStatus: node_online_status.Offline}}
		removed.setVersion(version)
		removed.CreateTime = removed.UpdateTime.DateTime
		changes = append(changes, removed.Node)
	}
	s.nodeLock.RUnlock()
	if len(changes) == 0 {
		return nil
	}
	if err := s.repository.Save(changes); err != nil {
		return err
	}
	s.nodeLock.Lock()
	defer s.nodeLock.Unlock()
	for _, data := range changes {
		version := versions[data.Address]
		if item := s.byAddress[data.Address]; item != nil {
			if item.LastHeart > version/1e6 || item.Version > version {
				s.dirty[item.Address] = struct{}{}
				continue
			}
			s.deleteLocked(item)
		}
		s.markDeletedLocked(data.Address, version)
	}
	return nil
}

func (s *service) markDeletedLocked(address string, version int64) {
	s.cursor.Revision++
	s.deleteRevision = s.cursor.Revision
	s.deleted[address] = deletion{version: version, revision: s.cursor.Revision}
}
