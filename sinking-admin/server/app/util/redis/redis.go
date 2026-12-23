package redis

import (
	"context"
	"errors"
	"fmt"
	"server/app/util/str"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

type Client struct {
	client redis.UniversalClient
	db     int64
	locks  sync.Map
}

// NewClient 单地址连接 Redis，多个地址作为 Redis Cluster 的种子节点。
func NewClient(host string, port string, pwd string, db int64) (*Client, error) {
	addrs := str.NewStrTool().HostPorts(strings.Split(host, ","), port)
	if len(addrs) == 0 {
		return nil, errors.New("Redis地址不能为空")
	}
	if len(addrs) > 1 && db != 0 {
		return nil, errors.New("Redis Cluster 仅支持 DB 0")
	}
	opt := &redis.UniversalOptions{
		Addrs:                 addrs,
		Password:              pwd,
		DB:                    int(db),
		PoolSize:              100,
		MinIdleConns:          10,
		MaxIdleConns:          50,
		ConnMaxLifetime:       5 * time.Minute,
		ConnMaxIdleTime:       1 * time.Minute,
		MaxRetries:            3,
		ReadTimeout:           2 * time.Second,
		WriteTimeout:          2 * time.Second,
		ContextTimeoutEnabled: true,
		MaintNotificationsConfig: &maintnotifications.Config{
			Mode: maintnotifications.ModeDisabled,
		},
	}
	client := redis.NewUniversalClient(opt)
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("Redis连接失败: %w", err)
	}
	return &Client{client: client, db: db}, nil
}

// Get 获取缓存
func (c *Client) Get(key string) (string, bool) {
	ctx := context.Background()
	reply, err := c.client.Get(ctx, key).Result()
	if err != nil || reply == "" {
		return "", false
	}
	return reply, true
}

// SetWithExpire 设置缓存(带过期时间)
func (c *Client) SetWithExpire(key string, value string, ttl int64) bool {
	ctx := context.Background()
	expiration := time.Duration(ttl) * time.Millisecond
	err := c.client.Set(ctx, key, value, expiration).Err()
	return err == nil
}

// Set 设置缓存(不过期)
func (c *Client) Set(key string, value string) bool {
	ctx := context.Background()
	err := c.client.Set(ctx, key, value, 0).Err()
	return err == nil
}

// SetExpire 设置过期时间
func (c *Client) SetExpire(key string, ttl int64) bool {
	ctx := context.Background()
	expiration := time.Duration(ttl) * time.Millisecond
	result := c.client.PExpire(ctx, key, expiration).Val()
	return result
}

// Remember 获取缓存,不存在则设置
func (c *Client) Remember(key string, fun func() string, ttl int64) string {
	value, exists := c.Get(key)
	if !exists {
		value = fun()
		c.SetWithExpire(key, value, ttl)
	}
	return value
}

// Delete 删除缓存
func (c *Client) Delete(keys ...string) bool {
	if len(keys) == 0 {
		return true
	}
	const batchSize = 500
	ctx := context.Background()
	total := len(keys)
	for i := 0; i < total; i += batchSize {
		end := i + batchSize
		if end > total {
			end = total
		}
		if cluster, ok := c.client.(*redis.ClusterClient); ok && end-i > 1 {
			// 不同槽位的键不能一起 DEL，管道按节点批量发送单键命令。
			_, err := cluster.Pipelined(ctx, func(pipe redis.Pipeliner) error {
				for _, key := range keys[i:end] {
					pipe.Del(ctx, key)
				}
				return nil
			})
			if err != nil {
				return false
			}
		} else if err := c.client.Del(ctx, keys[i:end]...).Err(); err != nil {
			return false
		}
	}
	return true
}

// Close 释放当前客户端的锁并关闭连接
func (c *Client) Close() error {
	c.locks.Range(func(key, _ any) bool {
		c.UnLock(key.(string))
		return true
	})
	return c.client.Close()
}

// Inc 自增
func (c *Client) Inc(key string) int {
	ctx := context.Background()
	reply, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return 0
	}
	return int(reply)
}

// Dec 自减
func (c *Client) Dec(key string) int {
	ctx := context.Background()
	reply, err := c.client.Decr(ctx, key).Result()
	if err != nil {
		return 0
	}
	return int(reply)
}

// GetDb 获取 Redis 数据库编号，集群固定为 0。
func (c *Client) GetDb() int64 {
	return c.db
}

// GetClient 获取底层Redis客户端
func (c *Client) GetClient() redis.UniversalClient {
	return c.client
}
