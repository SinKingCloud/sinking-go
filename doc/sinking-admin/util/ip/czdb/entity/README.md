# entity CZDB 头部、索引与地区数据

[文档库](../../../../../README.md) · [Sinking-Admin](../../../../README.md) · [工具包索引](../../../README.md) · [源码](../../../../../../sinking-admin/server/app/util/ip/czdb/entity)

从 `server/app/util/ip/czdb/entity` 导入。

本包定义 CZDB 二进制文件的记录结构。维护 [DbSearcher](../../../../../../sinking-admin/server/app/util/ip/czdb/DbSearcher.go) 时，按所处的读取阶段选择类型。展示给用户的地区字段见 [ip.Info](../../README.md)。

## 从文件头到地区

| 类型 | 构造或获取 | 使用位置 |
| --- | --- | --- |
| [HyperHeaderBlock](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/HyperHeaderBlock.go) | `FromBytes`、[hyperHeaderDecoder.Decrypt](../hyperHeaderDecoder/README.md) | 外层头。读取版本、客户标识、块长度与主体起点 |
| [DecryptedBlock](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/DecryptedBlock.go) | `header.GetDecryptedBlock()` | 配套授权库的元信息，包括有效期及附加区长度 |
| [HeaderBlock](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/HeaderBlock.go) | `NewHeaderBlock(indexStartIp, indexPtr)` | 头索引的一行，指向一段索引记录 |
| [IndexBlock](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/IndexBlock.go) | `NewIndexBlock(startIp, endIp, dataPtr, dataLen, dbType)` | 地址范围及对应数据位置、长度 |
| [DataBlock](../../../../../../sinking-admin/server/app/util/ip/czdb/entity/DataBlock.go) | `NewDataBlock(region, dataPtr)` | 解码地区信息，传入编码后的地区数据 |

## 检查 IPv4 索引布局

```go
package example

import (
	"net"

	"server/app/util/ip/czdb/constant"
	"server/app/util/ip/czdb/entity"
)

func IPv4Index() []byte {
	start := net.ParseIP("192.0.2.0").To4()
	end := net.ParseIP("192.0.2.255").To4()
	block := entity.NewIndexBlock(start, end, 1024, 32, constant.IPV4)
	return block.GetBytes() // 13 字节（4 + 4 + 4 + 1）
}
```

- `HeaderBlock.GetBytes()` 总是产生 `HEADER_LINE_SIZE`（20）个字节，包括 16 字节地址区和 4 字节位置。它和 `IndexBlock.GetBytes()` 的格式不同。
- `GetIndexBlockLength(dbType)` 对 IPv4 返回 13，对 IPv6 返回 37。用 `To4()` 或 `To16()` 获取与库匹配的原始地址字节，不能传 IP 的文本字节。数据长度字段只有 1 字节，位置字段为 4 字节。
- 索引对象以切片保存地址。传入后若还要改写同一缓冲区，先复制需要保留的内容。读取可用 `GetStartIp`、`GetEndIp`、`GetDataPtr`、`GetDataLen`，对应的 `Set…` 可链式调用。

## 易混淆的接口

`HeaderSize` 是固定前缀长度 12。`FromBytes` 和 `HyperHeaderBlock.ToBytes` 只处理这个前缀，既不验证授权也不填充 `DecryptedBlock`。只有获得校验完成的头对象后才能调用 `GetHeaderSize()`。`DecryptedBlock` 的 `ToBytes`、`Encrypt`、`ToEncryptedBytes` 与包级 `Decrypt` 供原格式读写配套使用。读取完整文件优先使用上层解码器。

`DataBlock.GetRegion(geoMapData, columnSelection)` 使用同一个库的地理映射和列选择标志解析 MessagePack，返回拼好的字符串。解码失败时可能返回字符串 `"null"`，调用方需显式判断。只将来自匹配数据库的合法位置与长度交给它。
