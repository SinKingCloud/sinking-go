# HTTP 路由索引

[Admin 目录](README.md) · [调用示例](api.md) · [业务操作](workflows.md) · [路由源码](../../sinking-admin/server/app/http/route/app.go)

本页列出 116 条业务路由，省略静态首页和通配路径。点击用途可以直接查看对应控制器的 JSON 字段、校验条件和返回值。用页面搜索查找完整路径或权限编码。

[System (2)](#system) · [Auth (6)](#auth) · [Admin (80)](#admin) · [User (20)](#user) · [Storage (3)](#storage) · [Pay (2)](#pay) · [Callback (2)](#callback) · [Socket (1)](#socket)

## 安装接口

启动时缺少所选数据库的主库地址（`mysql.master` 或 `postgres.master`）或 Redis 地址 `redis.host`，只开放以下三个 [`ANY` 安装路由](../../sinking-admin/server/app/http/route/install.go)。完成[网页安装](quickstart.md#首次网页安装)后，同一端口切换到业务路由。

| 路径 | 页面调用方式 | 用途与源码 |
| --- | --- | --- |
| `/` | GET | [显示安装页面](../../sinking-admin/server/app/http/controller/install/index.go)，表单自带默认值 |
| `/test` | POST JSON | [测试所选服务的连接](../../sinking-admin/server/app/http/controller/install/test.go)，不建库、不建表、不保存配置，也不创建 JetStream 消息流 |
| `/install` | POST JSON | [提交安装](../../sinking-admin/server/app/http/controller/install/install.go)，初始化数据库和管理员，保存配置并启用业务路由 |

`/test` 和 `/install` 共用[连接参数](../../sinking-admin/server/app/http/controller/install/config.go)，通过 [`ValidatorAll`](util/context/README.md#绑定与校验) 绑定请求。安装页发送 POST JSON，密码和令牌放在请求体中。端口、Redis 库号使用整数。

| 配置 | 发送的字段 |
| --- | --- |
| MySQL | `database_driver: "mysql"`，以及 `mysql_master`、`mysql_slave`、`mysql_port`、`mysql_user`、`mysql_pwd`、`mysql_name` |
| PostgreSQL | `database_driver: "postgres"`，以及 `postgres_master`、`postgres_slave`、`postgres_port`、`postgres_user`、`postgres_pwd`、`postgres_name` |
| Redis 缓存 | `redis_host`、`redis_port`、`redis_db`、`redis_pwd` |
| Redis 队列 | `queue_driver: "redis"`，复用缓存连接 |
| NATS 队列 | `queue_driver: "nats"`，以及 `nats_host`、`nats_port`、`nats_user`、`nats_pwd`。使用令牌时将 `nats_user` 留空，令牌放入 `nats_pwd` |

第一步只发送所选数据库的字段和 `database_only: true`，逐个测试主从节点。例如测试本机 PostgreSQL 时，可在安装阶段执行以下命令。示例使用空密码，请按实际环境调整。

```bash
curl -sS http://127.0.0.1:1000/test -H 'Content-Type: application/json' --data-binary @- <<'JSON'
{
  "database_only": true,
  "database_driver": "postgres",
  "postgres_master": "127.0.0.1", "postgres_port": 5432,
  "postgres_user": "postgres", "postgres_pwd": "", "postgres_name": "sinking_admin"
}
JSON
```

第二步去掉 `database_only`，同时提交数据库、缓存和队列参数。例如使用 PostgreSQL、Redis 缓存和 NATS 队列时，向 `/test` 提交以下 JSON。

```json
{
  "database_driver": "postgres",
  "postgres_master": "127.0.0.1", "postgres_port": 5432,
  "postgres_user": "postgres", "postgres_pwd": "", "postgres_name": "sinking_admin",
  "redis_host": "127.0.0.1", "redis_port": 6379, "redis_db": 0, "redis_pwd": "",
  "queue_driver": "nats",
  "nats_host": "127.0.0.1", "nats_port": 4222, "nats_user": "", "nats_pwd": ""
}
```

最后一步在完整连接参数上加 `account` 和 `password`，提交到 `/install`。已有超级管理员时保留原账号。新建账号时留空密码会自动生成，请及时保存响应里的 `data.password`。

两个接口都会核对连接参数与当前进程的[环境变量](operations.md#配置从哪里读)。若提示某一项不一致，请调整表单值，或修改环境变量并重启服务。测试返回 `data.create_database: true` 表示主库连接成功，目标数据库尚不存在，正式安装时才会尝试创建。

业务路由使用 `ANY` 注册。普通业务请求可用 POST 发送 JSON，文件上传使用 multipart 表单，支付与认证回调遵循通道协议，WebSocket 通过 HTTP 升级。浏览器页面的 `/#/` 前缀不属于 API。

## System

站点信息和枚举。示例见 [公开接口](api.md)。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/info` | [网站信息](../../sinking-admin/server/app/http/controller/system/info.go) |
| `/enum` | [枚举数据](../../sinking-admin/server/app/http/controller/system/enum.go) |

## Auth

登录与验证。注销和获取 WebSocket 凭证需携带相应会话的令牌。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/auth/login` | [账户登录](../../sinking-admin/server/app/http/controller/auth/login.go) |
| `/auth/logout` | [注销登录](../../sinking-admin/server/app/http/controller/auth/logout.go) |
| `/auth/captcha` | [获取滑块验证码](../../sinking-admin/server/app/http/controller/auth/captcha.go) |
| `/auth/sms` | [发送短信](../../sinking-admin/server/app/http/controller/auth/sms.go) |
| `/auth/mail` | [发送邮件](../../sinking-admin/server/app/http/controller/auth/mail.go) |
| `/auth/socket` | [获取 WebSocket 连接信息](../../sinking-admin/server/app/http/controller/auth/socket.go) |

## Admin

管理后台需要管理员登录。[后台路由](../../sinking-admin/server/app/http/route/app.go) 在 `loadAdminRoute` 中用 `ANY(路径, 名称, 控制器)` 定义路由和权限。权限异步写入数据库。RBAC 按路径查询权限记录，查不到记录时允许所有已登录管理员访问。表中的横线表示该路由未自动注册权限。手动为该路径添加权限后，RBAC 同样会按权限编码检查角色。

### /admin/config

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/config/ui` | [界面配置](../../sinking-admin/server/app/http/controller/admin/config/ui.go) | `admin:config:ui` |
| `/admin/config/web` | [网站配置](../../sinking-admin/server/app/http/controller/admin/config/web.go) | `admin:config:web` |
| `/admin/config/aliyun` | [阿里云配置](../../sinking-admin/server/app/http/controller/admin/config/aliyun.go) | `admin:config:aliyun` |

### /admin/cron

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/cron/list` | [任务列表](../../sinking-admin/server/app/http/controller/admin/cron/list.go) | `admin:cron:list` |
| `/admin/cron/update` | [更新任务](../../sinking-admin/server/app/http/controller/admin/cron/update.go) | `admin:cron:update` |
| `/admin/cron/delete` | [删除任务](../../sinking-admin/server/app/http/controller/admin/cron/delete.go) | `admin:cron:delete` |
| `/admin/cron/create` | [创建任务](../../sinking-admin/server/app/http/controller/admin/cron/create.go) | `admin:cron:create` |
| `/admin/cron/info` | [任务详情](../../sinking-admin/server/app/http/controller/admin/cron/info.go) | `admin:cron:info` |
| `/admin/cron/run` | [执行任务](../../sinking-admin/server/app/http/controller/admin/cron/run.go) | `admin:cron:run` |
| `/admin/cron/log` | [任务日志](../../sinking-admin/server/app/http/controller/admin/cron/log.go) | `admin:cron:log` |

### /admin/dashboard

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/dashboard/service` | [服务数量](../../sinking-admin/server/app/http/controller/admin/dashboard/service.go) | — |

### /admin/storage/channel

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/storage/channel/list` | [存储列表](../../sinking-admin/server/app/http/controller/admin/storage/channel/list.go) | `admin:storage:channel:list` |
| `/admin/storage/channel/info` | [存储详情](../../sinking-admin/server/app/http/controller/admin/storage/channel/info.go) | `admin:storage:channel:info` |
| `/admin/storage/channel/create` | [创建存储](../../sinking-admin/server/app/http/controller/admin/storage/channel/create.go) | `admin:storage:channel:create` |
| `/admin/storage/channel/delete` | [删除存储](../../sinking-admin/server/app/http/controller/admin/storage/channel/delete.go) | `admin:storage:channel:delete` |
| `/admin/storage/channel/update` | [更新存储](../../sinking-admin/server/app/http/controller/admin/storage/channel/update.go) | `admin:storage:channel:update` |

### /admin/storage/file

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/storage/file/list` | [文件列表](../../sinking-admin/server/app/http/controller/admin/storage/file/list.go) | `admin:storage:file:list` |
| `/admin/storage/file/delete` | [删除文件](../../sinking-admin/server/app/http/controller/admin/storage/file/delete.go) | `admin:storage:file:delete` |
| `/admin/storage/file/update` | [修改文件](../../sinking-admin/server/app/http/controller/admin/storage/file/update.go) | `admin:storage:file:update` |

### /admin/storage/scene

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/storage/scene/list` | [场景列表](../../sinking-admin/server/app/http/controller/admin/storage/scene/list.go) | `admin:storage:scene:list` |
| `/admin/storage/scene/create` | [创建场景](../../sinking-admin/server/app/http/controller/admin/storage/scene/create.go) | `admin:storage:scene:create` |
| `/admin/storage/scene/delete` | [删除场景](../../sinking-admin/server/app/http/controller/admin/storage/scene/delete.go) | `admin:storage:scene:delete` |
| `/admin/storage/scene/update` | [更新场景](../../sinking-admin/server/app/http/controller/admin/storage/scene/update.go) | `admin:storage:scene:update` |

### /admin/master

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/master/role` | [分配角色](../../sinking-admin/server/app/http/controller/admin/master/role.go) | `admin:master:role` |
| `/admin/master/list` | [管理员列表](../../sinking-admin/server/app/http/controller/admin/master/list.go) | `admin:master:list` |
| `/admin/master/create` | [创建管理员](../../sinking-admin/server/app/http/controller/admin/master/create.go) | `admin:master:create` |
| `/admin/master/update` | [修改管理员](../../sinking-admin/server/app/http/controller/admin/master/update.go) | `admin:master:update` |
| `/admin/master/delete` | [删除管理员](../../sinking-admin/server/app/http/controller/admin/master/delete.go) | `admin:master:delete` |
| `/admin/master/session` | [管理员会话列表](../../sinking-admin/server/app/http/controller/admin/master/session.go) | `admin:master:session` |
| `/admin/master/log` | [管理员操作日志](../../sinking-admin/server/app/http/controller/admin/master/log.go) | `admin:master:log` |
| `/admin/master/logout` | [注销管理员会话](../../sinking-admin/server/app/http/controller/admin/master/logout.go) | `admin:master:logout` |

### /admin/menu

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/menu/list` | [菜单列表](../../sinking-admin/server/app/http/controller/admin/menu/list.go) | `admin:menu:list` |
| `/admin/menu/info` | [菜单或控件详情](../../sinking-admin/server/app/http/controller/admin/menu/info.go) | `admin:menu:info` |
| `/admin/menu/controls` | [查看页面控件列表](../../sinking-admin/server/app/http/controller/admin/menu/controls.go) | `admin:menu:controls` |
| `/admin/menu/create` | [创建页面或控件](../../sinking-admin/server/app/http/controller/admin/menu/create.go) | `admin:menu:create` |
| `/admin/menu/update` | [修改页面或控件](../../sinking-admin/server/app/http/controller/admin/menu/update.go) | `admin:menu:update` |
| `/admin/menu/delete` | [删除页面或控件](../../sinking-admin/server/app/http/controller/admin/menu/delete.go) | `admin:menu:delete` |

### /admin/page

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/page/menu` | [菜单列表](../../sinking-admin/server/app/http/controller/admin/page/menu.go) | — |
| `/admin/page/control` | [控件列表](../../sinking-admin/server/app/http/controller/admin/page/control.go) | — |

### /admin/pay

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/pay/config` | [支付配置](../../sinking-admin/server/app/http/controller/admin/pay/config/pay.go) | `admin:pay:config` |

### /admin/pay/balance

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/pay/balance/info` | [用户余额详情](../../sinking-admin/server/app/http/controller/admin/pay/balance/info.go) | `admin:pay:balance:info` |
| `/admin/pay/balance/operate` | [用户余额操作](../../sinking-admin/server/app/http/controller/admin/pay/balance/operate.go) | `admin:pay:balance:operate` |
| `/admin/pay/balance/log` | [用户余额明细](../../sinking-admin/server/app/http/controller/admin/pay/balance/log.go) | `admin:pay:balance:log` |

### /admin/pay/channel

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/pay/channel/list` | [支付通道列表](../../sinking-admin/server/app/http/controller/admin/pay/channel/list.go) | `admin:pay:channel:list` |
| `/admin/pay/channel/update` | [更新支付通道](../../sinking-admin/server/app/http/controller/admin/pay/channel/update.go) | `admin:pay:channel:update` |
| `/admin/pay/channel/create` | [创建支付通道](../../sinking-admin/server/app/http/controller/admin/pay/channel/create.go) | `admin:pay:channel:create` |
| `/admin/pay/channel/delete` | [删除支付通道](../../sinking-admin/server/app/http/controller/admin/pay/channel/delete.go) | `admin:pay:channel:delete` |
| `/admin/pay/channel/info` | [支付通道详情](../../sinking-admin/server/app/http/controller/admin/pay/channel/info.go) | `admin:pay:channel:info` |

### /admin/pay/log

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/pay/log/list` | [订单日志列表](../../sinking-admin/server/app/http/controller/admin/pay/log/list.go) | `admin:pay:log:list` |
| `/admin/pay/log/info` | [订单日志详情](../../sinking-admin/server/app/http/controller/admin/pay/log/info.go) | `admin:pay:log:info` |

### /admin/pay/order

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/pay/order/list` | [系统订单列表](../../sinking-admin/server/app/http/controller/admin/pay/order/list.go) | `admin:pay:order:list` |
| `/admin/pay/order/info` | [系统订单详情](../../sinking-admin/server/app/http/controller/admin/pay/order/info.go) | `admin:pay:order:info` |
| `/admin/pay/order/deliver` | [系统订单发货](../../sinking-admin/server/app/http/controller/admin/pay/order/deliver.go) | `admin:pay:order:deliver` |
| `/admin/pay/order/refound` | [系统订单退款](../../sinking-admin/server/app/http/controller/admin/pay/order/refound.go) | `admin:pay:order:refound` |
| `/admin/pay/order/clear` | [系统订单清理](../../sinking-admin/server/app/http/controller/admin/pay/order/clear.go) | `admin:pay:order:clear` |

### /admin/permission

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/permission/list` | [权限列表](../../sinking-admin/server/app/http/controller/admin/permission/list.go) | `admin:permission:list` |
| `/admin/permission/create` | [创建权限](../../sinking-admin/server/app/http/controller/admin/permission/create.go) | `admin:permission:create` |
| `/admin/permission/update` | [修改权限](../../sinking-admin/server/app/http/controller/admin/permission/update.go) | `admin:permission:update` |
| `/admin/permission/delete` | [删除权限](../../sinking-admin/server/app/http/controller/admin/permission/delete.go) | `admin:permission:delete` |

### /admin/person

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/person/info` | [个人信息](../../sinking-admin/server/app/http/controller/person/info.go) | — |
| `/admin/person/log` | [操作日志](../../sinking-admin/server/app/http/controller/admin/person/log.go) | — |
| `/admin/person/update` | [修改资料](../../sinking-admin/server/app/http/controller/person/update.go) | — |

### /admin/role

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/role/list` | [角色列表](../../sinking-admin/server/app/http/controller/admin/role/list.go) | `admin:role:list` |
| `/admin/role/info` | [角色详情](../../sinking-admin/server/app/http/controller/admin/role/info.go) | `admin:role:info` |
| `/admin/role/menu` | [角色菜单](../../sinking-admin/server/app/http/controller/admin/role/menu.go) | `admin:role:menu` |
| `/admin/role/create` | [创建角色](../../sinking-admin/server/app/http/controller/admin/role/create.go) | `admin:role:create` |
| `/admin/role/update` | [修改角色](../../sinking-admin/server/app/http/controller/admin/role/update.go) | `admin:role:update` |
| `/admin/role/delete` | [删除角色](../../sinking-admin/server/app/http/controller/admin/role/delete.go) | `admin:role:delete` |

### /admin/security

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/security/session` | [会话列表](../../sinking-admin/server/app/http/controller/person/session.go) | — |
| `/admin/security/logout` | [注销会话](../../sinking-admin/server/app/http/controller/person/logout.go) | — |
| `/admin/security/verify` | [安全验证](../../sinking-admin/server/app/http/controller/person/verify.go) | — |
| `/admin/security/password` | [修改密码](../../sinking-admin/server/app/http/controller/person/password.go) | — |
| `/admin/security/email` | [修改邮箱](../../sinking-admin/server/app/http/controller/person/email.go) | — |
| `/admin/security/phone` | [修改手机](../../sinking-admin/server/app/http/controller/person/phone.go) | — |
| `/admin/security/account` | [修改账号](../../sinking-admin/server/app/http/controller/person/account.go) | — |

### /admin/user

| 完整路径 | 用途与源码 | 权限编码 |
| --- | --- | --- |
| `/admin/user/list` | [用户列表数据](../../sinking-admin/server/app/http/controller/admin/user/list.go) | `admin:user:list` |
| `/admin/user/update` | [修改用户信息](../../sinking-admin/server/app/http/controller/admin/user/update.go) | `admin:user:update` |
| `/admin/user/session` | [用户会话列表](../../sinking-admin/server/app/http/controller/admin/user/session.go) | `admin:user:session` |
| `/admin/user/logout` | [注销用户会话](../../sinking-admin/server/app/http/controller/admin/user/logout.go) | `admin:user:logout` |
| `/admin/user/certificate` | [用户实名信息](../../sinking-admin/server/app/http/controller/admin/user/certificate.go) | `admin:user:certificate` |

## User

前台用户接口，使用前台登录令牌。后台账号和前台账号的会话分别管理。

### /user/message

| 完整路径 | 用途与源码 |
| --- | --- |
| `/user/message/list` | [消息列表](../../sinking-admin/server/app/http/controller/user/message/list.go) |
| `/user/message/info` | [消息详情](../../sinking-admin/server/app/http/controller/user/message/info.go) |
| `/user/message/read` | [消息已读](../../sinking-admin/server/app/http/controller/user/message/read.go) |
| `/user/message/delete` | [删除消息](../../sinking-admin/server/app/http/controller/user/message/delete.go) |
| `/user/message/clear` | [清空消息](../../sinking-admin/server/app/http/controller/user/message/clear.go) |

### /user/pay/balance

| 完整路径 | 用途与源码 |
| --- | --- |
| `/user/pay/balance/info` | [余额信息](../../sinking-admin/server/app/http/controller/user/pay/balance/info.go) |
| `/user/pay/balance/log` | [余额日志](../../sinking-admin/server/app/http/controller/user/pay/balance/log.go) |
| `/user/pay/balance/recharge` | [在线充值](../../sinking-admin/server/app/http/controller/user/pay/balance/recharge.go) |

### /user/pay/order

| 完整路径 | 用途与源码 |
| --- | --- |
| `/user/pay/order/list` | [订单列表](../../sinking-admin/server/app/http/controller/user/pay/order/list.go) |
| `/user/pay/order/log` | [订单日志](../../sinking-admin/server/app/http/controller/user/pay/order/log.go) |

### /user/person

| 完整路径 | 用途与源码 |
| --- | --- |
| `/user/person/info` | [个人信息](../../sinking-admin/server/app/http/controller/person/info.go) |
| `/user/person/update` | [修改资料](../../sinking-admin/server/app/http/controller/person/update.go) |

### /user/security

| 完整路径 | 用途与源码 |
| --- | --- |
| `/user/security/certificate` | [实名认证](../../sinking-admin/server/app/http/controller/user/security/certificate.go) |
| `/user/security/session` | [会话列表](../../sinking-admin/server/app/http/controller/person/session.go) |
| `/user/security/logout` | [注销会话](../../sinking-admin/server/app/http/controller/person/logout.go) |
| `/user/security/verify` | [安全验证](../../sinking-admin/server/app/http/controller/person/verify.go) |
| `/user/security/password` | [修改密码](../../sinking-admin/server/app/http/controller/person/password.go) |
| `/user/security/email` | [修改邮箱](../../sinking-admin/server/app/http/controller/person/email.go) |
| `/user/security/phone` | [修改手机](../../sinking-admin/server/app/http/controller/person/phone.go) |
| `/user/security/account` | [修改账号](../../sinking-admin/server/app/http/controller/person/account.go) |

## Storage

本地存储和阿里云 OSS 共用上传与预览接口。[上传入口](../../sinking-admin/server/app/http/controller/storage/upload/upload.go)按场景和步骤校验身份。公开场景无需登录，受限场景每次都要传 `token` 请求头。后台上传使用管理员令牌，表单传 `is_admin=true`。见 [配置本地通道](workflows.md#创建本地存储通道和上传场景) 和 [上传步骤与示例](workflows.md#在指定场景上传文件)。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/storage/preview/:scene_id/:hash` | [文件预览](../../sinking-admin/server/app/http/controller/storage/file/preview.go) |
| `/storage/upload/simple` | [简单上传](../../sinking-admin/server/app/http/controller/storage/upload/simple.go) |
| `/storage/upload/chunk` | [分片上传](../../sinking-admin/server/app/http/controller/storage/upload/chunk.go) |

## Pay

支付方式和提交，前台余额及订单查询见 [User](#user)，后台管理见 [Admin](#admin)。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/pay/config` | [支付配置](../../sinking-admin/server/app/http/controller/pay/config.go) |
| `/pay/submit` | [支付提交](../../sinking-admin/server/app/http/controller/pay/submit.go) |

## Callback

对外回调。支付通道编号替换 `:id`，`:method` 根据用途填写 `notify` 或 `return`。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/callback/pay/:id/:method` | [支付回调](../../sinking-admin/server/app/http/controller/callback/pay.go) |
| `/callback/certificate` | [实名认证回调](../../sinking-admin/server/app/http/controller/callback/certificate.go) |

## Socket

WebSocket 客户端使用 GET 升级，连接前先请求 `/auth/socket`。

| 完整路径 | 用途与源码 |
| --- | --- |
| `/socket` | [消息推送](../../sinking-admin/server/app/http/controller/socket/socket.go) |
