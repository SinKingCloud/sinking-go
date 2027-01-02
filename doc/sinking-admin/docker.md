# 构建 Sinking-Admin 镜像

[Admin 目录](README.md) · [Dockerfile](../../sinking-admin/build/Dockerfile) · [构建文件筛选规则](../../sinking-admin/build/Dockerfile.dockerignore)

构建产物是包含 Go 服务和嵌入页面的 Linux 镜像。准备支持 BuildKit 的 Docker 和可访问镜像仓库、Go 模块及 Alpine 包仓库的网络环境。构建完整管理页面还需要 Node.js 和 Yarn Classic。

## 1. 准备前端资源

从仓库根目录执行。若已有可用的 `server/public/dist` 产物，直接进入第 2 步。

```bash
cd sinking-admin
(cd web && yarn install --frozen-lockfile && yarn build)
mkdir -p server/public/dist
cp -R web/dist/. server/public/dist/
test -s server/public/dist/index.html
ls server/public/dist/umi.*.js
test -s server/public/install/index.html
test -s server/public/install/mysql.sql
test -s server/public/install/postgres.sql
```

[`yarn build`](../../sinking-admin/web/package.json) 生成 `web/dist`，随后执行 `cp` 将产物复制到 `server/public/dist`。Go 在[编译时](../../sinking-admin/server/public/public.go)分别嵌入该目录和 [server/public/install](../../sinking-admin/server/public/install/) 中的安装页与建表脚本。跳过前端构建或复制步骤时，安装页仍可使用，安装后的管理首页则是占位页。

## 2. 构建镜像

在 `sinking-admin` 目录执行以下命令，默认使用当前 Docker 构建器的平台。

```bash
docker build -f build/Dockerfile -t sinking-admin:local .
```

也可以从**仓库根目录**执行等价命令。最后一个参数指定构建上下文，Dockerfile 中的 `COPY server/` 相对于这个目录查找源码。

```bash
docker build -f sinking-admin/build/Dockerfile -t sinking-admin:local sinking-admin
```

如果开发机和目标服务器架构不同，在 `sinking-admin` 目录按目标平台选择其中一条命令。跨平台执行 Alpine 构建步骤需要支持目标架构的构建器或模拟环境。

```bash
docker build --platform linux/amd64 -f build/Dockerfile -t sinking-admin:amd64 .
docker build --platform linux/arm64 -f build/Dockerfile -t sinking-admin:arm64 .
```

编译阶段使用 Go 1.27.4 和 `CGO_ENABLED=0`，先按 `go.mod` 和 `go.sum` 下载依赖，再编译服务。构建上下文排除了 `server/data`、`server/runtime` 和前端依赖目录。最终镜像基于 Alpine，包含 Bash、CA 证书和上海时区数据。

## 3. 检查构建结果

```bash
docker image ls sinking-admin
docker image inspect sinking-admin:local \
  --format '{{.Os}}/{{.Architecture}} {{.Config.WorkingDir}} {{json .Config.Cmd}}'
```

在 Linux ARM64 目标下，预期输出为 `linux/arm64 /app ["./sinking-admin","run"]`。构建指定平台时，将命令中的 `local` 换成对应的 `amd64` 或 `arm64` 标签。检查镜像元数据无需启动容器。
