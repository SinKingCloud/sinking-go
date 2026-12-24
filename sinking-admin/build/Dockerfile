FROM --platform=$BUILDPLATFORM golang:1.27.4 AS builder

WORKDIR /app

# 先下载依赖，修改业务代码或前端资源时复用缓存
COPY server/go.mod server/go.sum ./
RUN go mod download

# 编译服务并嵌入 server/public 下的 dist 和 install 资源
COPY server/ ./
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -mod=readonly -trimpath -o sinking-admin .

FROM alpine:latest

# 计划任务使用 Bash，外部 HTTPS 请求需要系统证书
RUN apk add --no-cache bash ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone && \
    addgroup -S -g 10001 admin && \
    adduser -S -u 10001 -G admin admin && \
    mkdir -p /app/data /app/runtime && \
    chown admin:admin /app/data /app/runtime

WORKDIR /app
COPY --from=builder /app/sinking-admin .
USER admin
EXPOSE 1000
CMD ["./sinking-admin", "run"]
