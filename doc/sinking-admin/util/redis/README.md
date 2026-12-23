# redis 共享 Redis 客户端与分布式锁

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/redis)

使用 `server/app/util/redis` 中的 `*redis.Client` 复用 go-redis 的连接池。它实现 [cache.Interface](../cache/README.md)，还提供 `GetClient()` 返回 `github.com/redis/go-redis/v9` 的 `UniversalClient`，便于传入请求上下文、检查命令错误或使用 Streams。

## 初始化与连接归属

[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 通过[本地配置](../../../../sinking-admin/server/bootstrap/conf.go) 读取 `redis.host`、`redis.port`、`redis.pwd`、`redis.db`。对应环境变量为 `REDIS_HOST`、`REDIS_PORT`、`REDIS_PWD`、`REDIS_DB`。单播队列使用 `XAUTOCLAIM`，需要 Redis 6.2 或更高版本。完整示例见 [MySQL 和 Redis 节点配置](../../operations.md#mysql-和-redis-节点配置)。

| 方法 | 行为 |
| --- | --- |
| `NewClient(host, port, pwd string, db int64) (*Client, error)` | 一个地址使用单机模式，多个地址作为 Redis Cluster 种子节点。连接后执行 `PING`，探活失败时关闭客户端并返回错误。 |
| `GetDb() int64` | 返回逻辑库号。单机模式使用配置值，集群模式固定为 0。 |
| `GetClient()` | 返回底层客户端，原生命令复用客户端的连接池。 |
| `Close() error` | 释放当前客户端持有的锁并关闭底层连接。独立创建的实例由创建方关闭。 |

`host` 可传逗号分隔的地址，未指定端口的节点使用 `port`。例如 `redis.NewClient("redis-1,redis-2:6380", "6379", password, 0)` 使用 `redis-1:6379` 和 `redis-2:6380` 连接同一个 Redis Cluster。地址为空或多地址模式下 `db != 0` 时，构造函数返回错误。

`global.App.Redis` 与 `global.App.Cache` 指向同一对象，队列也复用该客户端。启动时还会调用 [str.InitSnowWorker](../../../../sinking-admin/server/app/util/str/snow_flake.go) 分配首批 ID，连接或分配失败都会使 `LoadCache` 返回错误。运行中请保留 ID 序列、锁和[队列](../queue/README.md)数据。等请求、任务、消费者及锁续期结束后，由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 统一关闭共享连接。

## 示例

下例演示如何在 Redis 工具层区分缺失、空字符串和命令错误。第二个函数展示获取锁后如何确保释放。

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

- `Get` 只把非空字符串视为命中。`Delete(keys...)` 每批最多删除 500 个键。单机模式批量执行 `DEL`，集群模式下多键删除通过管道分别发送单键 `DEL`，避免跨槽操作。失败时返回 false，已完成的删除不会回滚。
- [滑块验证码](../captcha/README.md)和 [WebSocket 连接凭证](../../../../sinking-admin/server/app/service/socket/server.go)在分布式锁内通过 `Get` 和 `Delete` 消费凭证，退出时调用 `UnLock`。
- [任务队列](../../../../sinking-admin/server/app/queue/task/task.go)使用 [AddStream](../../../../sinking-admin/server/app/util/redis/stream.go) 在同一段 Lua 脚本中入队并记录调度标记。消费者执行前调用 `MarkRun`，通过 `SetNX` 写入一小时后自动过期的执行标记。
- [实例心跳](../../../../sinking-admin/server/app/service/admin/dashboard.go)和 [WebSocket 路由](../../../../sinking-admin/server/app/queue/socket/route.go)通过 [TouchMember](../../../../sinking-admin/server/app/util/redis/member.go) 更新有序集合。实例按最后心跳时刻（秒）计分，连接按过期时刻（毫秒）计分。退出时用 `RemoveMember` 移除对应成员。
- `Lock(key string, ttl int64) bool` 调用 `SetNX` 写入随机持有者标识和有效期。有效期非正、锁已被占用或命令失败时返回 false。`IsLock(key)` 只检查键是否存在，实际能否执行以 `Lock` 的返回值为准。
- 获取成功后，客户端每隔约 `ttl / 3` 尝试续期。用同一个 `*redis.Client` 调用 `UnLock(keys ...string) bool`，逐个停止并等待续期结束，再释放锁。续期和释放都通过 Lua 脚本核对持有者，避免修改其他节点重新取得的锁。
- `UnLock` 跳过当前客户端没有记录的键。任一释放命令出错时返回 false，其余键仍会继续处理。返回 true 表示没有命令错误，锁已过期或持有者已改变时也可能返回 true。遗漏释放可能导致锁持续续期。
- 续期错误不会返回给正在执行的业务。若连接中断超过有效期，其他节点可能取得锁，原任务仍会继续。需要防止重复写入时，还应使用幂等检查或数据库唯一约束，参考[任务消费](../../../../sinking-admin/server/app/service/task/queue.go)。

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

构造函数设置 `PoolSize=100`、`MinIdleConns=10`、`MaxIdleConns=50`，最长连接生命周期为 5 分钟，最长空闲时间为 1 分钟。读写超时各 2 秒，`MaxRetries=3`，启用上下文超时并关闭维护通知。等待连接和重试也会耗时，业务调用可通过原生客户端传入带截止时间的上下文。

源码见 [客户端与缓存方法](../../../../sinking-admin/server/app/util/redis/redis.go) 和 [分布式锁](../../../../sinking-admin/server/app/util/redis/lock.go)。
