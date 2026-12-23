# 参与贡献

[返回文档库](README.md) · [仓库首页](../README.md) · [MIT 许可证](../LICENSE)

## 报告问题

通过 [Issue](https://github.com/SinKingCloud/sinking-go/issues) 附上项目名称、操作系统、Go 版本、复现命令、预期结果和实际结果。前端问题可补充 Node.js 和 Yarn 版本，集群问题可写明实例数、启动顺序和共享存储。将密码、令牌和个人信息从日志中移除。

设计讨论可在 [Discussions](https://github.com/SinKingCloud/sinking-go/discussions) 发起。作者为 [SinKingCloud](https://github.com/SinKingCloud)，可通过 QQ 1178710004 和微信 `sinking-cloud` 联系。

## 本地验证并提交变更

1. Fork 仓库，克隆自己的副本并创建分支。示例分支名为 `docs/quickstart`。
2. 进入修改的 Go 模块，在包含 `go.mod` 的目录运行以下检查。
3. 如果修改了接口或示例，在 [示例索引](examples.md) 找到对应命令并验证。把说明写进本目录，由项目 README 链接过来。
4. 推送分支并创建 Pull Request，写清变更范围和验证结果。

```bash
go build -o /dev/null ./...
go vet ./...
go test ./...
```

仓库包含多个独立模块。可在 `sinking-web`、`sinking-websocket`、`sinking-consul/client`、`sinking-consul/server`、`sinking-admin/server` 下分别执行检查。没有测试文件的包只会参与编译。涉及运行数据时，使用临时工作目录和独立测试库。

在 `sinking-consul/client` 中，集成测试会连接配置的集群并持续运行一小时。只检查编译时，将最后一条命令换成 `go test -run '^$' ./...`。
