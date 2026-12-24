package bootstrap

import (
	"errors"
	"fmt"
	"os"

	"server/app/constant"
	"server/global"

	"github.com/spf13/viper"
)

// LoadConf 加载可选本地配置，缺失时使用默认值，不创建目录或文件。
func LoadConf() error {
	if global.App.Config != nil {
		return nil
	}
	config := viper.New()
	config.SetDefault(constant.ServerMode, "release")
	config.SetDefault(constant.ServerHost, "0.0.0.0")
	config.SetDefault(constant.ServerPort, 1000)
	config.SetConfigFile(constant.ConfFile)
	config.SetConfigType("yaml")
	config.SetConfigPermissions(0600)
	if err := config.ReadInConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}
	global.App.SetConfig(config)
	return nil
}
