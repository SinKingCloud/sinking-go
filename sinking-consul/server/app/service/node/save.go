package node

import "server/app/model"

// Save 只保存有变化的节点，保存期间收到的心跳留到下一轮处理。
func (s *service) Save() error {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()

	s.nodeLock.Lock()
	nodes := make([]*model.Node, 0, len(s.dirty))
	for address := range s.dirty {
		node := *s.byAddress[address].Node
		nodes = append(nodes, &node)
	}
	clear(s.dirty)
	s.nodeLock.Unlock()

	if len(nodes) == 0 {
		return nil
	}
	if err := s.repository.Save(nodes); err != nil {
		s.nodeLock.Lock()
		for _, node := range nodes {
			if s.byAddress[node.Address] != nil {
				s.dirty[node.Address] = struct{}{}
			}
		}
		s.nodeLock.Unlock()
		return err
	}
	return nil
}
