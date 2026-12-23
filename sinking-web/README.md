# Sinking-Web

Sinking-Web 是基于 Go 标准库的轻量级 HTTP 框架。它实现了 `http.Handler`，可独立运行，也能接入已有的 Go 服务。Sinking-Admin 和 Sinking-Consul 用它组织接口和静态页面。

框架提供分组路由、中间件、参数绑定、JSON 响应、模板渲染和文件上传，并支持 HTTP 与 WebSocket 反向代理。

[使用文档](../doc/sinking-web/README.md)
