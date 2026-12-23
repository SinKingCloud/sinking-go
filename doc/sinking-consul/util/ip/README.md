# ip 本机地址选择与 IP 格式转换

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/ip)

从 `server/app/util/ip` 导入。集群节点需要向其他实例公布自己的地址时，先看[集群服务的 GetLocalAddr](../../../../sinking-consul/server/app/service/cluster/business.go)。它优先使用 [cluster.local](../../../../sinking-consul/server/app/constant/setting.go)，未配置时才调用 `ip.GetLocalIP()`，拼上服务端口。启用本地缓存时，结果[保留 10 分钟](../../../../sinking-consul/server/app/constant/cache.go)。

## 选择本机地址

| 方法 | 返回值与行为 |
| --- | --- |
| `GetLocalIP() string` | 最多等待 5 秒，返回一个 IPv4 地址。超时或找不到时返回 `127.0.0.1` |
| `GetAllLocalIPs() ([]string, error)` | 枚举已启用的非回环网卡，收集 IPv4 和 IPv6 地址 |
| `GetLocalIPv4s()`、`GetLocalIPv6s()` | 对上述结果按地址类型筛选。没有对应地址时返回错误 |

`GetLocalIP` 先通过 UDP 连接的本地地址推断出口网卡，再尝试枚举网卡，最后尝试另一条 UDP 路由。结果可能是容器地址或局域网地址。在多网卡、容器或跨主机部署中，建议显式配置其他节点可达的 `cluster.local`，例如 `10.0.0.8:5678`。

以下函数返回可供选择的地址。用 `net.JoinHostPort` 拼接端口可正确处理 IPv6 的方括号。

```go
package example

import (
	"net"
	"strconv"

	"server/app/util/ip"
)

func Candidates(port int) ([]string, error) {
	ips, err := ip.GetAllLocalIPs()
	if err != nil {
		return nil, err
	}
	addrs := make([]string, 0, len(ips))
	for _, addr := range ips {
		addrs = append(addrs, net.JoinHostPort(addr, strconv.Itoa(port)))
	}
	return addrs, nil
}
```

## 判断地址类型

[地址判断方法](../../../../sinking-consul/server/app/util/ip/ip.go) 接受单个 IP 字符串。若输入带端口，先用 `net.SplitHostPort` 拆分。`IsValidIP` 调用 `net.ParseIP`，域名和 CIDR 会返回 `false`。

- `IsValidIPv4` 和 `IsValidIPv6` 用字符串中有无冒号区分合法地址。IPv4 映射地址 `::ffff:192.0.2.1` 在这里归为 IPv6。
- `IsLoopBack` 调用 `net.IP.IsLoopback`，可识别 `127.0.0.1` 和 `::1`。
- `IsPrivateIP` 检查 IPv4 的三个私网段。对原生 IPv6 只匹配小写文本前缀 `fe80:` 和 `fc00:`，未覆盖全部本地地址。
- `IsPublicIP` 要求地址有效，并排除上面识别的私网地址和回环地址。该判断不能证明地址可从公网访问。

## IPv4 与整数互转

`ToInt` 按网络字节序生成 `uint32`，首个字节占最高 8 位。无效输入或无法转成 IPv4 时返回错误。`ToIP` 将整数还原为点分十进制。

```go
package example

import "server/app/util/ip"

func NormalizeIPv4(addr string) (string, error) {
	value, err := ip.ToInt(addr)
	if err != nil {
		return "", err
	}
	return ip.ToIP(value), nil
}
```
