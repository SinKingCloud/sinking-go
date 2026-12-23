# ip 离线查询 IP 归属地

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/ip)

从 `server/app/util/ip` 导入。

业务层只需要调用 [ip.Query](../../../../sinking-admin/server/app/util/ip/ip.go)。包内按地址类型选择 IPv4 或 IPv6 数据库，在本机内存中查找，无需连接 MySQL 或 Redis。项目实例见 [管理员操作日志](../../../../sinking-admin/server/app/service/admin/log.go)。

## 查询并拼接展示文字

```go
package example

import (
	"strings"

	"server/app/util/ip"
)

func Location(addr string) (string, error) {
	info, err := ip.Query(addr)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, 4)
	for _, part := range []string{info.Country, info.Province, info.City, info.Districts} {
		if part != "" && part != "null" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " "), nil
}
```

`Query(addr string) (*Info, error)` 接受能被 `net.ParseIP` 解析的单个地址。若拿到的是 `RemoteAddr`，先用 `net.SplitHostPort` 提取主机部分。域名、CIDR、多个代理地址组成的字符串不能直接传入。

| Go 字段 | JSON | 取值 |
| --- | --- | --- |
| `IP` | `ip` | 原始输入地址 |
| `Country`、`Province` | `country`、`province` | 国家或地区、省级地区 |
| `City`、`Districts` | `city`、`districts` | 城市、区县 |
| `Isp` | `isp` | 运营商 |

包内按最后一个制表符分出运营商，再按 `–` 切分地区。数据源不保证每一级都有值。地理信息适合作为展示补充，不代表用户的实际位置。日志场景可保留原 IP，查询失败时将地区留空。

## 初始化、更新与排查

1. 首次传入合法地址时，[Query](../../../../sinking-admin/server/app/util/ip/ip.go) 通过 `sync.OnceFunc` 加载两套库。运行时文件位于 [constant.TempPath](../../../../sinking-admin/server/app/constant/path.go) 下的 `ip` 目录，即工作目录中的 `./runtime/temp/ip/ipv4` 和 `./runtime/temp/ip/ipv6`。
2. 仅当文件不存在时，才从 [czdb.Ip](../../../../sinking-admin/server/app/util/ip/czdb/embed.go) 内嵌的 `data/ipv4`、`data/ipv6` 复制。随后分别创建 `MEMORY` 查询器，后续请求复用。业务层没有 `ip.Close()`，也不需要每次创建查询器。
3. 已有副本会被复用。更新内嵌数据后，先停用该工作目录的实例，备份并移走旧副本，再启动新版本。首次查询会重新生成文件。初始化失败后同一进程不会重试，修复路径或文件后需重启。

| 返回错误 | 先检查 |
| --- | --- |
| `ip格式不正确` | 是否带端口、空格或代理地址列表 |
| `ipv4数据库初始化失败` / `ipv6数据库初始化失败` | 工作目录、写权限、文件是否完整、授权和有效期。两套库独立初始化 |
| `未查询到数据` | 地址格式有效，但底层返回空文本 |
| 其他错误 | 由查询器原样返回。先判断 `err`，不要对空的 `info` 取字段 |

初始化时没有向调用者返回底层错误。需要单独诊断数据库文件时，使用 [czdb 查询器](czdb/README.md) 检查构造错误。更多工具见 [util 索引](../README.md)。
