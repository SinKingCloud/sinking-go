# redis 共享 Redis 客户端与分布式锁

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/redis)

使用 `server/app/util/redis` 中的 `*redis.Client` 复用 go-redis 的连接池。它实现 [cache.Interface](../cache/README.md)，还提供 `GetClient()` 返回 `github.com/redis/go-redis/v9` 的 `UniversalClient`，便于传入请求上下文、检查命令错误或使用 Streams。

## 初始化与连接归属

[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 通过[本地配置](../../../../sinking-admin/server/bootstrap/conf.go) 读取 `redis.host`、`redis.port`、`redis.pwd`、`redis.db`。对应环境变量为 `REDIS_HOST`、`REDIS_PORT`、`REDIS_PWD`、`REDIS_DB`。选择 Redis 队列时，单播使用 `XAUTOCLAIM`，需要 Redis 6.2 或更高版本。完整示例见[数据库、缓存和队列配置](../../operations.md#数据库缓存和队列配置)。

| 方法 | 行为 |
| --- | --- |
| `NewClient(host, port, pwd string, db int64) (*Client, error)` | 通过一个主机地址和端口连接 Redis。连接后执行 `PING`，探活失败时关闭客户端并返回错误。 |
| `GetClient()` | 返回底层客户端，原生命令复用客户端的连接池。 |
| `Close() error` | 关闭底层连接。独立创建的实例由创建方关闭。 |

`host` 和 `port` 分别填写，客户端只使用一个地址。例如 `redis.NewClient("redis-1", "6379", password, 0)` 连接 `redis-1:6379`。多个 Admin 实例可共用同一 Redis 地址和逻辑库。

`global.App.Redis` 与 `global.App.Cache` 指向同一对象。Redis 队列复用该客户端。选择 NATS 队列时，缓存、分布式锁、WebSocket 路由和 ID 分配仍依赖 Redis。启动时调用 [str.InitSnowWorker](../../../../sinking-admin/server/app/util/str/snow_flake.go) 分配首批 ID，连接或分配失败都会使 `LoadCache` 返回错误。等请求、任务和消费者结束后，由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 统一关闭共享连接。

## 示例

下例演示如何在 Redis 工具层区分缺失、空字符串和命令错误。第二个函数演示短时互斥，假定 `run` 能在 30 秒内完成。

```go
package example

import (
	"context"
	"errors"
	"time"

	"server/app/util/redis"

	goredis "github.com/redis/go-redis/v9"
)

func Lookup(ctx context.Context, c *redis.Client, key string) (string, bool, error) {
	value, err := c.GetClient().Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func Refresh(c *redis.Client, run func() error) error {
	const key = "demo:lock:refresh"
	if !c.Lock(key, (30 * time.Second).Milliseconds()) {
		return errors.New("未能获取刷新锁")
	}
	defer c.UnLock(key)
	return run()
}
```

## 缓存与锁

包装方法使用 `context.Background()`，过期参数为 **`int64` 毫秒数**。例如 `c.SetWithExpire(key, value, (2 * time.Minute).Milliseconds())` 对应原生命令 `c.GetClient().Set(ctx, key, value, 2*time.Minute).Err()`。完整的读写、计数和过期规则见 [缓存接口](../cache/README.md)。

- `Get` 只把非空字符串视为命中。`Delete(keys...)` 按每批最多 500 个键执行 `DEL`。失败时返回 false，已完成的删除不会回滚。
- `Lock(key, ttl)` 通过 `SetNX` 写入值 `1` 并设置固定有效期。键已存在或命令失败时返回 false。`IsLock(key)` 读取到整数 `1` 时返回 true。
- `UnLock(keys...)` 直接调用 `Delete`，不会核对持有者。为互斥锁设置足以覆盖完整操作的正数有效期。如果操作超过有效期，其他节点可能已取得同名锁，此时旧任务解锁会删除新锁。
- [滑块验证码](../captcha/README.md)和 [WebSocket 连接凭证](../../../../sinking-admin/server/app/service/socket/server.go)在锁内通过 `Get` 和 `Delete` 消费凭证。[任务投递](../../../../sinking-admin/server/app/service/task/lifecycle.go)和[任务执行](../../../../sinking-admin/server/app/service/task/queue.go)用固定期限的锁去重，见[缓存接口](../cache/README.md#一次性读取去重与互斥)。
- [实例心跳](../../../../sinking-admin/server/app/service/admin/dashboard.go)和 [WebSocket 路由](../../../../sinking-admin/server/app/queue/socket/route.go)通过 `global.App.Redis.GetClient()` 操作有序集合。实例按最后心跳时刻（秒）计分，连接按过期时刻（毫秒）计分。

## 批量释放

多个资源需要一起修改时，先去重并按固定顺序获取锁。只记录本次成功获取的键，中途失败也要释放已经取得的锁。下面用闭包在函数返回时读取最终的 `held` 列表，项目里的做法见[角色操作](../../../../sinking-admin/server/app/service/rbac/role.go)。

```go
package example

import (
	"errors"
	"slices"
	"time"

	"server/app/util/cache"
)

func WithLocks(c cache.Interface, keys []string, run func() error) error {
	keys = slices.Clone(keys)
	slices.Sort(keys)
	held := make([]string, 0, len(keys))
	defer func() { c.UnLock(held...) }()
	for _, key := range slices.Compact(keys) {
		if !c.Lock(key, (30 * time.Second).Milliseconds()) {
			return errors.New("未能获取全部锁")
		}
		held = append(held, key)
	}
	return run()
}
```

## 连接池配置

构造函数设置 `PoolSize=100`、`MinIdleConns=10`、`MaxIdleConns=50`，最长连接生命周期为 5 分钟，最长空闲时间为 1 分钟。读写超时各 2 秒，`MaxRetries=3`，关闭维护通知。等待连接和重试也会耗时。

源码见[客户端、缓存方法和分布式锁](../../../../sinking-admin/server/app/util/redis/redis.go)。
