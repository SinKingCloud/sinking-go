package socket

import (
	"server/app/constant"
	"server/global"
	"strings"
	"time"
)

// Bind 登记或续期当前连接
func (s *Queue) Bind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	now := time.Now().UnixMilli()
	ttl := constant.CacheTimeWithSocketRoutes.Milliseconds()
	return global.App.Redis.TouchMember(key, s.node+"|"+connectionId, now+ttl, now, ttl)
}

// Unbind 旧连接关闭时只删除自己的路由
func (s *Queue) Unbind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	return global.App.Redis.RemoveMember(key, s.node+"|"+connectionId)
}

// getNodes 获取会话所有未过期连接所在的节点
func (s *Queue) getNodes(group string, id string) (map[string]struct{}, error) {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	members, err := global.App.Redis.MembersAfter(key, time.Now().UnixMilli())
	if err != nil || len(members) == 0 {
		return nil, err
	}
	nodes := make(map[string]struct{}, len(members))
	for _, member := range members {
		if node, _, ok := strings.Cut(member, "|"); ok && node != "" {
			nodes[node] = struct{}{}
		}
	}
	return nodes, nil
}
