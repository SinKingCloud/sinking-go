# constant CZDB 文件布局与查询模式

[文档库](../../../../../README.md) · [Sinking-Admin](../../../../README.md) · [工具包索引](../../../README.md) · [源码](../../../../../../sinking-admin/server/app/util/ip/czdb/constant)

从 `server/app/util/ip/czdb/constant` 导入。

[本包](../../../../../../sinking-admin/server/app/util/ip/czdb/constant/constant.go) 提供 CZDB 格式常量。与[应用常量](../../../../../../sinking-admin/server/app/constant)同时使用时，建议给本包起别名 `czconst`。

## 按场景选择常量

- `MEMORY`、`BTREE` 指定 [NewDbSearcher](../README.md) 的查询模式。
- `IPV4`、`IPV6` 是传给 [entity.GetIndexBlockLength](../entity/README.md) 或 `NewIndexBlock` 的数据库类型。查询器根据文件内容自动判断类型。
- `SUPER_PART_LENGTH` 为 17，表示跳过外层头之后，库主体开头固定部分的长度。以下位置相对**库主体**，不能直接从原始文件第 0 字节起算。

| 常量 | 字节偏移 | 对应的 4 字节小端字段 |
| --- | ---: | --- |
| `FILE_SIZE_PTR` | 1 | 库主体长度 |
| `FIRST_INDEX_PTR` | 5 | 首个索引的位置 |
| `HEADER_BLOCK_PTR` | 9 | 头索引区的总大小 |
| `END_INDEX_PTR` | 13 | 最后一个索引的位置 |

## 读取主体头

```go
package example

import (
	"io"

	"server/app/util/ip/czdb/byteUtil"
	czconst "server/app/util/ip/czdb/constant"
)

func FirstIndex(body io.Reader) (int64, error) {
	buf := make([]byte, czconst.SUPER_PART_LENGTH)
	if _, err := io.ReadFull(body, buf); err != nil {
		return 0, err
	}
	return byteUtil.GetIntLong(buf, czconst.FIRST_INDEX_PTR), nil
}
```

上例要求 `body` 已定位至主体开头。原始文件起点与主体起点的换算见 [hyperHeaderDecoder](../hyperHeaderDecoder/README.md)，完整装载顺序见 [DbSearcher.go](../../../../../../sinking-admin/server/app/util/ip/czdb/DbSearcher.go)。
