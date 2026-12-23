# czdb 加载和查询本地 IP 数据库

[文档库](../../../../README.md) · [Sinking-Admin](../../../README.md) · [工具包索引](../../README.md) · [源码](../../../../../sinking-admin/server/app/util/ip/czdb)

从 `server/app/util/ip/czdb` 导入。

需要指定数据库文件、检查装载错误或获取原始地区字符串时，使用 [DbSearcher](../../../../../sinking-admin/server/app/util/ip/czdb/DbSearcher.go)。只想在日志中补充省份、城市和运营商时，直接用 [ip.Query](../README.md)，它已经处理了数据库选择和复用。

## 打开一次，查询多次

`NewDbSearcher(dbFile, queryType, key string) (*DbSearcher, error)` 接收真实文件路径、模式和与文件匹配的授权参数。`Ip` 是 [embed.FS](../../../../../sinking-admin/server/app/util/ip/czdb/embed.go)，可用 `Ip.Open("data/ipv4")` 读取内嵌数据，构造查询器前需将数据写入磁盘。

```go
package example

import (
	"fmt"
	"net"

	"server/app/util/ip/czdb"
	"server/app/util/ip/czdb/constant"
)

func LookupIPv4(path, key string, addrs []string) ([]string, error) {
	db, err := czdb.NewDbSearcher(path, constant.MEMORY, key)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	regions := make([]string, 0, len(addrs))
	for _, addr := range addrs {
		if net.ParseIP(addr).To4() == nil {
			return nil, fmt.Errorf("需要 IPv4 地址：%s", addr)
		}
		region, err := db.Search(addr)
		if err != nil {
			return nil, err
		}
		regions = append(regions, region)
	}
	return regions, nil
}
```

示例的 `path` 应指向 IPv4 文件。查询器从文件头判断库类型，**不会自行切换文件**。调用方负责让地址族与库一致。`Search` 查询未命中返回 `"", nil`，业务层 `ip.Query` 则把空结果转为错误。返回字符串中可能包含制表符，数据块解码失败时也可能是字面值 `"null"`。

## 选择模式和释放资源

| 模式 | 初始化和读取方式 | 使用建议 |
| --- | --- | --- |
| `constant.MEMORY` | 读入数据和索引后关闭底层文件，查询在内存中完成 | 与项目默认一致。同一份库可复用，注意常驻内存 |
| `constant.BTREE` | 加载头部索引，查询时移动文件指针并读取对应块 | 降低整库常驻开销。同一实例需要串行访问，勿交错执行定位、读取 |

`Search` 只分派以上两种模式。不能使用 `BINARY` 或小写模式，未知模式可能在查询时才返回 `unsupported query type`。自建实例由创建方在所有查询完成后调用 `Close()`，不要边查边关。构造时可能因文件打开、头部校验或索引读取失败返回错误。

## 底层读取

[RandomAccessFile](../../../../../sinking-admin/server/app/util/ip/czdb/Cz88RandomAccessFile.go) 以只读方式打开文件。`NewRandomAccessFile(name, offset)` 保存基准偏移，首次读取前要先用 `Seek1(0)` 定位。`Seek1(n)` 返回实际文件位置，`Length()` 返回文件总长减去基准偏移，`ReadFully(buf)` 从当前位置读取满整个切片。

`ReadFullyAt(buf, off, length)` 的 `off` 表示**目标切片内的偏移**。文件位置由 `Seek1` 设置。内部对 `buf[off:]` 调用 `io.ReadAtLeast` 并要求实际读取量恰好是 `length`。读取定长字段时优先用 `Seek1` 配合 `ReadFully`。自己打开的文件由调用方关闭。

| 维护内容 | 对应包 |
| --- | --- |
| 库类型、查找模式、头部位置 | [constant](constant/README.md) |
| 小端整数读写 | [byteUtil](byteUtil/README.md) |
| 头部校验及数据区起点 | [hyperHeaderDecoder](hyperHeaderDecoder/README.md) |
| 头块、索引块和地区数据块 | [entity](entity/README.md) |
| 既有格式的编码兼容 | [aesECB](aesECB/README.md) |
