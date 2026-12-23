# cmd 执行一次性脚本并收集日志

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/cmd)

从 `server/app/util/cmd` 导入。本包将脚本文本写入临时文件，通过本机解释器执行，分别返回标准输出和标准错误，可选逐行日志回调。适合执行可信的短期维护脚本。周期调度可配合 [cron](../cron/README.md)。

## API

| 方法 | 说明 |
| --- | --- |
| `NewScriptExec(tempPath string, timeout int, writeLog func(string))` | 传入可写的临时父目录、以秒为单位的正整数超时值和日志回调。无需实时日志时传 `nil`。返回类型 `*scriptExec` 未导出，可用 `:=` 接收。 |
| `Execute(script string) (stdout, stderr string, err error)` | 同步执行一段脚本文本。只接收脚本内容，超时时间在构造时设置，没有传入外部上下文的入口。 |

## 输出普通日志和诊断信息

```go
package example

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"server/app/util/cmd"
)

func CheckScript() (string, error) {
	runner := cmd.NewScriptExec(os.TempDir(), 10, func(line string) {
		log.Printf("脚本输出 %s", line)
	})
	script := "echo ready\necho diagnostic >&2\n"
	if runtime.GOOS == "windows" {
		script = "@echo off\r\necho ready\r\necho diagnostic 1>&2\r\n"
	}
	stdout, stderr, err := runner.Execute(script)
	if err != nil {
		return stdout, fmt.Errorf("检查脚本失败 %w（标准错误 %s）", err, stderr)
	}
	return stdout, nil
}
```

脚本可以在退出码为 0 时向标准错误写入诊断信息，判断是否执行成功请检查 `err`。

项目的[脚本任务](../../../../sinking-admin/server/app/service/task/job.go)使用 [constant.TempPath](../../../../sinking-admin/server/app/constant/path.go) 作为父目录，超时为 600 秒。执行器在 `./runtime/temp/exec/` 下创建随机子目录。业务回调会过滤空白行，通过[任务日志队列](../../../../sinking-admin/server/app/service/task/queue.go)记录输出。

## 执行环境与文件

- 脚本不能为空，最大 2 MiB，按字节数计算。每次执行都会在 `<tempPath>/exec/` 下生成单独的临时目录，返回时尝试删除本次目录。父目录会保留，清理失败不会反映到返回值。
- 非 Windows 系统写入 `.sh` 文件并调用 `bash`，需要系统能找到 Bash。Windows 写入 `.bat`，通过 `cmd /C` 运行。执行器不自动转换输出编码。
- 临时目录只存放脚本。脚本继承服务的身份、工作目录和环境，没有文件或网络隔离。不要把请求参数、上传内容或其他不可信文本直接拼成脚本，日志中也不要输出敏感值。

## 超时和错误

超时从脚本文件准备好后开始计算。0 或负值会让期限立即过期，可能在启动阶段就返回错误。普通非零退出会返回已收集的 stdout、stderr 和包装后的执行错误，可用 `errors.As` 提取 `*exec.ExitError`。

检测到运行超时时返回两个空字符串及超时错误，先前已调用的日志回调不会撤销。超时错误没有包装 `context.DeadlineExceeded`。底层用 `exec.CommandContext` 控制直接启动的解释器，不保证回收整个子进程树。请避免脚本自行转入后台。执行器还会等待输出读取协程，回调阻塞时实际耗时可能超过设定期限。

## 输出约定

stdout 和 stderr 由两个协程分别扫描，同一 `writeLog` 可能并发调用。回调只收到去掉换行的文本，不带来源，跨流顺序不固定。共享缓冲区需要同步，示例使用可并发调用的标准日志函数。回调应短小，避免阻塞或 panic。

返回字符串按行补 `\n`。扫描器使用 `bufio.Scanner` 的默认单行限制（约 64 KiB），扫描错误不会透传，超长行可能导致后续输出缺失。实现调用 `cmd.Wait()` 后才等待两个读取协程结束，管道关闭时也可能漏掉末尾内容。输出全部累积在内存中，大量或需要完整保留的数据应由脚本另存结果文件，stdout 只输出摘要。

实现见 [cmd.go](../../../../sinking-admin/server/app/util/cmd/cmd.go)。相关工具有 [cron](../cron/README.md) 和 [queue](../queue/README.md)。
