# Sinking-Admin

Sinking-Admin 是 Sinking-Cloud 的单体版。一个 Go 进程提供前台用户中心、管理后台、HTTP 接口、WebSocket 推送和计划任务，前端页面可嵌入同一个可执行文件。

系统包含账号与会话、角色权限、站内信、文件存储、支付订单与余额管理，不包含 Space 模块。[网页安装](../doc/sinking-admin/quickstart.md#首次网页安装)时可选择 MySQL 或 PostgreSQL，消息队列可选 Redis 或 NATS JetStream。多个实例共用数据库和队列，通过 Redis 共享缓存、分布式锁和 WebSocket 路由。

[使用文档](../doc/sinking-admin/README.md)
