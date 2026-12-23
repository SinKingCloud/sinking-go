# pay 支付宝与易支付网关

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/pay)

从 `server/app/util/pay` 导入。`pay.Interface` 统一支付链接、回调解析与验签、回执和查单。订单创建、选择渠道、余额支付、到账确认和发货不在本包内。实际入口见 [渠道服务](../../../../sinking-admin/server/app/service/pay/gateway.go)。

## 选择并初始化网关

| 构造方法 | 配置与行为 |
| --- | --- |
| `NewAlipayGateway(appId, privateKey, aliPayPublicKey)` | 应用 ID、应用私钥文本（PKCS1 或 PKCS8）、支付宝公钥（用于回调验签）。返回 `(*AlipayGateway, error)`。当前 SDK 初始化使用正式环境，关闭调试输出 |
| `NewEpayGateway(pid, key, apiUrl)` | 商户 ID、商户密钥和服务根地址，三项不可为空。返回 `(*EpayGateway, error)`。自动补齐末尾 `/` 并追加 `submit.php` 或 `api.php`，不要把脚本名传给构造方法 |

配置由业务从已启用的渠道读取，两个网关均无 `Close`。不要记录私钥、密钥、完整支付链接或原始回调。示例用 `pay.Interface` 注入网关。本地测试可提供替身，无需创建真实商户客户端。

## 生成支付链接

`Submit(order *pay.Order) (string, error)` 要求订单非空且 `Id > 0`。[提交控制器](../../../../sinking-admin/server/app/http/controller/pay/submit.go) 接收订单 ID。[支付服务](../../../../sinking-admin/server/app/service/pay/gateway.go) 查询订单，检查支付状态与有效期，再按通道构造支付参数。金额和名称取自服务端订单。

```go
package example

import (
	"errors"

	"server/app/util/pay"
)

func PaymentLink(gateway pay.Interface, orderID, amountFen int64) (string, error) {
	if orderID <= 0 || amountFen <= 0 {
		return "", errors.New("需要有效的待付款订单")
	}
	return gateway.Submit(&pay.Order{
		Id:        orderID,
		Name:      "存储空间",
		Money:     float64(amountFen) / 100,
		NotifyUrl: "https://api.example.invalid/callback/pay/1/notify",
		ReturnUrl: "https://api.example.invalid/callback/pay/1/return",
		PayType:   "alipay",
	})
}
```

- `Id` 为系统订单号，映射为 `out_trade_no`。`Money` 单位是**元**，类型为 `float64`，两个网关都会按两位小数格式化。示例在调用边界将分换算为元。业务记账和核对请使用统一精度。
- `NotifyUrl` 用于异步通知，`ReturnUrl` 用于浏览器同步返回。[支付服务](../../../../sinking-admin/server/app/service/pay/gateway.go) 使用网站 API 地址和支付通道 ID 生成这两个 URL。示例中的 1 是通道 ID，订单号由 `Id` 指定。链接生成成功或浏览器回跳不代表已付款。
- 支付宝走电脑网站支付，使用 `Name` 作为商品标题，不读取 `PayType`。易支付用 `PayType` 作为 `type`，例如项目的 `alipay`、`wxpay`，并在本地生成带签名的跳转链接。

## 解析通知和返回回执

`ParseCallback(req)` 接收原始 `*http.Request`。支付宝使用 SDK 解析并验签。易支付的 GET 读取查询参数，其他方法读取 `PostForm`，同名参数只取第一个值。不要在传入前丢弃请求体。解析或验签失败返回错误。解析成功仍需检查 `CallbackData.Status`。

```go
package example

import (
	"net/http"

	"server/app/util/pay"
)

// confirm 从业务库核对订单、商户/渠道、金额及交易号，幂等完成入账。
// 已成功处理过的同一通知应返回 nil。
func Notify(gateway pay.Interface, req *http.Request,
	confirm func(*pay.CallbackData) error) (int, http.Header, string) {
	data, err := gateway.ParseCallback(req)
	if err != nil || data == nil || !data.Status || data.TradeNo == "" {
		return gateway.FailResponse()
	}
	if err := confirm(data); err != nil {
		return gateway.FailResponse()
	}
	return gateway.SuccessResponse()
}
```

`CallbackData` 包含系统订单号 `Id`、第三方交易号 `TradeNo`、金额 `Money`、是否成功 `Status` 和原始支付时间字符串 `PayTime`。渠道和商户上下文要从服务端渠道配置与原始通知补齐。两个网关回调都仅把 `TRADE_SUCCESS` 视为成功。支付宝金额解析失败报错，易支付解析失败会得到 0，不能仅凭验签通过就入账。

`SuccessResponse()` 和 `FailResponse()` 都返回 HTTP 200、`text/plain; charset=utf-8` 响应头和正文，正文分别为 `success` 和 `fail`。处理异步通知时原样写回，不包装业务 JSON。项目的同步返回页和异步回执分支见 [回调控制器](../../../../sinking-admin/server/app/http/controller/callback/pay.go)。

## 主动查单

`QueryOrder(orderId int64) (*OrderStatus, error)` 接收正的**系统订单号**。先检查错误，再读取 `Status`、`TradeNo` 和 `Money`，与本地订单核对。查询本身不更新订单。

- 支付宝查询将 `TRADE_SUCCESS` 和 `TRADE_FINISHED` 都视为成功，与回调判定略有不同。查询金额转换错误未单独返回。
- 易支付读取 JSON 数值型 `status == 1` 和数值型 `money`。字符串形式不会自动转换。当前使用默认 HTTP 客户端，查询 URL 中含商户密钥，应使用可信 HTTPS 地址并对访问日志脱敏。
- 接口没有接收调用方 `context.Context` 的参数，不保证随上游请求取消。需在业务层规划超时和对账策略。

源码见 [接口和数据类型](../../../../sinking-admin/server/app/util/pay/gateway.go)、[支付宝](../../../../sinking-admin/server/app/util/pay/alipay.go)、[易支付](../../../../sinking-admin/server/app/util/pay/epay.go)。字符串与时间处理见 [str](../str/README.md)。
