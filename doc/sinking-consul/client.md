# Go 客户端

[返回 Consul 目录](README.md) · [示例源码](examples/main.go) · [客户端源码](../../sinking-consul/client/) · [HTTP 接口](api.md)

客户端是独立 Go 模块，声明的 Go 版本为 1.23.3。服务端的编译要求另见 [首次启动](quickstart.md)。本页前两个示例使用 [示例模块](examples/go.mod)，已通过相对路径引用仓库中的客户端。

## 离线解析一份 YAML

从 `sinking-go` 仓库根目录运行，无需启动注册中心。

```bash
cd doc/sinking-consul/examples
go run .
```

预期输出如下。

```text
port=8100 timeout=2s enabled=true regions=[east west] ports=[8100 8101]
```

示例中的 YAML 与 [控制台发布示例](operations.md) 一致。读取某个值时，嵌套键用英文句点分隔，数组下标从 0 开始。

```go
p, err := client.NewConfigParser("http:\n  port: 8100\n  timeout: 2s\nregions: [east, west]\n", "yaml")
if err != nil {
    return err
}
if !p.IsSet("http.port") || p.GetInt("http.port") <= 0 {
    return errors.New("请设置有效的 http.port")
}
fmt.Println(p.GetInt("http.port"), p.GetDuration("http.timeout"), p.GetString("regions[0]"))
// 8100 2s east
```

以上片段放入返回 `error` 的函数中。完整可运行程序见 [main.go](examples/main.go)。

## 注册、发现和一次真实的 RPC

先完成 [单节点部署](quickstart.md)，确认同一终端的 `AUTH_TOKEN` 与中心配置一致。在示例目录执行。

```bash
go run . -servers 127.0.0.1:5678
```

程序在本机分配一个可用端口，启动 HTTP 服务。它用 `local-demo` 分组向注册中心上报地址，再调用自身注册的 `greet` 方法。已发布 `catalog.yaml` 时，输出类似下面的结果。端口由操作系统分配。

```text
center=127.0.0.1:5678 service=echo-54321 address=127.0.0.1:54321
你好，小林
port=8100 timeout=2s enabled=true regions=[east west] ports=[8100 8101]
```

还没发布配置时，最后一行显示 `catalog.yaml 暂不可用`。要保持注册并观察修改，使用 `-watch`，按 Ctrl+C 结束。多个中心的地址用英文逗号分隔。

```bash
go run . -servers 127.0.0.1:5678 -watch
```

如果使用 [双节点实验](cluster.md)，改用下面的参数。

```bash
go run . -servers 127.0.0.1:15678,127.0.0.1:15679 -watch
```

示例每次使用独立的本地服务名，便于多次运行。服务停止时客户端会停止续报，注册记录随后由中心标记离线。在自己的常驻服务里，应使用固定服务名和可供调用方实际访问的监听地址。

## 在自己的 Go 项目使用

如果应用与本仓库并列放置，目录分别为 `my-app/` 和 `sinking-go/`，在已有 `go.mod` 的 `my-app/` 中执行下列命令。将导入语句与代码写入应用后，再运行 `go mod tidy`。

```bash
go mod edit -replace=github.com/SinKingCloud/sinking-go/sinking-consul/client=../sinking-go/sinking-consul/client
go get github.com/SinKingCloud/sinking-go/sinking-consul/client
```

发布构建时也可以让 Go 模块直接依赖团队选定的版本，无需本地 `replace`。导入路径和模块信息见 [client/go.mod](../../sinking-consul/client/go.mod)。

```go
import "github.com/SinKingCloud/sinking-go/sinking-consul/client"
```

### 连接生命周期

`NewClient` 的参数依次为注册中心地址列表、所属分组、当前业务服务名、当前实例对外地址和 API 令牌。假设当前应用的 HTTP 端口已经监听，下面的函数负责在进程存活期间保持注册。

```go
func register(ctx context.Context, addr string) error {
    token := os.Getenv("AUTH_TOKEN")
    if token == "" {
        return errors.New("请设置 AUTH_TOKEN")
    }
    cli := client.NewClient(
        []string{"127.0.0.1:5678"},
        "local-demo", "catalog", addr, token,
    )
    if err := cli.Connect(); err != nil {
        return err
    }
    defer cli.Close()

    fmt.Println("当前注册中心", cli.GetServer())
    <-ctx.Done()
    return nil
}
```

此片段还需要导入 `context`、`errors`、`fmt`、`os`。调用方负责取消 `ctx`。应用一般在启动时创建并复用一个客户端，结束时调用一次 `Close`。

1. `Connect()` 首先通过 `/api/cluster/testing` 选择中心，再尝试注册、同步服务和同步配置。探测成功不代表三项首次同步都已完成，请检查实际需要的服务和配置。
2. 后台分别每 5 秒续报心跳、同步服务和同步配置。读取方法查询内存，网络暂时中断时可能仍读到上次成功的结果。
3. 客户端根据分组、服务名和实例地址选择探测起点，遇到网络请求错误时尝试切换到其他候选中心。每个请求的 HTTP 超时是 10 秒。`GetServer()` 返回当前选中地址。
4. `Close()` 取消请求并等待后台任务退出，清空本地缓存。重复连接正在运行的客户端或关闭未启动的客户端会返回错误。

注册中心地址支持 `host:port`、`http://host:port` 和 `https://域名`。省略协议时默认使用 HTTP。通过 HTTPS 反向代理访问注册中心时，直接填写完整的 HTTPS 地址，例如 `[]string{"https://consul.example.com"}`。

注册中心和业务 RPC 分别使用各自地址中的协议。两者使用 HTTPS 时，SDK 都会校验证书链和主机名。使用私有 CA 时，请在运行 SDK 的机器或容器中信任该 CA 的根证书。

### 发现一个服务

下面的代码片段假设已连接的 `cli` 与目标服务都在 `local-demo` 分组，且至少有一个名为 `catalog` 的可用实例。

```go
node, err := cli.GetService("catalog", client.Poll)
if err != nil {
    return err
}
fmt.Println(node.Address)
```

| 目的 | 调用 | 注意事项 |
| --- | --- | --- |
| 轮询 | `cli.GetService("catalog", client.Poll)` | 每个服务名单独计数 |
| 随机选择 | `cli.GetService("catalog", client.Rand)` | 每次返回一个实例 |
| 按键选择 | `cli.GetService("catalog", client.Hash, "order-42")` | 键不能为空。节点数量或顺序变化后，同一个键可能命中其他实例 |
| 取某个服务全部可用节点 | `cli.GetServiceNodes("catalog")` | 服务不在缓存中时返回错误 |
| 获取所在分组全部可用节点 | `cli.GetAllService()` | 结果为空时返回错误 |

`Node` 包含 `Group`、`Name`、`Address`、`OnlineStatus`、`Status` 和 `LastHeart`。请把返回的节点指针当作只读数据。客户端按注册信息选择实例，业务调用还要独立处理连接失败和超时。

### 读取远端配置

```go
cfg, err := cli.GetConfig("catalog.yaml")
if err != nil {
    return err
}
fmt.Println(cfg.GetInt("http.port"), cfg.GetDuration("http.timeout"))
```

`GetConfig` 按精确名称查询当前分组。`GetAllConfigs()` 返回解析器切片。后台配置变更成功解析后，SDK 会在原有解析器上更新内容。首次拉到的无效文档会被跳过，已有文档出现解析错误时保留上一次成功的值。配置暂停或删除后，新的 `GetConfig` 调用会返回错误，之前保存的指针仍可能读到旧值。因此需要跟随启停状态的业务应像示例一样重新查询。

| 类型 | 读取方法或写法 |
| --- | --- |
| 原文与格式 | `GetRawContent()`、`GetFormat()` |
| 字符串、布尔 | `GetString("http.host")`、`GetBool("http.enabled")` |
| 整数、浮点 | `GetInt`、`GetInt64`、`GetUint`、`GetUint64`、`GetFloat64` |
| 时间、时长 | `GetTime`、`GetDuration`。时长请写 `2s`、`500ms` 或 `5m` 等带单位的字符串 |
| 列表 | `GetSlice`、`GetStringSlice("regions")`、`GetIntSlice("ports")` |
| 对象 | `GetMap("http")`、`GetStringMap`、`GetStringMapString` |
| 路径与缓存 | `IsSet` 检查路径。`EnableCache(false)` 关闭值缓存，`InvalidateCache()` 清空值缓存 |

[解析器](../../sinking-consul/client/parser.go) 支持 JSON、YAML、TOML、INI、Properties 和 Text。对于纯文本，使用 `GetString("content")` 或 `GetRawContent()`。本地解析器接受 `yml` 别名，后台类型请填写 `yaml`。路径缺失或转换失败时许多读取方法返回类型零值，关键项需要额外校验。`UpdateConfig` 只更新本地解析器，发布配置应使用控制台。

### 自定义 RPC

在提供方把 `RpcHandle()` 挂到 `http.ServeMux`，请求由 Go 标准库 HTTP 服务处理。示例的处理函数接收一个字符串。

```go
cli.RpcRegister("greet", func(params json.RawMessage) (interface{}, error) {
    var name string
    if err := json.Unmarshal(params, &name); err != nil {
        return nil, err
    }
    return "你好，" + name, nil
})
mux.Handle("/rpc", cli.RpcHandle())
```

调用方可以在另一个服务进程内。假设提供方的注册名是 `catalog`，下面通过分组内的地址直接请求提供方。

```go
var reply string
if err := cli.RpcCall("catalog", "greet", "小林", &reply, "rpc", client.Hash, "order-42"); err != nil {
    return err
}
fmt.Println(reply)
```

可选参数依次是路径、选择策略、哈希键。SDK 会拼接 `节点地址 + "/" + 路径`，所以传 `"rpc"`。省略路径时请求根路径，默认策略是轮询。返回值请传可写指针，不需要返回值时可传 `nil`。RPC 通过 HTTP POST 发送 `action` 和 `params`，调用方和提供方使用匹配的 `token`。详见 [RPC 实现](../../sinking-consul/client/rpc.go)。
