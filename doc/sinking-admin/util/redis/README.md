# redis 共享 Redis 客户端与分布式锁

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/redis)

使用 `server/app/util/redis` 中的 `*redis.Client` 复用 go-redis 的连接池。它实现 [cache.Interface](../cache/README.md)，还提供 `GetClient()` 返回 `github.com/redis/go-redis/v9` 的 `UniversalClient`，便于传入请求上下文、检查命令错误或使用 Streams。

## 初始化与连接归属

[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 通过[本地配置](../../../../sinking-admin/server/bootstrap/conf.go) 读取 `redis.host`、`redis.port`、`redis.pwd`、`redis.db`。对应环境变量为 `REDIS_HOST`、`REDIS_PORT`、`REDIS_PWD`、`REDIS_DB`。项目使用 `GETDEL` 和 `XAUTOCLAIM`，需要 Redis 6.2 或更高版本，见 [运行配置](../../operations.md)。

| 方法 | 行为 |
| --- | --- |
| `NewClient(host, port, pwd string, db int64) (*Client, error)` | 主机、端口分别传入。构造函数用 `net.JoinHostPort` 拼接地址，创建连接池并执行 `PING`。探活失败时关闭客户端并返回错误。 |
| `GetClient()` | 返回底层客户端，原生命令复用同一个连接池。 |
| `Close() error` | 关闭底层客户端。独立创建的实例由创建方关闭。 |

`global.App.Redis` 与 `global.App.Cache` 指向同一对象。启动时还会调用 [str.InitSnowWorker](../../../../sinking-admin/server/app/util/str/snow_flake.go) 分配首批 ID，连接或分配失败都会使 `LoadCache` 返回错误。运行中请保留 ID 序列、锁和[队列](../queue/README.md)数据。等请求、任务、消费者及锁续期结束后，由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 统一关闭共享连接。

## 示例

在服务内把 `global.App.Redis` 传入 `Lookup`，即可区分缺失、空字符串和命令错误。第二个函数展示获取锁后如何确保释放。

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
	unlock, ok := c.Lock("demo:lock:refresh", (30 * time.Second).Milliseconds())
	if !ok {
		return errors.New("未能获取刷新锁")
	}
	defer unlock()
	return run()
}
```

## 缓存与锁

包装方法使用 `context.Background()`，过期参数为 **`int64` 毫秒数**。例如 `c.SetWithExpire(key, value, (2 * time.Minute).Milliseconds())` 对应原生命令 `c.GetClient().Set(ctx, key, value, 2*time.Minute).Err()`。完整的读写、计数和过期规则见 [缓存接口](../cache/README.md)。

- `Get` 和 `Take` 只把非空字符串视为命中。`Take` 用 `GETDEL` 读取并删除。`Delete(keys...)` 每批最多删除 500 个键，某批出错立即返回 false，已成功的批次保留结果。
- `Lock(key, ttl) (unlock func(), ok bool)` 通过 `SetNxWithExpire` 写入随机持有者标识。有效期必须为正，获取失败返回 `nil, false`。`IsLock` 仅检查键是否存在。
- 获取成功后每隔约 `ttl / 3` 尝试续期。调用 `unlock()` 会先停止并等待续期，再用 Lua 校验持有者后删除键。重复调用同一个释放函数只执行一次。遗漏释放可能导致锁一直续期。
- 续期和释放错误不会返回给业务。若连接中断超过有效期，其他节点可能取得锁，原任务仍会继续。需要防止重复写入时，还应使用幂等检查或数据库唯一约束，参考 [任务消费](../../../../sinking-admin/server/app/service/task/queue.go)。

## 连接池配置

构造函数设置 `PoolSize=100`、`MinIdleConns=10`、`MaxIdleConns=50`，最长连接生命周期为 5 分钟，最长空闲时间为 1 分钟。读写超时各 2 秒，`MaxRetries=3`，启用上下文超时并关闭维护通知。等待连接和重试也会耗时，业务调用可通过原生客户端传入带截止时间的上下文。

源码见 [客户端与缓存方法](../../../../sinking-admin/server/app/util/redis/redis.go) 和 [分布式锁](../../../../sinking-admin/server/app/util/redis/lock.go)。
