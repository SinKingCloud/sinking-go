# Sinking-Consul

Sinking-Consul 是基于 [Sinking-Web](../sinking-web/README.md) 的服务注册与配置中心。它用 SQLite 保存数据，提供 Web 管理界面、HTTP 接口和 Go 客户端，支持单机运行和多节点同步。

- 按分组发现可用服务，通过心跳判断节点在线状态。
- 集中管理应用配置，支持 YAML、JSON、TOML、INI、Properties 和纯文本。
- 在管理界面查看集群、暂停服务节点、发布配置和查询操作日志。
- Go 客户端支持自动注册、定时同步、负载均衡和 HTTP RPC。

[使用文档](../doc/sinking-consul/README.md)
