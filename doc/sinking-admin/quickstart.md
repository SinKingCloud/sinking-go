# 开发、编译与接口检查

[Admin 目录](README.md) · [镜像构建](docker.md) · [模块结构](architecture.md)

已有开发实例时，可以先独立调试前端。准备构建产物时，按前端、后端的顺序执行。只想制作镜像可直接阅读 [Dockerfile 构建指南](docker.md)。

## 环境与目录

| 路径 | 本文使用的环境 | 用途 |
| --- | --- | --- |
| [web](../../sinking-admin/web/) | Node.js 24 与 Yarn Classic 1.22 | 编译 Umi 页面，运行 TypeScript 检查 |
| [server](../../sinking-admin/server/go.mod) | Go 1.27.4 | 编译 HTTP 服务、业务模块和嵌入资源 |
| [build](../../sinking-admin/build/) | Docker BuildKit | 制作 Linux 镜像 |
| 已运行的开发实例 | MySQL 8.4、Redis 7 | 验证实际请求。仅编译时无需连接这两项服务 |

以下各节从仓库根目录开始。Consul 的 Umi 工程输出到 `web/dist`，Admin 则直接输出到 `server/public/dist`。请根据项目选用对应的构建命令。

## 构建管理页面

```bash
cd sinking-admin/web
yarn install --frozen-lockfile
yarn tsc --noEmit
yarn build
test -s ../server/public/dist/index.html
```

输出目录由 [config.ts](../../sinking-admin/web/config/config.ts) 指定。构建会覆盖占位首页，产物包含 `index.html`、JS 和样式资源。检查首页时还要确认它引用的 JS 文件确实存在。只编译仓库默认占位页也能构建 Go，但打开浏览器时不会出现完整后台。

## 编译后端

```bash
cd sinking-admin/server
go version
go build -mod=readonly -o server .
go vet -mod=readonly ./...
```

[public.go](../../sinking-admin/server/public/public.go) 在编译阶段嵌入静态资源，`server` 是当前系统可用的二进制文件。前端变动后需要重新编译后端。数据库表定义见 [建表脚本](../../sinking-admin/server/public/sql/install.sql)，编译过程不操作数据库。

## 连接已有开发环境

[defaultSettings.ts](../../sinking-admin/web/config/defaultSettings.ts) 的开发网关默认为 `http://127.0.0.1:1000`，生产构建使用当前站点。后端在其他地址时，先核对开发网关。两个应用的前端开发服务默认均使用端口 `9002`。

```bash
cd sinking-admin/web
yarn dev
```

打开 [开发后台](http://127.0.0.1:9002/#/admin/login) 或 [开发用户中心](http://127.0.0.1:9002/#/user/login)。在浏览器网络面板里核对 `/info` 的实际请求地址、状态和响应体。页面路径包含 `/#/`，接口地址中没有这一段。

## 检查站点和登录拦截

另开一个终端，在仓库根目录执行。第一条命令查看原始响应，第二条命令使用 [Python 标准库检查程序](examples/check.py) 检查三个只读接口。

```bash
curl -fsS http://127.0.0.1:1000/info
python3 doc/sinking-admin/examples/check.py http://127.0.0.1:1000
```

预期打印如下内容。

```text
/info  code=200
/enum  code=200
/admin/cron/list  code=403
```

最后一行表示未登录请求已被拦截。程序检查 JSON 业务码、站点标题和两个枚举分组。要继续验证已登录的权限、分页和 WebSocket，见 [接口示例](api.md)。

## 常见构建问题

| 现象 | 处理 |
| --- | --- |
| Go 提示找不到模块 | 检查当前目录包含 `sinking-admin/server/go.mod`，并核对 Go 版本 |
| Umi 提示 esbuild 平台不匹配 | 使用当前系统和 CPU 对应的 Node.js，在独立工作副本重新按锁文件获取依赖，避免跨平台复制 `node_modules` |
| 浏览器一直显示占位页 | 核对前端输出目录和 Go 编译顺序。打开开发服务器时也要核对端口是否为 9002 |
| 首页正常但接口请求失败 | 先用上面的脚本直连实际 API 地址，再核对开发网关或反向代理 |
