package global

import (
	"net"
	"os"
	"strconv"
	"strings"

	"server/app/constant"
)

// GetConfig 优先读取环境变量，缺少配置时使用调用方的默认值。
func (a *Application) GetConfig(key string, fallback ...string) string {
	if value := os.Getenv(strings.ToUpper(strings.ReplaceAll(key, ".", "_"))); value != "" {
		return value
	}
	if len(fallback) > 0 && !a.Config.IsSet(key) {
		return fallback[0]
	}
	return a.Config.GetString(key)
}

// IsDebug 是否为调试模式。
func (a *Application) IsDebug() bool {
	return a.GetConfig(constant.ServerMode) == "dev"
}

// ServerAddr 获取服务监听地址。
func (a *Application) ServerAddr() string {
	host := a.GetConfig(constant.ServerHost)
	port, _ := strconv.Atoi(a.GetConfig(constant.ServerPort))
	if host == "" {
		host = "0.0.0.0"
	}
	if port <= 0 {
		port = 1000
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}
