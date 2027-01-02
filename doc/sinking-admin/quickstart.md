# 编译、网页安装与接口检查

[Admin 目录](README.md) · [镜像构建](docker.md) · [模块结构](architecture.md)

已有二进制文件时，直接从[首次网页安装](#首次网页安装)开始。从源码构建时，先编译前端，再编译后端。制作镜像请看 [Dockerfile 构建指南](docker.md)。

## 环境与目录

| 路径 | 本文使用的环境 | 用途 |
| --- | --- | --- |
| [web](../../sinking-admin/web/) | Node.js 24 与 Yarn Classic 1.22 | 编译 Umi 页面，运行 TypeScript 检查 |
| [server](../../sinking-admin/server/go.mod) | Go 1.27.4 | 编译 HTTP 服务、业务模块和嵌入资源 |
| [build](../../sinking-admin/build/) | Docker BuildKit | 制作 Linux 镜像 |
| 数据库 | MySQL 或 PostgreSQL | 保存业务数据，两者均支持主从读写分离 |
| 缓存 | Redis | 保存缓存、分布式锁和 WebSocket 路由 |
| 消息队列 | Redis 或 NATS JetStream | 默认复用缓存的 Redis 连接。选择 NATS 时需额外启用 JetStream |

以下各节从仓库根目录开始。

## 构建管理页面

```bash
cd sinking-admin/web
yarn install --frozen-lockfile
yarn tsc --noEmit
yarn build
mkdir -p ../server/public/dist
cp -R dist/. ../server/public/dist/
test -s ../server/public/dist/index.html
ls ../server/public/dist/umi.*.js
test -s ../server/public/install/index.html
test -s ../server/public/install/mysql.sql
test -s ../server/public/install/postgres.sql
```

[Umi](../../sinking-admin/web/config/config.ts) 将管理页面输出到 `web/dist`。上面的 `cp` 命令把构建产物复制到 `server/public/dist`，覆盖仓库中的占位首页。安装页和建表脚本单独存放在 [server/public/install](../../sinking-admin/server/public/install/)，替换 `dist` 时会保留这些文件。

## 编译后端

```bash
cd sinking-admin/server
go version
go build -mod=readonly -o server .
go vet -mod=readonly ./...
```

[public.go](../../sinking-admin/server/public/public.go) 在编译时嵌入 `dist` 和 `install` 两个目录。安装程序根据数据库驱动读取 [mysql.sql](../../sinking-admin/server/public/install/mysql.sql) 或 [postgres.sql](../../sinking-admin/server/public/install/postgres.sql)。修改页面或脚本后需要重新编译后端。编译过程不操作数据库。

## 首次网页安装

准备好数据库和 Redis，在服务端目录启动程序。使用默认组合时可选 MySQL 8.4 和 Redis 7。使用 Redis 队列需要 Redis 6.2 或更高版本。选择 NATS 队列时仍需 Redis。

```bash
cd sinking-admin/server
./server run
```

首次启动可以不创建配置文件，也可以[只配置监听地址和端口](operations.md#配置从哪里读)。程序检查所选数据库的主库地址（默认 `mysql.master`，选择 PostgreSQL 时为 `postgres.master`）和 `redis.host`。缺少任一地址时只开放安装页面和安装接口。若已通过文件或环境变量提供两个地址，服务会直接启动业务，不执行建表脚本。

1. 在本机打开[服务首页](http://127.0.0.1:1000/)进入安装页面。远程安装请使用 HTTPS 或可信隧道。首次安装无需登录，任何能访问安装页的人都能提交配置，请在安装完成后再对外开放服务。
2. 选择 **MySQL**（默认端口 `3306`，用户名 `root`）或 **PostgreSQL**（默认端口 `5432`，用户名 `postgres`），填写主库地址、库名和凭据。库名默认 `sinking_admin`，单库可留空从库。点击**下一步**检查主库和已配置的从库。目标库不存在时，安装账号需要建库权限，PostgreSQL 还需能连接维护库 `postgres`。也可预先建好空库，授予账号建表和读写权限。
3. 填写 **Redis** 地址、端口、密码和库号。本机示例为 `127.0.0.1`、`6379`、空密码、库号 `0`。消息队列选 **Redis** 时共用上述连接。选 **NATS JetStream** 时另填 NATS 地址、端口（默认 `4222`）及认证信息。使用令牌时用户名留空，将令牌填入密码框。点击**下一步**检查数据库、缓存和所选队列，成功后进入管理员设置。
4. 设置**超级管理员**账号和初始密码。账号默认 `admin`，可使用 5 至 20 位英文字母或数字。密码可填 6 至 20 个字符，最多 72 字节，留空则自动生成。接入已有超级管理员的数据库时，会保留原账号和密码。
5. 点击**开始安装**。服务检查连接、创建数据表并初始化业务服务。**自动生成的密码只显示一次**，保存后点击[登录后台](http://127.0.0.1:1000/#/admin/login)，输入超级管理员账号和密码。

两次[连接测试](routes.md#安装接口)都不会建库、建表或保存配置。地址需从 Admin 进程所在的环境访问，容器内的 `127.0.0.1` 指向容器自身。[节点配置示例](operations.md#数据库缓存和队列配置)展示了主从和多节点 NATS 的填写方式。

安装成功后，服务将配置保存到 `data/server/application.yml`，关闭安装入口并在同一端口提供业务接口，无需重启。安装失败时按页面提示修正后重试，已创建的表会保留。

全新安装后，超级管理员可以看到「网站管理」和「系统管理」两个[默认菜单目录](architecture.md#默认菜单)。要给员工开放用户列表，可在「系统管理 → 角色管理」创建角色，勾选「网站管理 → 用户管理 → 用户列表」控件，再到「员工管理」为员工分配该角色。

若提交后连接中断，先刷新首页确认安装结果。若已进入业务页面但未收到随机密码，请在服务的工作目录执行 `./server pwd` 重置超级管理员密码。

[安装页面](../../sinking-admin/server/public/install/index.html)只在安装期间通过首页 `/` 提供。如果进入系统后只看到占位首页，请按上面的步骤先[构建并复制管理页面](#构建管理页面)，再[编译后端](#编译后端)并重启服务。保留原工作目录和配置文件即可，无需重复安装。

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
