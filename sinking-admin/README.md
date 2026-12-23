# Sinking-Admin

Sinking-Admin 是 Sinking-Cloud 的单体版。一个 Go 进程提供前台用户中心、管理后台、HTTP 接口、WebSocket 推送和计划任务，前端页面可嵌入同一个可执行文件。

系统包含账号与会话、角色权限、站内信、文件存储、支付订单与余额管理，不包含 Space 模块。业务数据保存在 MySQL 中，Redis 用于缓存、消息队列和分布式锁。多个实例可以共用同一套 MySQL 和 Redis。

[使用文档](../doc/sinking-admin/README.md)
