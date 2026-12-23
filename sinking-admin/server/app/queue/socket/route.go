package socket

import (
	"context"
	"server/app/constant"
	"server/global"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Bind 登记或续期当前连接
func (s *Queue) Bind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	now := time.Now().UnixMilli()
	ctx := context.Background()
	pipe := global.App.Redis.GetClient().TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(now, 10))
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now + constant.CacheTimeWithSocketRoutes.Milliseconds()), Member: s.node + "|" + connectionId})
	pipe.PExpire(ctx, key, constant.CacheTimeWithSocketRoutes)
	_, err := pipe.Exec(ctx)
	return err
}

// Unbind 旧连接关闭时只删除自己的路由
func (s *Queue) Unbind(group string, id string, connectionId string) error {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	return global.App.Redis.GetClient().ZRem(context.Background(), key, s.node+"|"+connectionId).Err()
}

// getNodes 获取会话所有未过期连接所在的节点
func (s *Queue) getNodes(group string, id string) (map[string]struct{}, error) {
	key := constant.CacheNameWithSocketRoutes + group + "|" + id
	members, err := global.App.Redis.GetClient().ZRangeByScore(context.Background(), key, &redis.ZRangeBy{
		Min: "(" + strconv.FormatInt(time.Now().UnixMilli(), 10),
		Max: "+inf",
	}).Result()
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
