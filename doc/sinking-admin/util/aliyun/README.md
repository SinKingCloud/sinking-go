# aliyun 短信、邮件、企业核验和人脸认证

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/aliyun)

从 `server/app/util/aliyun` 导入。`aliyun.New(accessKeyId, accessKeySecret)` 返回 `(*Aliyun, error)`，包含共用凭据的 `Sms`、`Mail`、`Company`、`Face` 四个客户端。上传 OSS 对象和生成访问链接使用 [storage](../storage/README.md)。

## 初始化和配置来源

`New` 会去掉凭据首尾空白，任一为空都返回错误。它只构造凭据和包装对象，不能证明权限、模板或认证场景可用。已有 `github.com/aliyun/credentials-go/credentials.Credential` 时，也可以用 `NewSms`、`NewMail`、`NewCompany`、`NewFace` 分别创建。无需手动关闭。

本包不主动读取配置。服务通过 [系统配置键](../../../../sinking-admin/server/app/constant/setting.go) 获取 `ali` 分组，调用前应检查所需字段，切勿将凭据和用户资料写入日志。

| 配置项 | 传入位置 |
| --- | --- |
| `ali.key`、`ali.secret` | `aliyun.New` 的 AccessKey ID 和 Secret |
| `ali.sms.sign`、`ali.sms.template`、`ali.sms.var` | 短信签名、模板编号和模板内变量名 |
| `ali.mail.account` | 已配置的发件人地址。[邮件业务](../../../../sinking-admin/server/app/service/verify/mail.go) 另取 `WebName` 作为昵称 |
| `ali.face.scene` | 解析成正 `int64`，发起认证与查询使用同一场景 |
| `ali.face.domain` | 实名业务使用的资料存储域名，不传给 `Face.Init` 或 `Face.Query` |

## 短信和邮件

`Sms.Send(phone, signName, templateCode, templateParam) bool` 的最后一个参数是 JSON 字符串，变量名必须对应模板。下面的函数由调用方传入服务端配置和待发送的验证码。调用 `Send` 会发出真实请求，单元测试请替换发送依赖。

```go
package example

import (
	"encoding/json"
	"errors"

	"server/app/constant"
	"server/app/util/aliyun"
)

func SendCode(cfg map[string]string, phone, code string) error {
	client, err := aliyun.New(cfg[constant.AliKey], cfg[constant.AliSecret])
	if err != nil {
		return err
	}
	field := cfg[constant.AliSmsVar]
	if field == "" || phone == "" || code == "" {
		return errors.New("缺少手机号、验证码或模板变量名")
	}
	params, err := json.Marshal(map[string]string{field: code})
	if err != nil {
		return err
	}
	if !client.Sms.Send(phone, cfg[constant.AliSmsSign], cfg[constant.AliSmsTemplate], string(params)) {
		return errors.New("短信发送失败")
	}
	return nil
}
```

- 短信请求使用 `dysmsapi.aliyuncs.com`，只有 SDK 调用无错且响应码为 `OK` 时返回 `true`。参考 [短信验证码业务](../../../../sinking-admin/server/app/service/verify/sms.go)。
- `Mail.Send(accountName, nickName, toAddress, subject, htmlBody) bool` 按顺序接收发件地址、昵称、收件地址（多个用逗号分隔）、主题、HTML 正文。使用 `dm.aliyuncs.com`，以 SDK 是否返回错误判断成功。
- 两个方法在缺少凭据或客户端创建失败时均返回 `false`，不透传详细原因。`true` 并非送达确认。验证码有效期、发送间隔、存储与消费由 [Verify](../../../../sinking-admin/server/app/service/verify/code.go) 管理。

## 企业核验与人脸认证

[用户实名业务](../../../../sinking-admin/server/app/service/user/real_auth.go) 对企业先核验四要素，再发起人脸认证。两者使用 `cloudauth.aliyuncs.com`，调用前由业务确认用户授权并限制资料访问范围。

1. `Company.Verify(companyName, companyNo, cardName, cardNo) error` 依次接收企业名称、统一社会信用代码、法人姓名、法人身份证号，去空白后均不能为空。当前固定为 `ENT_4META`。仅 `Code=Success` 且 `BizCode=1` 返回 `nil`。不一致、未查得、SDK 错误等均返回错误。
2. `Face.Init(sceneId, outerOrderNo, cardNo, cardName, returnUrl, callbackUrl, metaInfo)` 返回 `(*FaceInitResult, error)`。注意这里**先证件号后姓名**。传入正场景 ID、唯一业务号、身份证号、姓名、浏览器跳转地址、服务端回调地址和非空设备环境信息。[实名服务](../../../../sinking-admin/server/app/service/user/real_auth.go) 使用网站 API 地址拼接 `/callback/certificate`。[回调控制器](../../../../sinking-admin/server/app/http/controller/callback/certificate.go) 接收 `certifyId` 后交给 `service.User.VerifyRealAuth` 查询认证结果。
3. 用户完成操作后，服务端按已保存的关联调用 `Face.Query(certifyId, sceneId)`。跳转到返回页并不表示通过。下面只向上层返回通过与否，不透传资料。

```go
package example

import (
	"errors"

	"server/app/util/aliyun"
)

func IsVerified(face *aliyun.Face, certifyID string, sceneID int64) (bool, error) {
	result, err := face.Query(certifyID, sceneID)
	if err != nil {
		return false, err
	}
	if result == nil || result.Code != "200" {
		return false, errors.New("未取得有效认证结果")
	}
	return result.Passed, nil
}
```

`Face.Query` 的 `Code` 是字符串。响应码非 `"200"` 时可能返回 `Passed=false` 和 `nil` 错误。响应码为 `"200"` 但未通过时，可能同时返回结果和错误。业务必须检查 `error`、`Code` 和 `Passed`，可用 `Reason` 诊断。`Bucket`、`PicPaths`、`PicUrls`、`VideoPath`、`VideoUrl` 来自可选的资料字段，缺失或解析失败时可能为空，不应直接暴露给客户端。

源码见 [入口](../../../../sinking-admin/server/app/util/aliyun/aliyun.go)、[短信](../../../../sinking-admin/server/app/util/aliyun/sms.go)、[邮件](../../../../sinking-admin/server/app/util/aliyun/mail.go)、[企业核验](../../../../sinking-admin/server/app/util/aliyun/company.go)、[人脸认证](../../../../sinking-admin/server/app/util/aliyun/face.go)。
