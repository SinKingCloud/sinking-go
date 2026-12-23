# byteUtil CZDB 小端整数读写

[文档库](../../../../../README.md) · [Sinking-Admin](../../../../README.md) · [工具包索引](../../../README.md) · [源码](../../../../../../sinking-admin/server/app/util/ip/czdb/byteUtil)

从 `server/app/util/ip/czdb/byteUtil` 导入。

[ByteUtil.go](../../../../../../sinking-admin/server/app/util/ip/czdb/byteUtil/ByteUtil.go) 操作已有的字节切片。偏移从 0 开始，以字节计。低位字节排在前面。`IntLong` 名字中的 `Long` 不表示占 8 字节，文件中的字段仍为 4 字节。

| 操作 | 字段宽度 | 结果 |
| --- | ---: | --- |
| `Write(b, offset, v, bytes)` | 调用方指定 | 将 `int64` 的低位逐字节写进 `b` |
| `WriteIntLong(b, offset, v)` | 4 | 原地写入，无返回值 |
| `GetIntLong(b, offset)` | 4 | 返回 `int64`，不做符号扩展 |
| `GetInt3` / `GetInt2` / `GetInt1` | 3 / 2 / 1 | 接收切片与偏移，返回 `int` |

## 读写索引尾部

[索引块](../entity/README.md) 的尾部由 4 字节数据位置和 1 字节长度组成。以下示例只处理这 5 个字节。

```go
package example

import "server/app/util/ip/czdb/byteUtil"

func IndexTail() (int64, int) {
	buf := make([]byte, 5)
	byteUtil.WriteIntLong(buf, 0, 0x12345678)
	byteUtil.Write(buf, 4, 25, 1)
	// buf: 78 56 34 12 19（十六进制）
	return byteUtil.GetIntLong(buf, 0), byteUtil.GetInt1(buf, 4)
}
```

写入不会扩容，也不会报告数值被截断。调用前确认数值能放进目标宽度，并检查 `offset >= 0`、`width > 0` 和 `offset <= len(b)-width`。读取文件时，先检查是否读满再取字段。越界会 panic，不会返回 `error`。字段位置参见 [constant](../constant/README.md)。
