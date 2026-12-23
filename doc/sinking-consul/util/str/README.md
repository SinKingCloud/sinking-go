# str 字符串、字节、日期与业务编号

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/str)

从 `server/app/util/str` 导入。`str.NewStringTool()` 无需参数，返回无状态的工具对象。每次调用方法时传入要处理的文本。字节切片、时间和编号各有独立入口，均可在服务启动前使用。

## 文本与 JSON

| 调用 | 结果与约束 |
| --- | --- |
| `GetBetween(text, start, end) string` | 取第一对标记之间的文本。缺少起始标记返回空串，找到起始标记但缺少结束标记时截到末尾。 |
| `Mask(text, left, right, mask) (string, error)` | 按 rune 保留首尾，其余每个字符替换一次。保留数为负或总和超过文本长度时返回错误。 |
| `ConvertEncoding(text, src, dst) (string, error)` | 源编码和目标编码可选 `utf-8`、`utf8`、`gbk`，名称使用小写。 |
| `ToJSON(data) (string, error)` | 编码为 JSON 字符串并保留错误。仅需要字符串时也可用 `str.NewJsonTool(data).ToString()`，失败返回空串。 |
| `FromJSON(text, dest) error` | 反序列化到指定对象，`dest` 传入非 nil 的指针。 |
| `ToNumber(text, max) uint64` | 只处理起始字节偏移小于 32 的字符。传 0 返回完整哈希，通常传正数得到 `[0, max]` 的结果。值可能重复，避免传入会使 `max + 1` 溢出的最大值。 |

```go
package example

import (
	"time"

	"server/app/util/str"
)

type Contact struct {
	Phone string `json:"phone"`
}

func MaskContact(raw string) (string, error) {
	tool := str.NewStringTool()
	var data Contact
	if err := tool.FromJSON(raw, &data); err != nil {
		return "", err
	}
	phone, err := tool.Mask(data.Phone, 3, 4, "*")
	if err != nil {
		return "", err
	}
	data.Phone = phone
	return tool.ToJSON(data)
}

func MonthRange(now time.Time) (start, end time.Time) {
	start = str.NewTimeTool().GetFirstDateOfMonth(now)
	return start, start.AddDate(0, 1, 0)
}
```

例如将 `{"phone":"13812345678"}` 传给 `MaskContact`，返回 `{"phone":"138****5678"}`。

## 字节、摘要与密码

- `str.NewStringTool().Md5(text)` 和 `str.NetByteTool(data).Md5()` 都返回 32 位小写十六进制文本。字节工具的构造函数名为 **`NetByteTool`**，参数是 `[]byte`，计算时读取原切片。用法见 [配置内容摘要](../../../../sinking-consul/server/app/service/config/update.go)。
- `BcryptHash(password) (string, error)` 用 bcrypt 默认成本生成密码哈希。`BcryptVerify(password, hash) (bool, error)` 先传明文，再传已有哈希。密码不匹配返回 `false, nil`，哈希格式错误会返回错误，调用时先检查 err。参考 [登录服务](../../../../sinking-consul/server/app/service/auth/login.go)。
- `AesCBCEncrypt(plaintext, key)` 和 `AesCBCDecrypt(ciphertextBase64, key)` 均返回 `(string, error)`。密钥长度为 16、24 或 32 字节。已有格式用 PKCS#7 填充，将随机 IV 和密文拼接后做 Base64 编码。这种格式不提供消息认证，密文长度异常可能引发 panic。

## 日期、数据库与 JSON

`str.DateTime` 底层是 `time.Time`。用 `dt := str.DateTime(t.Local())` 转换，再用 `time.Time(dt)` 取回。JSON、数据库写入和 `String()` 使用 `2006-01-02 15:04:05`，不带时区和小数秒。

- 时间零值写成 `0001-01-01 00:00:00`。`UnmarshalJSON` 收到 `null` 时保留原值，复用对象时应留意旧值。`Scan(nil)` 会清零。
- `Scan` 也接受 `string`、`[]byte` 和 `time.Time`。文本按 `time.Local` 解析，驱动返回的 `time.Time` 先按秒格式化，再将相同的年月日时分秒按本地时间解析。节点更新字段另用 [NodeTime](../../../../sinking-consul/server/app/model/node.go) 保留微秒。
- `NewTimeTool()` 的 `GetZeroTime(d)`、`GetFirstDateOfMonth(d)`、`GetLastDateOfMonth(d)` 分别返回当天、月首和月末当天的零点，保留原时区。查询整月使用示例中的左闭右开区间，避免漏掉月末最后一天。

## 业务编号

- `GetSnowWorkIns().GetId()` 返回 `int64`。默认实例在首次调用时创建，节点号固定为 1。首次初始化未加锁，建议在启动并发任务前创建好要复用的实例。
- `NewSnowWorker(workerID) (*Worker, error)` 接收 `0..1023` 之间的节点号。多进程需要各自分配不同节点号。同一个 `Worker` 通过互斥锁生成编号，使用本机毫秒时间、10 位节点号和 12 位序列号。时钟回拨或不同实例重用节点号都可能造成重复。
- `GetUuid()` 对数值 ID 的十进制文本计算 MD5，按 `6-4-4-6-12` 分组输出。它沿用项目的字符串标识格式，见 [请求 ID](../../../../sinking-consul/server/app/util/context/request.go)。

## 随机文本与区号

- `GenValidateCode(width) (string, error)` 使用数字 1 至 9，长度非正时返回错误。`RandInt64(min, max) (int64, error)` 取 `[min, max)` 区间内的整数，`min >= max` 时返回错误。两者使用 `math/rand`。
- `str.NewNickTool().GetRand()` 从姓氏和名字列表中组合中文昵称，不保证唯一。
- `str.Area.Get()` 返回含 `area_en`、`area_cn`、`code` 的切片。`str.Area.CheckIn("86")` 按区号字符串精确匹配，不自动去掉 `+`，不校验完整手机号。

源码见 [文本](../../../../sinking-consul/server/app/util/str/str.go)、[JSON](../../../../sinking-consul/server/app/util/str/json.go)、[字节](../../../../sinking-consul/server/app/util/str/byte.go)、[日期类型](../../../../sinking-consul/server/app/util/str/date_time.go)、[时间计算](../../../../sinking-consul/server/app/util/str/time.go)、[编号](../../../../sinking-consul/server/app/util/str/snow_flake.go)、[昵称](../../../../sinking-consul/server/app/util/str/nick_name.go) 和 [区号](../../../../sinking-consul/server/app/util/str/area.go)。
