# hyperHeaderDecoder 读取并校验 CZDB 文件头

[文档库](../../../../../README.md) · [Sinking-Admin](../../../../README.md) · [工具包索引](../../../README.md) · [源码](../../../../../../sinking-admin/server/app/util/ip/czdb/hyperHeaderDecoder)

从 `server/app/util/ip/czdb/hyperHeaderDecoder` 导入。

[Decrypt(reader io.Reader, key string)](../../../../../../sinking-admin/server/app/util/ip/czdb/hyperHeaderDecoder/HyperHeaderDecoder.go) 从当前位置读取 CZDB 外层头，返回 `(*entity.HyperHeaderBlock, error)`。通常由 [NewDbSearcher](../../../../../../sinking-admin/server/app/util/ip/czdb/DbSearcher.go) 自动调用。只有单独检查已有授权库或需要定位主体时，才需要直接使用本包。

## 定位到主体

```go
package example

import (
	"io"

	"server/app/util/ip/czdb/hyperHeaderDecoder"
)

func SeekToBody(file io.ReadSeeker, key string) (int64, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	header, err := hyperHeaderDecoder.Decrypt(file, key)
	if err != nil {
		return 0, err
	}
	return file.Seek(int64(header.GetHeaderSize()), io.SeekStart)
}
```

传入与该数据库匹配的授权字符串。示例返回主体在原文件内的绝对位置。文件的打开与关闭由调用方负责。不要把授权信息写入日志。

## 结果与错误

1. 从文件起点读满 [entity.HeaderSize](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/HyperHeaderBlock.go) 个字节，取版本、客户标识和加密块长度，再读指定长度的块。截断的文件可能返回 `读取头部失败` 或 `读取加密块失败`。
2. 按库的约定解析数据，检查客户标识和有效期。失败时检查授权与文件是否匹配、库是否过期、机器本地日期是否正确。版本字段会被读出，不代表已验证所有格式版本。
3. 成功后使用 `GetHeaderSize()` 定位。它包含固定头、加密块和附加区。`Decrypt` 本身只读完前两部分，因此当前读取位置不一定是主体起点。

该接口只用于项目配套的可信库文件。需要查地址时请返回 [ip.Query](../../README.md)。底层类型说明见 [entity](../entity/README.md)。
