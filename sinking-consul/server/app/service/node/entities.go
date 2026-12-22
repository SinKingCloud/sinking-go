package node

import "server/app/model"

// Node 节点快照，变更序号和心跳接收时间只在本机使用。
type Node struct {
	*model.Node
	Version       int64 `json:"version,omitempty"`
	RegisteredAt  int64 `json:"registered_at,omitempty"` // 同秒改名时区分先后
	seenAt        int64
	revision      uint64
	heartRevision uint64
}

// deletion 删除后只保留同步所需的版本和变更序号。
type deletion struct {
	version  int64
	revision uint64
}

// SyncCursor 每个邻居独立记录进度，进程重启后旧游标失效。
type SyncCursor struct {
	Epoch    string `json:"epoch"`
	Revision uint64 `json:"revision"`
}

// Heartbeat 只传注册信息，避免多邻居同步时给同一地址的旧分组续期。
type Heartbeat struct {
	Group        string `json:"g"`
	Name         string `json:"n"`
	LastHeart    int64  `json:"t"`
	RegisteredAt int64  `json:"r,omitempty"`
}

// SyncResult 同一地址在两轮之间只传最新变化。
type SyncResult struct {
	Cursor  SyncCursor           `json:"cursor"`
	Nodes   []*Node              `json:"nodes,omitempty"`
	Hearts  map[string]Heartbeat `json:"hearts,omitempty"`
	Deleted map[string]int64     `json:"deleted,omitempty"`
}
