# jwt 登录令牌的签发与校验

[文档库](../../../README.md) · [Sinking-Consul](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-consul/server/app/util/jwt)

从 `server/app/util/jwt` 导入。本包使用 `golang-jwt/jwt/v5` 包装项目登录协议。业务层先在设置中保存当前会话标识，再把它写进 JWT。请求到达时，解析 JWT 与查询会话是两个步骤。

## 签发和读取登录信息

```go
package example

import (
	"errors"
	"time"

	"server/app/util/jwt"
	"server/app/util/str"
)

func Issue(sessionToken, ip string) (string, error) {
	if sessionToken == "" {
		return "", errors.New("会话信息不完整")
	}
	token := jwt.GetToken(&jwt.User{
		LoginToken: sessionToken,
		LoginIp:    ip,
		LoginTime:  str.DateTime(time.Now()),
	}, 0)
	if token == "" {
		return "", errors.New("签发登录令牌失败")
	}
	return token, nil
}

func ReadClaims(rawToken string) (*jwt.User, error) {
	claims := jwt.CheckToken(rawToken)
	if claims == nil || claims.User == nil || claims.User.LoginToken == "" {
		return nil, errors.New("登录令牌无效或已过期")
	}
	return claims.User, nil
}
```

`Issue` 的 `sessionToken` 来自已创建的业务会话。返回的 `token` 才是放进 HTTP 请求头的完整 JWT。`ReadClaims` 只解析并检查必要字段，后续仍需通过 `service.Auth.CheckLoginToken` 核对当前会话。

## API 和载荷

| 入口 | 行为 |
| --- | --- |
| `GetToken(user *User, expireTime int) string` | 使用 HS256 和 `constant.JwtKey` 签名。签名出错返回空字符串，不校验 `user` 是否完整 |
| `CheckToken(token string) *MyClaims` | 接受原始 JWT，解析、验签或有效期校验失败时返回 nil |
| `MyClaims` | 包含 `User *User`，嵌入 `jwt.RegisteredClaims`。读取前单独检查 `User` |
| `User` | `LoginToken string` 为会话标识，`LoginIp string` 为登录 IP，`LoginTime` 为 [str.DateTime](../../../../sinking-consul/server/app/util/str/date_time.go) |

`expireTime` 单位为秒。传 0 采用 `constant.JwtExpireTime`（86400 秒，即 1 天），正数从签发时刻起计算 `exp`，负数会省略 `exp`。当前校验器在 `exp` 存在时检查过期时间。登录业务使用有限有效期，`LoginTime` 只记录登录时间。

## 和 HTTP 中间件配合

1. [GenLoginToken](../../../../sinking-consul/server/app/service/auth/login.go) 将新会话标识写入 `auth.session`，按 `auth.expire` 设置签发 JWT，有效期至少 86400 秒。客户端将完整令牌放入 `token` 请求头，不加 `Bearer ` 前缀。
2. [后台登录中间件](../../../../sinking-consul/server/app/http/middleware/check.go) 的 `CheckLogin` 调用 `jwt.CheckToken`，再将 `User.LoginToken` 与当前会话核对。通过后调用 [context.SetUserInfo](../context/README.md) 保存 `*jwt.User`。重新登录会覆盖原会话，`ClearLoginToken` 会清空会话。
3. [开放接口路由](../../../../sinking-consul/server/app/http/route/app.go) 的 `/api` 使用 `middleware.CheckToken`，按 `auth.token` 验证 API 令牌，不调用本包的 `jwt.CheckToken`。

签名不隐藏载荷，不要把密码等敏感数据写入其中，也不要在日志中输出完整令牌、会话标识或签名配置。

源码见 [jwt.go](../../../../sinking-consul/server/app/util/jwt/jwt.go)、[登录常量](../../../../sinking-consul/server/app/constant/jwt.go)、[设置键](../../../../sinking-consul/server/app/constant/setting.go)。
