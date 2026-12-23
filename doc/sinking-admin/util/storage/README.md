# storage 本地存储、阿里云 OSS 与分片续传

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/storage)

从 `server/app/util/storage` 导入。业务依赖 [storage.Storage 接口](../../../../sinking-admin/server/app/util/storage/simple.go)，由 `*storage.Client` 实现。项目通过[通道配置](../../../../sinking-admin/server/app/service/storage/client.go)创建本地存储或阿里云 OSS 客户端，分别处理[普通上传](../../../../sinking-admin/server/app/service/storage/upload.go)和[分片续传](../../../../sinking-admin/server/app/service/storage/chunk.go)。从后台配置通道和场景请看[本地存储示例](../../workflows.md#创建本地存储通道和上传场景)。

## 本地存储

`NewLocal(LocalConfig)` 返回 `(*Client, error)`。`Root` 是文件根目录，`Prefix` 是通道的相对子目录。Admin 使用 `Root: "data/storage"`，通道的 `path` 对应 `Prefix`。例如 `Prefix` 为 `uploads` 时，调用 `Put` 写入逻辑键 `reports/day.txt` 会保存到 `data/storage/uploads/reports/day.txt`。后续打开、查询、删除时仍传 `reports/day.txt`。

下面的程序在临时目录写入一份报告，通过 `Preview` 读回内容并输出 `storage-ok`。可在 `sinking-admin/server` 模块中运行。示例退出时关闭文件流并清理临时目录。

```go
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"strings"

	"server/app/util/storage"
)

func main() {
	root, err := os.MkdirTemp("", "storage-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)

	store, err := storage.NewLocal(storage.LocalConfig{
		Root: root, Prefix: "uploads", UploadKey: rand.Text(),
	})
	if err != nil {
		panic(err)
	}
	info, err := store.Put(context.Background(), "reports/day.txt", strings.NewReader("storage-ok"))
	if err != nil {
		panic(err)
	}
	preview, err := store.Preview(info.Key)
	if err != nil {
		panic(err)
	}
	defer preview.File.Close()
	content, err := io.ReadAll(preview.File)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(content))
}
```

`UploadKey` 用于校验分片任务 ID。上例只运行一次，因此临时生成密钥。需要跨请求或重启续传时，同一通道的客户端要复用同一密钥。Admin 会在服务端生成并保存密钥，后台表单只需填写目录。部署多实例时还要[共享完整的存储目录](../../operations.md#多实例共享本地文件)。

本地文件通过 Admin 的 `/storage/preview/:scene_id/:hash` 预览。常用图片和音视频支持直接预览和 HTTP Range 请求，其他文件按附件下载。直接调用工具包写文件只会保存文件，不会生成 Admin 的场景和文件记录。需要预览地址时请调用[上传接口](../../workflows.md#在指定场景上传文件)。

## 阿里云 OSS

使用 `NewAliyunOSS(AliyunOSSConfig)` 或 `New(Config{Provider: ProviderAliyunOSS, ...})`，均返回 `(*Client, error)`，无需手动关闭。统一入口 `New` 通过 `ProviderAliyunOSS`（`aliyun_oss`）和 `ProviderLocal`（`local`）区分两种存储。以下为 OSS 配置项。

| 配置项 | 说明 |
| --- | --- |
| `Endpoint`、`Bucket` | 必填。OSS 地域节点和存储桶名，二者分开传。建议节点显式使用 HTTPS |
| `AccessKeyID`、`AccessKeySecret` | 必填。由服务端读取，禁止直接把配置结构返回给前端 |
| `SecurityToken`、`Region` | 可选。临时凭据传配套令牌。设置地域会启用 SDK V4 签名 |
| `Prefix` | 统一的对象名前缀，对应项目通道的 `Path`。业务调用时不要重复拼接 |
| `Domain`、`UseHTTPS` | 生成公开地址时优先使用自定义域名。显式协议会影响选择。未指定协议时默认 HTTPS，单设 `UseHTTPS=false` 不会强制使用 HTTP |

调用方传逻辑 `key`，例如配置 `Prefix="cloud"`，上传 `reports/day.txt` 后，`ObjectInfo.Key` 为 `reports/day.txt`，`ProviderKey` 为 `cloud/reports/day.txt`。数据库保存逻辑键，后续查、签名、复制和删除继续用它。内部统一斜杠、清理路径，空键和清理后仍指向上级的键会报错。业务侧仍需按用户权限限制可访问的对象范围。

## 选择上传方式

| 方法 | 适用场景 |
| --- | --- |
| `Put(ctx, key, body)` | 普通上传，直接传 `io.Reader`，不需要声明长度 |
| `UploadLarge(ctx, key, body, size, chunkSize)` | 自动分片并合并。总长未知可传 0，已知正总长不超过实际分片大小时改用普通上传 |
| `StartUpload` → `UploadPart` → `GetUpload` → `FinishUpload` | 需要跨请求保存进度、补传缺失分片。放弃时调用 `CancelUpload` |

`size` 和 `chunkSize` 是 `int64` 字节数。`chunkSize` 传 0 时，本地存储和 OSS 默认都使用 8 MiB。OSS 最小分片为 5 MiB，已知总长时还会为不超过 10,000 片而增大分片。自动分片按顺序读取，使用约一个分片的缓冲区，失败时尝试中止会话，不提供可恢复的任务 ID。

```go
package example

import (
	"context"
	"io"
	"time"

	"server/app/util/storage"
)

func OpenStore(endpoint, bucket, id, secret string) (*storage.Client, error) {
	return storage.NewAliyunOSS(storage.AliyunOSSConfig{
		Endpoint: endpoint, Bucket: bucket, Prefix: "cloud",
		AccessKeyID: id, AccessKeySecret: secret, UseHTTPS: true,
	})
}

func PutReport(ctx context.Context, store storage.Storage, body io.Reader) (*storage.ObjectInfo, error) {
	return store.Put(ctx, "reports/day.txt", body)
}

func ReportURL(ctx context.Context, store storage.Storage, key string) (string, error) {
	return store.SignedURL(ctx, key, 10*time.Minute)
}
```

调用方负责关闭源文件。`Put` 和 `UploadLarge` 会优先按扩展名推断 Content-Type，未知类型最多预读 512 字节再放回流首。手动分片初始化没有内容流，只能根据键名推断。上传成功返回 `*ObjectInfo`，包含逻辑键、实际键、字节大小和最后修改时间。ETag、元数据和 URL 等字段取决于存储类型，不要把 ETag 当作业务文件哈希。上例的 `ReportURL` 仅用于 OSS。

## 补传缺失的分片

1. 用 `id, err := store.StartUpload(ctx, key, size, 0)` 创建任务，持久化返回的 `id`、业务用户、文件标识与声明总长。后续接口都要原样传回此 ID，请勿替换为 OSS 上传编号。地域、节点、桶、前缀或密钥等配置变化可能导致旧 ID 无法验证。
2. `GetUpload(ctx, id) (*UploadState, error)` 返回有效 `ChunkSize`、声明的 `Size`、已上传序号 `UploadedParts` 和已确认字节数 `CommittedBytes`。用返回的分片大小切片。序号从 **1** 开始，偏移为 `(partNumber-1)*ChunkSize`，最后一片可较小。字节总数不能代替连续偏移。
3. `UploadPart(ctx, id, partNumber, body, size)` 最后一个参数是本片实际字节数，须为正。调用方应确保使用同一份未修改的文件，校验分片边界和完整性。
4. `FinishUpload(ctx, id)` 按序合并已上传的分片。以下函数演示对已知总长的非空文件补传并检查后再合并。每个任务只安排一个合并者。

```go
package example

import (
	"context"
	"errors"
	"io"

	"server/app/util/storage"
)

func Resume(ctx context.Context, store storage.Storage, id string, src io.ReaderAt) (*storage.ObjectInfo, error) {
	state, err := store.GetUpload(ctx, id)
	if err != nil {
		return nil, err
	}
	if state.Size <= 0 || state.ChunkSize <= 0 {
		return nil, errors.New("需要已声明总大小的分片任务")
	}
	count := int((state.Size-1)/state.ChunkSize + 1)
	sent := make(map[int]bool)
	for _, part := range state.UploadedParts {
		sent[part] = true
	}
	for part := 1; part <= count; part++ {
		if sent[part] {
			continue
		}
		offset := int64(part-1) * state.ChunkSize
		size := min(state.ChunkSize, state.Size-offset)
		body := io.NewSectionReader(src, offset, size)
		if err := store.UploadPart(ctx, id, part, body, size); err != nil {
			return nil, err
		}
	}
	check, err := store.GetUpload(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(check.UploadedParts) != count || check.CommittedBytes != state.Size {
		return nil, errors.New("分片数量或总大小不符")
	}
	for i, part := range check.UploadedParts {
		if part != i+1 {
			return nil, errors.New("分片序号不连续")
		}
	}
	return store.FinishUpload(ctx, id)
}
```

`GetUpload` 在 OSS 上查询的是未合并分片，不要轮询 `Done` 等待成功。以 `FinishUpload` 的结果和最终对象校验为准。临时失败可保留 ID 续传。确认放弃时使用有效的上下文调用 `CancelUpload(ctx, id) error`，清理未完成会话。

## 查询、访问、复制和删除

[文件预览服务](../../../../sinking-admin/server/app/service/storage/preview.go)校验文件状态后统一调用 `store.Preview(key)`。OSS 返回 `URL`，本地存储返回 `File` 和 `LastModified`。[预览控制器](../../../../sinking-admin/server/app/http/controller/storage/file/preview.go)收到文件流时使用原始文件名和修改时间响应请求，读取后关闭文件流。收到公开地址时返回 HTTP 302。预览缓存只保存公开地址。

| 接口 | 返回与注意事项 |
| --- | --- |
| `Stat(ctx, key)` / `Exists(ctx, key)` | 返回 `(*ObjectInfo, error)` / `(bool, error)`。先判断错误再判断是否存在 |
| `List(ctx, ListRequest{Prefix: "reports", Limit: 100})` | 返回 `(*ListResult, error)`。按前缀匹配，`Limit<=0` 默认 100。读取 `Objects`，`HasMore` 为真时将 `NextMarker` 原样放进下一次请求的 `Marker`。需要详细元数据请再调 `Stat` |
| `UploadObjectKey(uploadID)` | 校验上传任务 ID 并读取逻辑键，无需查询分片列表。Admin 据此核对场景、文件哈希和扩展名 |
| `Preview(key)` | 返回 `(*Preview, error)`。当 `File` 非空时，调用方负责关闭这个支持定位的文件流 |
| `Client.Open(key)` | 仅本地存储可用。返回 `(*os.File, error)`，读取结束后调用 `Close` |
| `PublicURL(key)` | 仅 OSS 可用。返回 `(string, error)`，只构造地址，不检查对象是否存在，不改变访问权限 |
| `SignedURL(ctx, key, expire)` | 仅 OSS 可用。使用 OSS SDK 签名生成临时 GET 链接。`expire` 为 `time.Duration`，非正默认 15 分钟，按整秒传给 SDK |
| `Copy(ctx, src, dst)` / `Move(ctx, src, dst)` | 在同一存储中复制或移动，目标是完整逻辑键，返回 `(*CopyResult, error)`。移动先复制再删源，删源失败会尝试删除目标。使用不同且未占用的目标键，不保证原子性 |
| `Delete(ctx, key)` / `DeleteMany(ctx, keys)` | 返回 `error`。空列表不发请求，OSS 批删每批至多 1,000 个对象，中途失败不回滚前面批次 |

方法会在操作边界检查 `ctx`，不保证能立即中断正在进行的 SDK 请求。普通上传、合并和复制写入后还会查询元数据，返回错误时对象可能已经存在，重试前可用 `Stat` 核对。读取本地文件使用 `Open`，读取 OSS 内容时由业务通过有权访问的链接获取。

源码见 [客户端](../../../../sinking-admin/server/app/util/storage/client.go)、[配置和返回类型](../../../../sinking-admin/server/app/util/storage/types.go)、[公开接口](../../../../sinking-admin/server/app/util/storage/simple.go)、[上传实现](../../../../sinking-admin/server/app/util/storage/upload.go)、[对象操作](../../../../sinking-admin/server/app/util/storage/object.go)、[本地存储](../../../../sinking-admin/server/app/util/storage/local.go)、[本地分片](../../../../sinking-admin/server/app/util/storage/local_upload.go)、[阿里云 OSS](../../../../sinking-admin/server/app/util/storage/aliyun.go)、[路径与分片策略](../../../../sinking-admin/server/app/util/storage/helpers.go)。通用文件操作见 [file](../file/README.md)。
