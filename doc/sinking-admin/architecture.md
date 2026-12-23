# 单体结构与数据表

[Admin 目录](README.md) · [路由索引](routes.md) · [工具包索引](util/README.md)

## 从任务列表看一次请求

假设管理端要查看第一页任务。浏览器发送 `POST /admin/cron/list`，请求最终会走到 MySQL 的 `cloud_tasks` 表。

```text
浏览器
  └─ /admin/cron/list
       ├─ CheckLogin(true) → Rbac
       └─ cron.List → service.Task → repository/task → cloud_tasks
```

1. [路由文件](../../sinking-admin/server/app/http/route/app.go) 定义分组和路径。[登录中间件](../../sinking-admin/server/app/http/middleware/check.go) 校验账号与会话，[RBAC 中间件](../../sinking-admin/server/app/http/middleware/rbac.go) 检查当前管理员对这个路径的访问权。
2. [任务列表控制器](../../sinking-admin/server/app/http/controller/admin/cron/list.go) 读取分页、排序和筛选字段，构造查询条件。
3. [任务服务](../../sinking-admin/server/app/service/task/select.go) 检查任务类型、状态和并发选项，再调用[任务仓储](../../sinking-admin/server/app/repository/task/)。
4. [分页工具](util/page/README.md) 组织页码或游标数据，控制器通过 [Context](util/context/README.md) 返回包含业务码的 JSON。

## 目录分工

- [app/http/route](../../sinking-admin/server/app/http/route/app.go) 注册各模块路由。个人资料与账户安全使用同一组控制器，登录中间件按入口选择前台或后台账号。
- [app/service](../../sinking-admin/server/app/service/service.go) 按业务职责组织。同一业务流程涉及的多表操作共享事务和锁。管理员分配角色时调用 `service.Admin.AssignRoleToUser`，后台中间件通过 `service.Rbac.CheckUserHasPermission` 校验接口访问权限。
- [app/repository](../../sinking-admin/server/app/repository) 按表划分，26 张表对应 26 个仓储和 26 个[模型](../../sinking-admin/server/app/model)。例如 `config`、`admin_config` 和 `user_config` 分别读写系统、管理员和前台用户配置，三个仓储都注入 Config。
- [bootstrap](../../sinking-admin/server/bootstrap) 加载本地配置，初始化日志，管理 MySQL 和 Redis 连接。
- [app/queue](../../sinking-admin/server/app/queue) 定义业务消息，[app/util/queue](../../sinking-admin/server/app/util/queue) 封装 Redis Streams 与发布订阅。
- [app/util 工具使用索引](util/README.md) 按场景列出工具包，包含调用示例、参数单位、错误处理和资源释放说明。

| 服务 | 职责 |
| --- | --- |
| [Admin](../../sinking-admin/server/app/service/admin) | 管理员登录与会话、账号管理、超级管理员账号重置、角色分配、操作日志、实例统计 |
| [Rbac](../../sinking-admin/server/app/service/rbac) | 角色管理、菜单和页面控件、接口权限注册与校验、权限缓存 |
| [Verify](../../sinking-admin/server/app/service/verify) | 滑块、短信和邮件验证码，账号唯一性、状态和身份验证 |
| [User](../../sinking-admin/server/app/service/user) | 用户登录与会话、验证码登录时自动注册、用户资料、实名认证、站内信和已读状态 |
| [Config](../../sinking-admin/server/app/service/config) | 系统、管理员和前台用户配置，分别管理缓存 |
| [Pay](../../sinking-admin/server/app/service/pay) | 支付通道、下单、支付回调、发货、退款、余额及明细 |
| [Storage](../../sinking-admin/server/app/service/storage) | 管理本地存储和阿里云 OSS 通道，按场景处理普通上传、分片续传、文件管理和预览 |
| [Socket](../../sinking-admin/server/app/service/socket) | WebSocket 连接、连接令牌、跨节点消息推送 |
| [Task](../../sinking-admin/server/app/service/task) | 计划任务管理、调度、执行和任务日志 |

`/auth/login` 按 `is_admin` 调用 `service.User.Login` 或 `service.Admin.Login`。两个入口都支持密码和验证码登录，只有前台用户可以自动注册。

Pay、User 和 Admin 在初始化时分别调用 `taskService.Register`，注册过期未支付订单、用户过期会话和管理员过期会话的清理任务。Task 启动时只补齐缺失的内置任务，保留已有任务的执行周期和启停状态。

## 数据表

[建表脚本](../../sinking-admin/server/public/sql/install.sql) 沿用 Panel 的命名习惯，统一使用 `cloud_` 前缀，按业务归属命名。例如 `cloud_rbac_roles` 保存角色定义，`cloud_admin_roles` 保存管理员与角色的关联。仓储目录和模型文件使用去掉 `cloud_` 后的单数形式。

| 业务 | 表名 |
| --- | --- |
| 系统配置 | `cloud_configs` |
| 管理员 | `cloud_admins`、`cloud_admin_configs`、`cloud_admin_sessions`、`cloud_admin_logs`、`cloud_admin_roles` |
| 角色、菜单和权限 | `cloud_rbac_roles`、`cloud_rbac_role_menus`、`cloud_rbac_menus`、`cloud_rbac_menu_permissions`、`cloud_rbac_permissions` |
| 前台用户 | `cloud_users`、`cloud_user_sessions`、`cloud_user_configs`、`cloud_user_messages`、`cloud_user_real_auths` |
| 计划任务 | `cloud_tasks`、`cloud_task_logs` |
| 文件存储 | `cloud_files`、`cloud_file_channels`、`cloud_file_scenes` |
| 支付和账户余额 | `cloud_pay_channels`、`cloud_pay_orders`、`cloud_pay_order_logs`、`cloud_pay_balances`、`cloud_pay_balance_logs` |

服务启动时按权限编码批量注册新增或变更的接口权限，多个实例可同时启动。启动时不自动建表、创建超级管理员或生成默认菜单。

## 增加一个后台只读接口

以已有的任务列表为模板，可以按以下顺序检查改动范围。

1. 在对应表的仓储中实现查询方法，更新该仓储的接口定义。输入为业务范围内的查询条件，排序字段使用白名单。
2. 在对应 Service 中加入业务方法。跨表操作由一个服务协调，可以参照 [支付订单](../../sinking-admin/server/app/service/pay/order.go) 和 [余额变更](../../sinking-admin/server/app/service/pay/balance.go) 共用事务的写法。
3. 在 [HTTP 控制器目录](../../sinking-admin/server/app/http/controller/) 绑定请求字段，并在 [路由文件](../../sinking-admin/server/app/http/route/app.go) 的对应分组显式注册路径。
4. 需要限制角色访问时，同步维护 [权限注册表](../../sinking-admin/server/app/service/rbac/register.go)。路径 `/admin/cron/list` 对应 `admin:cron:list`。启动时按编码查询并批量保存变更，保留已有权限 ID。路由和权限目前分别维护。
5. 在菜单的页面下添加控件并绑定权限，给测试角色授权。分别验证匿名、已登录但未授权、已授权三种请求。期望业务码依次为 `403`、`401`、`200`。
6. 更新 [路由索引](routes.md) 和使用示例，方便调用方确认请求格式。
