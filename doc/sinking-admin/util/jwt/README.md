# jwt 登录令牌的签发与校验

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/jwt)

从 `server/app/util/jwt` 导入。本包使用 `golang-jwt/jwt/v5` 包装项目登录协议。业务层先创建并保存会话，再把会话标识写进 JWT。请求到达时，解析 JWT 与查询会话是两个步骤。

签发与校验都使用 [`constant.JwtKey`](../../../../sinking-admin/server/app/constant/jwt.go)。同一集群的所有实例使用相同的签名密钥。修改常量并重新编译后，使用原密钥签发的令牌将失效。

## 签发和读取登录信息

```go
package example

import (
	"errors"
	"time"

	"server/app/util/jwt"
	"server/app/util/str"
)

func Issue(userID int64, sessionToken, ip string) (string, error) {
	if userID <= 0 || sessionToken == "" {
		return "", errors.New("会话信息不完整")
	}
	token := jwt.GetToken(&jwt.User{
		Id:        userID,
		Token:     sessionToken,
		Ip:        ip,
		LoginTime: str.DateTime(time.Now()),
	}, 0)
	if token == "" {
		return "", errors.New("签发登录令牌失败")
	}
	return token, nil
}

func ReadClaims(rawToken string) (*jwt.User, error) {
	claims := jwt.CheckToken(rawToken)
	if claims == nil || claims.User == nil ||
		claims.User.Id <= 0 || claims.User.Token == "" {
		return nil, errors.New("登录令牌无效或已过期")
	}
	return claims.User, nil
}
```

`Issue` 的 `sessionToken` 来自已创建的业务会话。返回的 `token` 才是放进 HTTP 请求头的完整 JWT。`ReadClaims` 只解析并检查必要字段，后续仍需按业务要求验证会话、用户状态及权限。

## API 和载荷

| 入口 | 行为 |
| --- | --- |
| `GetToken(user *User, expireTime int) string` | 使用 HS256 签名。签名出错返回空字符串，不校验 `user` 是否完整 |
| `CheckToken(token string) *MyClaims` | 接受原始 JWT，限定 HS256 并要求 `exp`。解析、验签或有效期校验失败时返回 nil |
| `MyClaims` | 包含 `User *User`，嵌入 `jwt.RegisteredClaims`。读取前单独检查 `User` |
| `User` | `Id int64` 为用户 ID，`Token string` 为会话标识，`Ip string` 为登录 IP，`LoginTime` 为 [str.DateTime](../../../../sinking-admin/server/app/util/str/date_time.go) |

`expireTime` 单位为秒。传 0 采用 `constant.JwtExpireTime`（604800 秒，即 7 天），正数从签发时刻起计算 `exp`。**传负数会省略 `exp`，生成的令牌无法通过本包的 `CheckToken`。** `LoginTime` 只记录登录时间。

## 和 HTTP 中间件配合

1. [用户登录](../../../../sinking-admin/server/app/service/user/login.go) 和 [管理员登录](../../../../sinking-admin/server/app/service/admin/login.go) 分别创建会话并签发 JWT。客户端将完整令牌放入 `token` 请求头，不加 `Bearer ` 前缀。
2. [GetJwtUserInfo](../../../../sinking-admin/server/app/util/context/user.go) 读取请求头并校验 JWT、用户 ID 和会话标识。[CheckLogin](../../../../sinking-admin/server/app/http/middleware/check.go) 按路由区分管理员和普通用户，查询对应会话、比对用户 ID 并检查账户状态。
3. 验证通过后，中间件通过 [context.SetUserInfo](../context/README.md) 保存本次请求使用的 `*context.UserInfo`。控制器使用 `c.GetUserInfo()` 读取。

[文件上传](../../workflows.md#在指定场景上传文件)按场景校验身份。公开场景跳过登录校验。需要登录时，普通上传、初始化任务和合并文件会校验 JWT、对应会话和账户状态。上传分片和查询进度只验证 JWT，因此注销会话后，未过期的旧 JWT 仍可通过这两步的登录校验。

`CheckToken` 不查会话表，不比较 IP，也不执行注销或刷新。签名不隐藏载荷，不要把密码等敏感数据写入其中，也不要在日志中输出完整令牌、会话标识或签名配置。

源码见 [jwt.go](../../../../sinking-admin/server/app/util/jwt/jwt.go) 和 [登录常量](../../../../sinking-admin/server/app/constant/jwt.go)。
