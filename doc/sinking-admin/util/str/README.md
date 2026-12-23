# str 字符串、字节流、日期与业务编号

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/str)

从 `server/app/util/str` 导入。处理文本用 `NewStringTool(text)`，生成随机数字可用 `NewStrTool()`。JSON、字节流、时间和编号各有独立入口。生成数值型业务 ID 前需要初始化 [Redis](../redis/README.md)。

## 文本与 JSON

| 调用 | 结果与约束 |
| --- | --- |
| `GetBetween(start, end) string` | 截取标记之间的内容，并改写工具中保存的字符串。缺少起始标记时仍会跳过开头的 `len(start)` 个字节，缺少结束标记时截到末尾。标记重叠或输入过短可能触发 panic。 |
| `Show(left, right, replacement) string` | 按 rune 保留首尾，中间最多重复 4 次替换文本。单侧超长返回空串，负数可能触发 panic，首尾重叠会重复拼接。用法见 [个人信息展示](../../../../sinking-admin/server/app/http/controller/person/info.go)。 |
| `ToMap() map[string]string` | 将当前文本解析成字符串键值对。格式错误或值类型不匹配返回 nil。 |
| `NewStrTool().HostPorts(hosts []string, port string) []string` | 按顺序去除地址两端空白，跳过空地址，给缺少端口的节点补上公共端口。[MySQL 和 Redis](../../operations.md#mysql-和-redis-节点配置) 共用这套解析规则。 |
| `NewJsonTool(data).ToString()` | 用 `json.Marshal` 编码，失败返回空串。需要错误详情时直接使用标准库。 |
| `ConvertToString(srcCode, tagCode)` | 通过 mahonia 处理编码，不返回错误。先确认支持两种编码并检查转换结果。 |
| `ToDevice() (name, dtype string)` | 从 User-Agent 估计设备名和 `Mobile`、`Tablet`、`Desktop`、`Bot` 等分类，无法识别时均为 `Unknown`。 |

```go
package example

import (
	"encoding/json"
	"fmt"
	"time"

	"server/app/util/str"
)

func Display() {
	fmt.Println(str.NewStringTool("<id>42</id>").GetBetween("<id>", "</id>")) // 42
	fmt.Println(str.NewStringTool("abcdefghij").Show(2, 2, "*"))              // ab****ij
	raw := str.NewJsonTool(map[string]string{"state": "ready"}).ToString()
	fmt.Println(str.NewStringTool(raw).ToMap()["state"]) // ready
	nodes := str.NewStrTool().HostPorts([]string{"db-1", "", "db-2:3307"}, "3306")
	fmt.Println(nodes) // [db-1:3306 db-2:3307]
}

func MonthRange(now time.Time) (start, end time.Time) {
	start = str.NewTimeTool().GetFirstDateOfMonth(now)
	return start, start.AddDate(0, 1, 0)
}

func EncodeTime(t time.Time) ([]byte, error) {
	dt := str.DateTime(t.Local())
	return json.Marshal(&dt)
}
```

## 字节流、摘要与密码

- `NewStringTool(text).Md5()` 返回 32 位小写十六进制文本，`Md5(true)` 取其中的 `[8:24]` 共 16 位字符。
- `NewByteTool(reader).Md5() (string, error)` 从 `io.Reader` 当前位置读取到结束，返回完整摘要。传入 nil 或读取失败会报错。方法不会关闭或重置流，后续仍需使用内容时可像 [上传服务](../../../../sinking-admin/server/app/service/storage/upload.go) 那样另建 reader。
- `NewStringTool(plain).GetPassword()` 用 bcrypt 默认成本生成密码哈希，出错返回空串。验证时使用 `NewStringTool(savedHash).CheckPassword(plain)`，**接收者保存的是已有哈希**。密码不匹配或哈希格式错误均返回 false，参考 [用户登录](../../../../sinking-admin/server/app/service/user/login.go)。

### 已有 AES 数据格式

两组方法都接收长度为 16、24 或 32 **字节**的密钥字符串，输入文本放在 `NewStringTool(input)` 中。两种格式不能混用，均不提供消息认证。

| 方法 | 输入与输出 |
| --- | --- |
| `AesCbcEncrypt(key)` / `AesCbcDecrypt(key)` | 明文长度必须为 16 字节的整数倍，不自动填充。随机 IV 与密文拼接后编码为十六进制文本，末尾带换行。部分错误仅返回空串。 |
| `AesEncrypt(key)` / `AesDecrypt(key)` | 使用 PKCS#7 填充和 Base64 文本，IV 取密钥前 16 字节。非法密钥、密文或填充可能触发 panic。 |

## 日期、数据库与 JSON

`str.DateTime` 底层是 `time.Time`，输出格式为 `2006-01-02 15:04:05`，不带时区和小数秒。`MarshalJSON` 和 `String` 是指针接收者，单独编码时像示例一样传入 `&dt`。

- 时间零值在 JSON 中写为 `null`，在数据库中写为 `NULL`。`String()` 仅在指针为 nil 时返回空串。
- `UnmarshalJSON` 处理上述文本和 `null`，`Scan` 接受 `nil`、`time.Time`、`string`、`[]byte`。空值会清零，文本按 `time.Local` 解析，驱动传入的 `time.Time` 直接保留。
- `NewTimeTool()` 的 `GetZeroTime(d)`、`GetFirstDateOfMonth(d)`、`GetLastDateOfMonth(d)` 分别返回当天、月首和月末当天的零点，保留原时区。查询整月使用示例中的左闭右开区间，避免漏掉月末最后一天。

## 业务编号

[bootstrap.LoadCache](../../../../sinking-admin/server/bootstrap/cache.go) 调用 `InitSnowWorker(client)`，用共享 Redis 客户端预先申请号段。服务中调用 `id, err := str.GetSnowWorkIns().TryGetId()` 并处理错误，参考 [站内信编号](../../../../sinking-admin/server/app/service/user/message.go)。`GetId()` 在分配失败时会触发 panic。

- 所有节点共用 Redis 键 `sinking-admin:snowflake`。脚本根据 Redis 毫秒时间与已分配的最大值申请 128 个连续编号，编号上限为 `2^53 - 1`。不要删除或回退这个键。
- 号段用完或申请后达到 1 毫秒会重新分配，未用编号可能跳过。分配出错时不在本地补号，1 秒内的再次调用会返回已记录的错误。
- `GetSnowWorkIns().GetUuid()` 独立生成 16 个随机字节，按 `6-4-4-6-12` 分组输出十六进制文本，无需 Redis。这是项目的字符串标识格式，用法见 [请求 ID](../../../../sinking-admin/server/app/util/context/request.go)。

## 随机文本与区号

- `NewStrTool().GenValidateCode(width)` 返回指定位数的数字文本，允许前导 0，非正长度返回空串。`RandInt64(min, max)` 在两端都非零且 `min < max` 时取 `[min, max)`，否则直接返回 `max`。两者使用 `math/rand`。
- `NewNickTool().GetRand()` 返回随机昵称，不保证唯一。单个生成器不宜并发共享。简短风格按字节截取中文，保存前应检查 `utf8.ValidString`，无效时使用备用昵称。
- `str.Area.Get()` 返回含 `area_en`、`area_cn`、`code` 的切片。`str.Area.CheckIn("86")` 按区号字符串精确匹配，不自动去掉 `+`，不校验完整手机号。

源码见 [文本](../../../../sinking-admin/server/app/util/str/str.go)、[JSON](../../../../sinking-admin/server/app/util/str/json.go)、[字节流](../../../../sinking-admin/server/app/util/str/byte.go)、[日期类型](../../../../sinking-admin/server/app/util/str/date_time.go)、[时间计算](../../../../sinking-admin/server/app/util/str/time.go)、[编号](../../../../sinking-admin/server/app/util/str/snow_flake.go)、[昵称](../../../../sinking-admin/server/app/util/str/nick_name.go) 和 [区号](../../../../sinking-admin/server/app/util/str/area.go)。
