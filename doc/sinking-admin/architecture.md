# 单体结构与数据表

[Admin 目录](README.md) · [路由索引](routes.md) · [工具包索引](util/README.md)

## 从任务列表看一次请求

假设管理端要查看第一页任务。浏览器发送 `POST /admin/cron/list`，请求最终会走到所选数据库的 `cloud_tasks` 表。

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

- [应用入口](../../sinking-admin/server/app/app.go) 加载配置并创建 HTTP 服务。程序根据 `database.driver` 检查 `mysql.master` 或 `postgres.master`。主库地址和 `redis.host` 都已配置时，先连接 Redis 和数据库，绑定端口后调用 [`bootstrap.Start`](../../sinking-admin/server/bootstrap/bootstrap.go)，依次执行 `queue.Init()`、`service.Init()` 和 `service.Start(stop)`。
- 任一地址缺失时，只开放[安装路由](../../sinking-admin/server/app/http/route/install.go)。[安装控制器](../../sinking-admin/server/app/http/controller/install/install.go)在选择 NATS 时先检查 JetStream，再将配置写入同目录的临时文件，加载 Redis 和数据库并初始化缺失的表。超级管理员和默认菜单在同一事务内初始化。随后调用 `bootstrap.Start` 启动业务，用临时文件替换正式配置。启动或替换失败时会回滚新建的管理员和菜单。事务提交成功后，`onSuccess()` 通知 HTTP 服务在原端口切换到业务路由。
- [HTTP 服务](../../sinking-admin/server/app/http/http.go) 使用标准库 `http.Server` 接管 Sinking-Web，负责监听、就绪通知和优雅停机。停机时先等待 HTTP 请求结束，应用再关闭业务服务、队列、数据库和 Redis 连接。
- [app/http/route](../../sinking-admin/server/app/http/route/app.go) 注册各模块路由。个人资料与账户安全使用同一组控制器，登录中间件按入口选择前台或后台账号。
- [app/service](../../sinking-admin/server/app/service/service.go) 按业务职责组织。同一业务流程涉及的多表操作共享事务和锁。分配角色时，`service.Admin.AssignRole` 先锁定管理员，从主库确认账号存在，再由 `service.Rbac.AssignRoleToUser` 锁定相关角色，在事务中更新角色关联。后台中间件通过 `service.Rbac.CheckUserHasPermission` 校验接口访问权限。
- [app/repository](../../sinking-admin/server/app/repository) 按表划分，26 张表对应 26 个仓储和 26 个[模型](../../sinking-admin/server/app/model)。例如 `config`、`admin_config` 和 `user_config` 分别读写系统、管理员和前台用户配置，三个仓储都注入 Config。
- [bootstrap](../../sinking-admin/server/bootstrap) 加载本地配置，初始化日志，管理数据库和 Redis 连接。MySQL 和 PostgreSQL 均支持[主从读写分离](util/database/README.md#读写分离)。
- [app/queue](../../sinking-admin/server/app/queue) 定义业务消息，[app/util/queue](util/queue/README.md) 根据 `queue.driver` 选择驱动。Redis 使用 Streams 单播和 Pub/Sub 广播。NATS 的单播和广播都使用 JetStream。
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

[安装控制器](../../sinking-admin/server/app/http/controller/install/install.go) 使用 `db.Name()` 获取已连接的数据库驱动名，读取 `install/<驱动名>.sql`。自增主键、字段类型和索引分别使用 [MySQL](../../sinking-admin/server/public/install/mysql.sql) 和 [PostgreSQL](../../sinking-admin/server/public/install/postgres.sql) 的原生语法。

表名沿用 Panel 的命名习惯，统一使用 `cloud_` 前缀，按业务归属命名。例如 `cloud_rbac_roles` 保存角色定义，`cloud_rbac_user_roles` 保存管理员与角色的关联。仓储目录和模型文件使用去掉 `cloud_` 后的单数形式。

| 业务 | 表名 |
| --- | --- |
| 系统配置 | `cloud_configs` |
| 管理员 | `cloud_admins`、`cloud_admin_configs`、`cloud_admin_sessions`、`cloud_admin_logs` |
| RBAC 角色、菜单和权限 | `cloud_rbac_roles`、`cloud_rbac_user_roles`、`cloud_rbac_role_menus`、`cloud_rbac_menus`、`cloud_rbac_menu_permissions`、`cloud_rbac_permissions` |
| 前台用户 | `cloud_users`、`cloud_user_sessions`、`cloud_user_configs`、`cloud_user_messages`、`cloud_user_real_auths` |
| 计划任务 | `cloud_tasks`、`cloud_task_logs` |
| 文件存储 | `cloud_files`、`cloud_file_channels`、`cloud_file_scenes` |
| 支付和账户余额 | `cloud_pay_channels`、`cloud_pay_orders`、`cloud_pay_order_logs`、`cloud_pay_balances`、`cloud_pay_balance_logs` |

后台路由加载完成后调用 [RegisterPermissions](../../sinking-admin/server/app/service/rbac/register.go)。该方法在内部启动一个 goroutine，拿到 Redis 分布式锁的实例按编码批量新增或更新权限，保留原有 ID 和创建时间，并清理新旧路径及权限枚举的缓存。其他实例跳过本次注册。

后台请求先校验管理员登录状态，超级管理员直接通过权限检查。对其他管理员，RBAC 按完整路径查权限。没有对应记录时放行，且不缓存空结果，避免异步注册完成后仍按未注册路径放行。有记录时要求至少一个启用的角色具备该权限编码。查询权限记录出错时拒绝访问。

新接口的权限尚未写入或注册失败时，只要该路径仍无权限记录，所有已登录管理员都能访问。上线前可通过 `/admin/permission/list` 核对记录。

## 默认菜单

[首次网页安装](quickstart.md#首次网页安装)先创建缺失的表，再在同一事务中初始化超级管理员和默认菜单。已有超级管理员会保留。[安装控制器](../../sinking-admin/server/app/http/controller/install/install.go)仅在 `cloud_rbac_menus`、`cloud_rbac_menu_permissions` 和 `cloud_rbac_role_menus` 都为空时写入默认菜单和权限关联。直接启动业务服务时不执行安装脚本。

两份[安装脚本](#数据表)各有两条 `INSERT INTO ... VALUES` 语句，分别写入默认菜单和权限关联。调整默认菜单时，请同步更新 `mysql.sql` 和 `postgres.sql`。

默认菜单沿用 Sinking-Cloud 的层级、排序和启用状态。一级目录使用 Ant Design 内置图标，子菜单的图标统一为 `•`。[前端配置](../../sinking-admin/web/config/defaultSettings.ts)中的 `iconfontUrl` 默认留空，需要扩展业务图标时可以填写脚本地址。目录按排序值从高到低显示，同级排序值相同时按 ID 从小到大显示。

| 目录 | 图标 | 默认状态 | 页面 |
| --- | --- | --- | --- |
| 网站管理 | `GlobalOutlined` | 启用 | 用户管理、订单管理 |
| 业务管理 | `ProductOutlined` | 禁用 | 暂无 |
| 系统管理 | `AppstoreOutlined` | 启用 | 员工管理、角色管理、权限管理、菜单管理、任务管理、存储管理、支付管理、系统设置 |

[后台布局](../../sinking-admin/web/src/layouts/components/layout/admin.tsx)固定显示首页，个人中心从头像菜单进入。页面和控件的编码与[前端权限常量](../../sinking-admin/web/src/utils/permission.ts)一致，存储管理使用 `admin.system.storage`，对应接口权限使用 `admin:storage:` 前缀。

只有控件绑定接口权限。例如订单详情控件 `admin.web.order:info` 绑定 `admin:pay:order:info`、`admin:pay:log:list` 和 `admin:pay:log:info`，允许查看订单和对应日志。

## 增加一个后台只读接口

以已有的任务列表为模板，可以按以下顺序检查改动范围。

1. 在对应表的仓储中实现查询方法，更新该仓储的接口定义。输入为业务范围内的查询条件，排序字段使用白名单。
2. 在对应 Service 中加入业务方法。跨表操作由一个服务协调，可以参照 [支付订单](../../sinking-admin/server/app/service/pay/order.go) 和 [余额变更](../../sinking-admin/server/app/service/pay/balance.go) 共用事务的写法。
3. 在 [HTTP 控制器目录](../../sinking-admin/server/app/http/controller/) 绑定请求字段，实现处理函数。
4. 在 [后台路由](../../sinking-admin/server/app/http/route/app.go) 的 `loadAdminRoute` 中写一行 `ANY("/cron/list", "任务列表", adminCron.List)`。路由组自动补上 `/admin` 前缀，RBAC 服务根据完整路径生成 `admin:cron:list`，同步权限时保留已有权限 ID。
5. 在菜单的页面下添加控件并绑定权限，给测试角色授权。分别验证匿名、已登录但未授权、已授权三种请求。期望业务码依次为 `403`、`401`、`200`。
6. 更新 [路由索引](routes.md) 和使用示例，方便调用方确认请求格式。
