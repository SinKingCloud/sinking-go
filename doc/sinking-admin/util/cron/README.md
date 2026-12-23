# cron 按名称管理进程内定时任务

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/cron)

从 `server/app/util/cron` 导入。本包基于 `robfig/cron/v3`，支持秒级表达式、同名替换和按统一起点调度固定间隔任务。每个进程维护自己的调度表，任务配置由业务层保存。

## 启动时校对一次，之后每分钟校对

```go
package example

import (
	"context"
	"log"
	"time"

	"server/app/util/cron"
)

func Schedule(ctx context.Context, check func(context.Context) error) error {
	if err := check(ctx); err != nil {
		return err
	}
	c := cron.New()
	err := c.AddFunc("reload", "@every 1m", time.Time{}, func(at time.Time) {
		if err := check(ctx); err != nil {
			log.Printf("计划于 %s 执行的校对失败 %v", at.Format(time.RFC3339), err)
		}
	})
	if err != nil {
		return err
	}
	c.Start()
	defer c.Stop()
	<-ctx.Done()
	return ctx.Err()
}
```

调用方传入非空、能响应取消的 `check`。示例先同步调用它，首次失败时直接返回错误。定时回调接收计划触发时间 `at`，实际开始执行的时间可能更晚。回调没有返回值，业务错误需自行处理。

## API

| 方法 | 行为 |
| --- | --- |
| `New() *Cron` | 初始化调度器、表达式解析器和任务表，尚未启动调度。 |
| `Validate(spec string) error` | 只检查表达式。空串或解析失败返回错误。 |
| `AddFunc(name, spec string, start time.Time, cmd func(time.Time)) error` | 注册或替换任务。空名称、`nil` 回调或表达式解析失败会返回错误。校验通过后才移除同名旧条目。 |
| `Remove(name string)` | 取消未来调度，不会中断正在运行的业务回调。名称不存在时无操作。 |
| `Start()` | 异步启动调度，运行中再次调用无操作。 |
| `Stop()` | 停止调度并等待已触发的回调结束，保留任务表。 |

## 表达式和间隔起点

标准字段顺序为**秒、分、时、日、月、星期**。普通五字段表达式无法通过验证，默认使用进程本地时区。带时区时请在时区名后加空格和完整表达式。处理外部配置时要先排除 `CRON_TZ=UTC` 这类缺少空格和正文的字符串，当前解析器处理这类前缀时可能 panic。

| 表达式 | 触发时机 |
| --- | --- |
| `0 */5 * * * *` | 从每小时整点开始，每 5 分钟在第 0 秒触发。 |
| `0 30 9 * * 1-5` | 每周一到周五 09:30:00。 |
| `CRON_TZ=UTC 0 0 3 * * *` | 每天 UTC 03:00:00。 |
| `@daily` / `@hourly` | 每天零点 / 每个整点。 |
| `@every 1m30s` | 每隔 90 秒调度。最小间隔为 1 秒，较长间隔会舍去不足整秒的部分。 |

`start` 只对 `@every` 生效。传入 `time.Time{}` 时，从调度器启动或运行中添加任务的时间开始计时。传入非零时间时，将起点截到整秒，第一次计划触发在起点加一个间隔，之后按间隔递增。已经过去的触发点不会补跑。

例如起点为 09:00:10，间隔为 `@every 1m`，两个实例分别在 09:02:12 和 09:02:45 加载任务，下一次触发都在 09:03:10。对普通六字段表达式传入未来的 `start` 并不会推迟执行。

## 并发与退出

- 同一任务的不同轮次可以重叠。执行前会核对条目 ID，跳过已被替换或移除的旧条目。底层通过 `robfig.Recover` 捕获回调 panic 并使用默认日志记录。
- `Stop` 不发送取消信号，也没有等待超时。请从外部取消业务上下文，再等待调度器停止。不要在回调中同步调用 `Stop` 等待自身退出。回调自行启动的协程需单独管理。
- 项目在[创建](../../../../sinking-admin/server/app/service/task/business.go)和[更新](../../../../sinking-admin/server/app/service/task/update.go)时验证表达式。[任务服务](../../../../sinking-admin/server/app/service/task/lifecycle.go)每分钟对照数据库更新调度，用任务创建时间对齐各节点的 `@every`，再用任务 ID 和计划时间的 Unix 秒数生成执行编号并投递队列。[队列消费者](../../../../sinking-admin/server/app/service/task/queue.go)负责去重和并发控制。
- [手动执行](../../../../sinking-admin/server/app/service/task/job.go)由业务层向队列发送带独立执行编号的消息，无需修改调度表。

实现见 [cron.go](../../../../sinking-admin/server/app/util/cron/cron.go)。相关工具有 [queue](../queue/README.md) 和 [cmd](../cmd/README.md)。
