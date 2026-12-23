package socket

import (
	"hash/maphash"
	"slices"
	"sync"

	"github.com/SinKingCloud/sinking-go/sinking-websocket"
)

// connectionPool 按连接广播，按会话索引同一用户打开的多个页面。
type connectionPool struct {
	registry *sinking_websocket.Registry
	mu       sync.RWMutex
	sessions map[string][]*sinking_websocket.Connection
}

// getConnectionPool 获取分组连接池
func (s *service) getConnectionPool(group string) *connectionPool {
	index := maphash.String(s.groupSeed, group) % uint64(len(s.groupShards))
	shard := &s.groupShards[index]
	if value, ok := shard.Load(group); ok {
		return value.(*connectionPool)
	}
	return nil
}

// setConnection 登记本机连接
func (s *service) setConnection(group string, id string, conn *sinking_websocket.Connection) {
	pool := s.getConnectionPool(group)
	if pool == nil {
		index := maphash.String(s.groupSeed, group) % uint64(len(s.groupShards))
		shard := &s.groupShards[index]
		value, _ := shard.LoadOrStore(group, &connectionPool{
			registry: sinking_websocket.NewRegistry(),
			sessions: make(map[string][]*sinking_websocket.Connection),
		})
		pool = value.(*connectionPool)
	}
	pool.mu.Lock()
	pool.sessions[id] = append(pool.sessions[id], conn)
	pool.mu.Unlock()
	pool.registry.Store(conn.ID(), conn)
}

// getConnections 返回只读连接列表，发送时不占用连接池的锁。
func (s *service) getConnections(group string, id string) []*sinking_websocket.Connection {
	pool := s.getConnectionPool(group)
	if pool == nil {
		return nil
	}
	pool.mu.RLock()
	connections := pool.sessions[id]
	pool.mu.RUnlock()
	return connections
}

// deleteConnection 只移除当前连接，保留同一会话的其他页面。
func (s *service) deleteConnection(group string, id string, conn *sinking_websocket.Connection) {
	pool := s.getConnectionPool(group)
	if pool == nil {
		return
	}
	pool.registry.DeleteIfMatch(conn.ID(), conn)
	pool.mu.Lock()
	defer pool.mu.Unlock()
	connections := pool.sessions[id]
	if index := slices.Index(connections, conn); index >= 0 {
		if len(connections) == 1 {
			delete(pool.sessions, id)
		} else {
			// 发送方可能还在遍历原切片，删除时复制其余连接。
			pool.sessions[id] = slices.Concat(connections[:index], connections[index+1:])
		}
	}
}
