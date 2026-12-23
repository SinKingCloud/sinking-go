package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"server/app/constant"
	"server/global"

	"github.com/spf13/viper"
)

func LoadConf() error {
	if global.App.Config != nil {
		return nil
	}
	config := viper.New()
	config.SetDefault(constant.ServerMode, "release")
	config.SetDefault(constant.ServerHost, "0.0.0.0")
	config.SetDefault(constant.ServerPort, 5678)
	config.SetConfigFile(constant.ConfFile)
	config.SetConfigType("yaml")
	if err := config.ReadInConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}
	config.AutomaticEnv()
	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	keys := []string{
		constant.ServerPort,
		constant.ServerHost,
		constant.ServerMode,
		constant.AuthAccount,
		constant.AuthPassword,
		constant.AuthApiToken,
		constant.AuthExpire,
		constant.ClusterLocal,
		constant.ClusterNodes,
	}
	for _, key := range keys {
		_ = config.BindEnv(key)
	}
	global.App.SetConfig(config)
	return nil
}
