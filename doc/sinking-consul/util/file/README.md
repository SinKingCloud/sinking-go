# file 本地文件、目录与文本分页

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/file)

从 `server/app/util/file` 导入。`file.NewDisk(root)` 返回 `*Disk`，用于操作服务器本地文件系统。

## 基准目录与文件创建

`root` 为空时使用当前工作目录 `./`。`Disk` 本身无需关闭。相对路径拼到基准目录，绝对路径直接使用。`Path(name, hasFile, full)` 在 `hasFile=true` 时返回路径本身，传 `false` 则返回父目录。`full=true` 时尝试转为绝对路径。计算路径不要求文件存在。

**基准目录无法限制访问范围。** 绝对路径、上级目录和符号链接都可能指向基准目录之外。请限定可访问的目录和文件名，尤其避免将请求参数直接交给删除、移动和覆盖操作。

| 方法 | 行为和返回值 |
| --- | --- |
| `CreateDir(name) error` | 递归建目录，权限参数为 `0755`。 |
| `CreateFile(name) error` | 排他创建，权限参数为 `0666`。父目录须存在，同名文件已存在时报错。 |
| `AutoCreate(name) error` | 以当前系统的路径分隔符结尾时递归建目录，否则补齐父目录并创建缺失的文件。已有文件不清空，但不校验已有对象的类型。 |
| `OpenFile(name string, flag, perm int)` | 返回 `(*os.File, error)`。标志位同 `os.OpenFile`，不补父目录，调用方负责关闭。 |
| `SetFileMode(name, mode) error` / `GetFileMode(name) uint32` | 权限位使用八进制，如 `0600`。读取失败返回 0，无法区分失败和权限 `0000`。 |
| `IsFile(name)` / `IsDir(name)` / `Exists(name)` | 使用 `os.Stat`，跟随符号链接。前两者出错返回 `false`。`IsFile` 匹配所有非目录对象。`Exists` 只有明确不存在时才返回 `false`。 |
| `Delete(name) error` | 使用 `os.RemoveAll` 递归删除，目标不存在通常不报错。 |

## 创建、读取和备份报告

`WriteReport` 排他创建一份报告，不覆盖已有文件。`ReadReport` 按修改时间查询最新 20 项，打印条数后再读取报告前 50 行。调用 `CopyReports` 前请准备一个与 `reports` 互不包含的空备份目录。

```go
package example

import (
	"context"
	"fmt"
	"os"

	"server/app/util/file"
)

func WriteReport(root, content string) error {
	disk := file.NewDisk(root)
	if err := disk.CreateDir("reports"); err != nil {
		return err
	}
	out, err := disk.OpenFile("reports/daily.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := out.WriteString(content)
	closeErr := out.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func ReadReport(root string) (string, error) {
	disk := file.NewDisk(root)
	files, total, err := disk.FileListWithPage("reports", 1, 20, "update_time", "desc")
	if err != nil {
		return "", err
	}
	fmt.Printf("本页 %d 项，共 %d 项\n", len(files), total)
	return disk.GetFileContent("reports/daily.txt", 1, 50)
}

func CopyReports(ctx context.Context, root, backupDir string) error {
	return file.NewDisk(root).CopyWithProcess(ctx, "reports", backupDir,
		func(current, total int64, name string, count, index int64) bool {
			fmt.Printf("%d/%d %s 已复制 %d/%d 字节\n", index+1, count, name, current, total)
			return true
		})
}
```

新建文件和目录的实际权限还受系统 umask 影响。`OpenFile` 返回的文件在写入失败后也需要关闭。

## 查看目录、统计与按行读取

- `FileInfo(name) (*File, error)` 返回 `Name`（末级名称）、`Size`（字节）、`Mode`（权限位）、`IsDir` 和 `UpdateTime`（Unix 秒）。目录的 `Size` 是系统元数据，计算目录内文件总大小请用 `Count`。
- `FileList(dir)` 只读一层，`FileTree(dir)` 递归填充 `Child`，均返回 `([]*FilesTree, error)`。单项元数据获取失败会跳过，递归读取子目录的错误也可能被忽略。
- `Count(name)` 返回 `(totalSize, fileCount, dirCount int64, err error)`。总大小为非目录项的字节数之和，统计目录时目录数包含根目录。
- `FileListWithPage(dir, page, pageSize, field, direction)` 返回 `([]*File, int64, error)`，分别为当前页、总条数和错误。页码和页容量均须大于 0。可按 `name`、`size`、`update_time` 排序，方向为 `desc`（忽略大小写）时降序。超过末页返回空切片。**读取目录失败时也会返回空切片、0 和 nil。** 需要区分读取错误与空目录时请使用 `FileList`。
- `GetFileContent(name, page, pageSize) (string, error)` 从第 1 页开始，容量单位为**行**。每次从文件开头扫描，返回的每行均以 `\n` 结尾，超过末页返回 `"", nil`。默认 `bufio.Scanner` 限制单行长度（约 64 KiB），跳过前几页时扫描失败也可能得到空结果。读取二进制或超长记录请用 `OpenFile`。

目录分页会读取整个目录并在内存中排序。总数按原始目录项计算，若部分条目读取元数据失败，实际列表会变短，按原始总数切片可能越界。

## 复制、移动和进度

`Rename("reports/daily.txt", "history/day1.txt")` 指定完整新路径。`Copy("reports/daily.txt", "history")` 和 `Move` 的第二个参数是**目录**，最终目标为 `history/daily.txt`。三者都可能先递归清除最终目标并创建父目录。操作前确认源可读、目标可覆盖，且源和目标不同、目录互不包含。移动或改名失败会尝试复制后删除，操作不保证原子性，失败时不会恢复旧目标。

`CopyWithProcess(ctx, src, destDir, callback)` 和 `MoveWithProcess(ctx, src, destDir, callback)` 的同步回调可以为 `nil`。五个回调参数依次是累计复制字节数、总字节数、当前文件名、文件总数和从 0 开始的文件序号。复制前会扫描总大小，在文件边界和约每 1 MiB 报告进度。`MoveWithProcess` 优先尝试直接改名，成功时只报告一次，目录大小按单项元数据计算。

请传入非空 `context.Context`。复制时会在扫描前后、遍历目录和读写数据时检查取消信号。回调返回 `true` 继续，返回 `false` 则中止复制并返回“操作被取消”错误。直接改名成功时移动已经完成，回调返回值会被忽略。回退到复制后删除时，删除源之前会再次检查上下文。取消后目标可能只包含部分数据。

进度达到总大小时仍可能发生错误，请以最终返回的 `error` 为准。普通复制不保证保留源文件权限和符号链接语义。实现见 [file.go](../../../../sinking-consul/server/app/util/file/file.go)。
