# 构建 Sinking-Consul 镜像

[Consul 文档](README.md) · [源码启动](quickstart.md) · [集群配置](cluster.md) · [Dockerfile](../../sinking-consul/build/Dockerfile)

下面构建带管理页面的镜像。需要 Docker、Node.js 和 Yarn Classic。构建机要能拉取 Go、Alpine 基础镜像并下载 Go 依赖。当前 Dockerfile 固定为 `linux/amd64`，在 ARM 机器上需要 Docker 环境具备该平台的构建和运行能力。

## 1. 准备页面

从仓库根目录开始，后续命令在同一终端执行。Consul 的 [Umi 配置](../../sinking-consul/web/config/config.ts) 将产物写到 `web/dist`。Go 编译时嵌入 [server/public/dist](../../sinking-consul/server/public/public.go)，所以需要先复制文件。下面的命令会用构建产物替换该目录中的同名文件。需要保留源码中的占位首页时，请在单独的工作副本构建。

```bash
cd sinking-consul
(cd web && yarn install --frozen-lockfile && yarn build)
mkdir -p server/public/dist
cp -R web/dist/. server/public/dist/
```

只验证 HTTP 接口时可跳过前端构建和复制，在 `sinking-consul` 目录继续。此时镜像里是仓库自带的占位页。

## 2. 构建镜像

```bash
docker build --platform linux/amd64 -f build/Dockerfile -t sinking-consul:local .
```

最后的 `.` 把当前的 `sinking-consul` 目录作为构建上下文。`COPY ./server/ ./` 相对于这个目录取文件。也可以直接在**仓库根目录**运行等价命令，任选其一。

```bash
docker build --platform linux/amd64 -f sinking-consul/build/Dockerfile \
  -t sinking-consul:local sinking-consul
```

[构建忽略规则](../../sinking-consul/build/Dockerfile.dockerignore) 只选取 Go 模块、程序入口、源码和嵌入资源。本地 SQLite 文件、配置和日志不参与构建。修改前端后要重新复制页面并构建镜像。

## 3. 检查构建产物

```bash
docker image inspect sinking-consul:local \
  --format '{{.Os}}/{{.Architecture}} {{.Config.WorkingDir}} {{json .Config.Cmd}}'
```

预期显示 `linux/amd64 /app ["./sinking-consul","run"]`。镜像对外声明端口 `5678`。

| 构建现象 | 检查方法 |
| --- | --- |
| 找不到 `server` | 确认构建上下文是 `sinking-consul`，`-f` 单独指向 `build/Dockerfile` |
| 拉取基础镜像超时 | 检查 Docker 的镜像仓库网络和代理，以及 `golang:1.26` 和 `alpine:latest` 的可用性 |
| 镜像内只有占位页面 | 核对 `server/public/dist/index.html` 与 JS 资源，确认在构建镜像之前已复制前端产物 |
| 编译依赖下载失败 | 区分镜像仓库与 Go 模块代理。Dockerfile 在构建阶段使用 `GOPROXY=https://goproxy.cn` |
