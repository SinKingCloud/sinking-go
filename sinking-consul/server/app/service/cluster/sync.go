package cluster

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"server/app/model"
	"server/app/service/node"
)

type nodeSyncState struct {
	mu     sync.Mutex
	cursor node.SyncCursor
}

type nodeSyncResponse struct {
	node.SyncResult
}

// UnmarshalJSON 兼容旧节点返回的全量数组。
func (r *nodeSyncResponse) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '[' {
		return json.Unmarshal(data, &r.Nodes)
	}
	if len(data) == 0 || data[0] != '{' {
		return errors.New("节点同步响应格式错误")
	}
	return json.Unmarshal(data, &r.SyncResult)
}

// SynchronizeRemoteData 同步集群信息，写入期间跳过本轮同步。
func (s *service) SynchronizeRemoteData(ctx context.Context, remoteAddress string) error {
	if s.nodeService == nil && s.configService == nil {
		return nil
	}
	if s.setting == nil {
		return errors.New("系统设置服务未初始化")
	}
	if remoteAddress == s.GetLocalAddr() {
		return nil
	}
	s.syncMu.Lock()
	if s.lockUntil.After(time.Now()) {
		s.syncMu.Unlock()
		return nil
	}
	if s.syncCount == 0 {
		s.syncDone = make(chan struct{})
	}
	s.syncCount++
	s.syncMu.Unlock()
	defer func() {
		s.syncMu.Lock()
		s.syncCount--
		if s.syncCount == 0 {
			close(s.syncDone)
		}
		s.syncMu.Unlock()
	}()

	var err error
	if s.nodeService != nil {
		err = s.syncNodes(ctx, remoteAddress)
	}
	if s.configService != nil && ctx.Err() == nil {
		configErr := s.syncConfigs(ctx, remoteAddress)
		// 取消配置拉取时仍需向上报告前面的节点写入错误。
		if err != nil && errors.Is(configErr, context.Canceled) {
			return err
		}
		err = errors.Join(err, configErr)
	}
	return err
}

// syncNodes 同一地址只允许一个同步请求，合并成功后再推进游标。
func (s *service) syncNodes(ctx context.Context, address string) error {
	value, _ := s.nodeSync.LoadOrStore(address, &nodeSyncState{})
	state := value.(*nodeSyncState)
	if !state.mu.TryLock() {
		return nil
	}
	defer state.mu.Unlock()

	var result nodeSyncResponse
	body := map[string]interface{}{"cursor": state.cursor}
	if err := s.request(ctx, address, "node", body, &result); err != nil {
		return err
	}
	if err := s.nodeService.ApplySync(&result.SyncResult); err != nil {
		if errors.Is(err, node.ErrSyncReset) {
			state.cursor = node.SyncCursor{}
		}
		return err
	}
	state.cursor = result.Cursor
	return nil
}

func (s *service) syncConfigs(ctx context.Context, address string) error {
	body := map[string]interface{}{"sync": true, "show_content": false}
	var list []*model.Config
	if err := s.request(ctx, address, "config", body, &list); err != nil {
		return err
	}
	keys := s.configService.ChangedKeys(list)
	if len(keys) == 0 {
		return nil
	}
	body["show_content"] = true
	body["keys"] = keys
	var changes []*model.Config
	if err := s.request(ctx, address, "config", body, &changes); err != nil {
		return err
	}
	return s.configService.Sets(changes)
}
