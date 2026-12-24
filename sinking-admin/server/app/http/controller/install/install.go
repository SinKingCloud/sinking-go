package install

import (
	stdContext "context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"server/app/constant"
	"server/app/model"
	repositoryAdmin "server/app/repository/admin"
	"server/app/service"
	"server/app/util/context"
	"server/app/util/database"
	"server/app/util/str"
	"server/bootstrap"
	"server/global"
	"server/public"

	"github.com/SinKingCloud/sinking-go/sinking-web"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Install 首次安装完成后切换到业务路由。
func Install(stop <-chan struct{}, onSuccess func()) func(*context.Context) {
	var mu sync.Mutex
	var installed bool
	return func(c *context.Context) {
		var form struct {
			MysqlMaster string `json:"mysql_master" default:"" validate:"required" label:"MySQL主库地址"`
			MysqlSlave  string `json:"mysql_slave" default:"" label:"MySQL从库地址"`
			MysqlPort   int    `json:"mysql_port" default:"0" validate:"min=1,max=65535" label:"MySQL端口"`
			MysqlUser   string `json:"mysql_user" default:"" validate:"required" label:"MySQL用户名"`
			MysqlPwd    string `json:"mysql_pwd" default:"" label:"MySQL密码"`
			MysqlName   string `json:"mysql_name" default:"" validate:"required,max=64" label:"数据库名"`
			RedisHost   string `json:"redis_host" default:"" validate:"required" label:"Redis地址"`
			RedisPort   int    `json:"redis_port" default:"0" validate:"min=1,max=65535" label:"Redis端口"`
			RedisPwd    string `json:"redis_pwd" default:"" label:"Redis密码"`
			RedisDb     int    `json:"redis_db" default:"0" validate:"min=0" label:"Redis库号"`
			Account     string `json:"account" default:"" validate:"omitempty,alphanum,min=5,max=20" label:"登录账号"`
			Password    string `json:"password" default:"" validate:"omitempty,min=6,max=20" label:"初始密码"`
		}
		if ok, msg := c.ValidatorAll(&form); !ok {
			c.Error(msg)
			return
		}
		if !mu.TryLock() {
			c.Error("正在安装，请勿重复提交")
			return
		}
		defer mu.Unlock()
		if installed {
			c.Error("系统已安装")
			return
		}
		settings := map[string]any{
			constant.MysqlMaster: form.MysqlMaster,
			constant.MysqlSlave:  form.MysqlSlave,
			constant.MysqlPort:   form.MysqlPort,
			constant.MysqlUser:   form.MysqlUser,
			constant.MysqlPwd:    form.MysqlPwd,
			constant.MysqlName:   form.MysqlName,
			constant.RedisHost:   form.RedisHost,
			constant.RedisPort:   form.RedisPort,
			constant.RedisPwd:    form.RedisPwd,
			constant.RedisDb:     form.RedisDb,
		}
		for key, value := range settings {
			name := strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
			if env := os.Getenv(name); env != "" && env != fmt.Sprint(value) {
				c.Error(fmt.Sprintf("安装参数与环境变量 %s 不一致，请核对后重试", name))
				return
			}
		}
		schema, err := public.Install.ReadFile("install/install.sql")
		if err != nil {
			c.Error("读取建表脚本失败")
			return
		}
		if err := os.MkdirAll(constant.ServerDataPath, 0700); err != nil {
			c.Error("无法创建配置目录，请检查 data/server 目录权限")
			return
		}
		for key, value := range settings {
			global.App.Config.Set(key, value)
		}
		defer func() {
			if !installed {
				service.Close()
				_ = bootstrap.Close()
				for key := range settings {
					global.App.Config.Set(key, nil)
				}
			}
		}()

		// 先在同一目录写完临时文件，避免写入中断破坏原配置。
		file, err := os.CreateTemp(constant.ServerDataPath, ".install-*.yml")
		if err != nil {
			c.Error("保存配置失败，请检查配置目录权限")
			return
		}
		defer os.Remove(file.Name())
		if err := errors.Join(global.App.Config.WriteConfigTo(file), file.Sync(), file.Close()); err != nil {
			c.Error("保存配置失败，请检查磁盘空间和目录权限")
			return
		}

		if err := bootstrap.LoadCache(); err != nil {
			c.Error("Redis 连接或写入失败，请检查地址、端口、密码和库号")
			return
		}

		// 已有库直接复用业务连接，只有缺库时才单独连接首个主库建库。
		ctx, cancel := stdContext.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()
		if err := bootstrap.LoadDatabase(); err != nil {
			if dbErr, ok := errors.AsType[*mysql.MySQLError](err); !ok || dbErr.Number != 1049 {
				c.Error("连接 MySQL 失败，请检查主从地址、端口、账号密码和数据库权限")
				return
			}
			host, _, _ := strings.Cut(form.MysqlMaster, ",")
			master := database.NewMysql([]string{host}, nil, strconv.Itoa(form.MysqlPort), form.MysqlUser, form.MysqlPwd, "")
			defer master.Close()
			if master.DbError != nil {
				c.Error("连接 MySQL 主库失败，请检查主库配置")
				return
			}
			name := strings.ReplaceAll(form.MysqlName, "`", "``")
			// 多节点时也可能只有从库缺库，先确认主库是否需要建库。
			if err := master.Db.WithContext(ctx).Exec("USE `" + name + "`").Error; err != nil {
				if dbErr, ok := errors.AsType[*mysql.MySQLError](err); !ok || dbErr.Number != 1049 {
					c.Error("访问 MySQL 主库失败，请检查数据库权限")
					return
				}
				if master.Db.WithContext(ctx).Exec("CREATE DATABASE IF NOT EXISTS `"+name+"` CHARACTER SET utf8mb4").Error != nil {
					c.Error("创建数据库失败，请预先建库或授予建库权限")
					return
				}
			}
			if err = bootstrap.LoadDatabase(); err != nil {
				c.Error("初始化 MySQL 连接失败，请检查主从配置和数据库同步")
				return
			}
		}
		db := global.App.Database.Db.WithContext(ctx)
		// MySQL 建表会隐式提交，菜单数据留到管理员事务中写入。
		var menuSQL []string
		for _, statement := range strings.Split(string(schema), ";") {
			statement = strings.TrimSpace(statement)
			if statement == "" {
				continue
			}
			if strings.HasPrefix(statement, "INSERT INTO") {
				menuSQL = append(menuSQL, statement)
				continue
			}
			if err := db.Exec(statement).Error; err != nil {
				c.Error("初始化数据表失败，请检查 MySQL 版本和建表权限")
				return
			}
		}

		// 已有管理员保持不变，配置保存失败时回滚新建的管理员。
		var account, generatedPassword string
		repo := repositoryAdmin.NewRepository(global.App.Database)
		previous, err := os.ReadFile(constant.ConfFile)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			c.Error("读取原配置失败，请检查配置文件权限")
			return
		}
		published := false
		err = db.Transaction(func(tx *gorm.DB) error {
			// 多个实例同时安装时，按超级管理员主键串行初始化默认菜单。
			admin, err := repo.FindById(constant.SuperAdminUserId, tx.Clauses(clause.Locking{Strength: "UPDATE"}))
			if err != nil {
				return errors.New("查询超级管理员失败")
			}
			if admin == nil {
				if form.Account == "" {
					form.Account = "admin"
				}
				password := form.Password
				if password == "" {
					password = rand.Text()[:20]
				}
				hash := str.NewStringTool(password).GetPassword()
				if hash == "" {
					return errors.New("生成密码失败，请确认初始密码不超过72个字节")
				}
				err = repo.Create(&model.Admin{
					Id:       constant.SuperAdminUserId,
					Account:  form.Account,
					NickName: "超级管理员",
					Password: hash,
				}, tx)
				if err == nil {
					account = form.Account
					if form.Password == "" {
						generatedPassword = password
					}
				} else if admin, err = repo.FindById(constant.SuperAdminUserId, tx); err != nil || admin == nil {
					return errors.New("创建超级管理员失败，请检查账号是否已被占用")
				}
			}
			// 已有菜单或授权关系时，保留原有配置。
			var hasMenus bool
			if err := tx.Raw(`SELECT EXISTS (SELECT 1 FROM cloud_rbac_menus)
				OR EXISTS (SELECT 1 FROM cloud_rbac_menu_permissions)
				OR EXISTS (SELECT 1 FROM cloud_rbac_role_menus)`).Scan(&hasMenus).Error; err != nil {
				return errors.New("检查默认菜单失败")
			}
			if !hasMenus {
				for _, statement := range menuSQL {
					if err := tx.Exec(statement).Error; err != nil {
						return errors.New("初始化默认菜单失败，请检查数据库写入权限")
					}
				}
			}
			if err := bootstrap.Start(stop); err != nil {
				return errors.New("启动业务服务失败，请检查数据库表结构与 Redis 权限")
			}
			select {
			case <-stop:
				return errors.New("服务正在停止，请重启后再试")
			default:
			}
			if err := os.Rename(file.Name(), constant.ConfFile); err != nil {
				return errors.New("保存配置失败，请检查配置目录权限")
			}
			published = true
			return nil
		}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
		if err != nil {
			// 配置已替换但事务提交失败时，恢复安装前的配置。
			if published {
				var restoreErr error
				if previous == nil {
					restoreErr = os.Remove(constant.ConfFile)
				} else {
					restoreErr = os.WriteFile(constant.ConfFile, previous, 0600)
				}
				if restoreErr != nil {
					global.App.Log.Println("恢复原配置失败", restoreErr)
					c.Error("恢复原配置失败，请检查配置文件后再试")
					return
				}
			}
			c.Error(err.Error())
			return
		}
		installed = true
		global.App.Log.Println("安装完成，配置已保存到", constant.ConfFile)
		onSuccess()
		c.SuccessWithData("安装成功", sinking_web.H{
			"account":  account,
			"password": generatedPassword,
		})
	}
}
