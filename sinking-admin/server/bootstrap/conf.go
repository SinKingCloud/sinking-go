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

// LoadConf 加载本地配置。首次运行只保存默认值，环境变量仅覆盖当前进程。
func LoadConf() error {
	if global.App.Config != nil {
		return nil
	}
	config := viper.New()
	config.SetDefault(constant.ServerMode, "release")
	config.SetDefault(constant.ServerHost, "0.0.0.0")
	config.SetDefault(constant.ServerPort, 1000)
	config.SetDefault(constant.MysqlMaster, "127.0.0.1")
	config.SetDefault(constant.MysqlSlave, "")
	config.SetDefault(constant.MysqlPort, 3306)
	config.SetDefault(constant.MysqlUser, "root")
	config.SetDefault(constant.MysqlPwd, "")
	config.SetDefault(constant.MysqlName, "sinking_admin")
	config.SetDefault(constant.RedisHost, "127.0.0.1")
	config.SetDefault(constant.RedisPort, 6379)
	config.SetDefault(constant.RedisPwd, "")
	config.SetDefault(constant.RedisDb, 0)
	config.SetConfigFile(constant.ConfFile)
	config.SetConfigType("yaml")
	config.SetConfigPermissions(0600)
	if err := config.ReadInConfig(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("读取配置文件失败: %w", err)
		}
		if err = os.MkdirAll(constant.ServerDataPath, 0700); err != nil {
			return err
		}
		if err = config.SafeWriteConfigAs(constant.ConfFile); err != nil {
			// 其他进程可能在检查文件和创建文件之间已写入配置。
			var exists viper.ConfigFileAlreadyExistsError
			if !errors.Is(err, os.ErrExist) && !errors.As(err, &exists) {
				return fmt.Errorf("保存配置文件失败: %w", err)
			}
			if err = config.ReadInConfig(); err != nil {
				return err
			}
		}
	}
	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	config.AutomaticEnv()
	global.App.SetConfig(config)
	return nil
}
