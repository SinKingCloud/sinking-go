package queue

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"server/app/constant"
	"server/app/util/str"
	"server/global"

	"github.com/nats-io/nats.go"
)

// natsConfig 安装检测和业务启动共用连接参数，凭据单独传给客户端。
func natsConfig(host, port, user, pwd string) (string, nats.Option, error) {
	if port == "" {
		port = "4222"
	}
	addrs := str.NewStrTool().HostPorts(strings.Split(host, ","), port)
	if len(addrs) == 0 {
		return "", nil, errors.New("请填写 NATS 地址")
	}
	for i, addr := range addrs {
		h, p, err := net.SplitHostPort(addr)
		if err != nil || h == "" || strings.ContainsAny(h, " /@?#%\\\t\n\r") || strings.Contains(h, ":") && net.ParseIP(h) == nil {
			return "", nil, errors.New("NATS 地址格式错误")
		}
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return "", nil, errors.New("NATS 端口应为 1 到 65535 之间的整数")
		}
		addrs[i] = "nats://" + addr
	}
	var auth nats.Option
	if user != "" {
		auth = nats.UserInfo(user, pwd)
	} else if pwd != "" {
		auth = nats.Token(pwd)
	}
	return strings.Join(addrs, ","), auth, nil
}

// TestNats 只查询 JetStream 账户信息，不创建消息流或消费者。
func TestNats(host, port, user, pwd string) error {
	url, auth, err := natsConfig(host, port, user, pwd)
	if err != nil {
		return err
	}
	nc, err := nats.Connect(url, auth)
	if err != nil {
		return errors.New("无法连接 NATS，请检查地址、端口和凭据")
	}
	defer nc.Close()
	js, err := nc.JetStream(nats.MaxWait(3 * time.Second))
	if err != nil {
		return err
	}
	if _, err = js.AccountInfo(); err != nil {
		return errors.New("NATS JetStream 不可用，请检查是否已启用并授权")
	}
	return nil
}

// New 按配置创建队列客户端，默认使用 Redis。
func New() (Queue, error) {
	switch strings.ToLower(strings.TrimSpace(global.App.GetConfig(constant.QueueDriver))) {
	case "", constant.DriverRedis:
		if global.App.Redis == nil {
			return nil, errors.New("Redis 缓存未初始化")
		}
		return RegisterRedisQueueClient(global.App.Redis.GetClient())
	case constant.DriverNats:
		url, auth, err := natsConfig(
			global.App.GetConfig(constant.NatsHost),
			global.App.GetConfig(constant.NatsPort),
			global.App.GetConfig(constant.NatsUser),
			global.App.GetConfig(constant.NatsPwd),
		)
		if err != nil {
			return nil, err
		}
		return RegisterNatsQueueClient(url, auth)
	default:
		return nil, errors.New("不支持的消息队列驱动")
	}
}
