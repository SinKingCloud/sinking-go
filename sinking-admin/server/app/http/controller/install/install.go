package install

import (
	stdContext "context"
	"crypto/rand"
	"database/sql"
	"errors"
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
	"server/app/util/queue"
	"server/app/util/str"
	"server/bootstrap"
	"server/global"
	"server/public"

	"github.com/SinKingCloud/sinking-go/sinking-web"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/plugin/dbresolver"
)

// Install 首次安装完成后切换到业务路由。
func Install(stop <-chan struct{}, onSuccess func()) func(*context.Context) {
	var mu sync.Mutex
	var installed bool
	return func(c *context.Context) {
		var form config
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
		if form.DatabaseOnly || form.MysqlOnly {
			c.Error("安装时请提交完整配置")
			return
		}
		settings, err := form.settings()
		if err != nil {
			c.Error(err.Error())
			return
		}
		if form.QueueDriver == constant.DriverNats {
			if err := queue.TestNats(form.NatsHost, strconv.Itoa(form.NatsPort), form.NatsUser, form.NatsPwd); err != nil {
				c.Error(err.Error())
				return
			}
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

		ctx, cancel := stdContext.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()
		if err := form.loadDatabase(ctx); err != nil {
			c.Error(err.Error())
			return
		}
		db := global.App.Database.Db.WithContext(ctx).Clauses(dbresolver.Write)
		schema, err := public.Install.ReadFile("install/" + db.Name() + ".sql")
		if err != nil {
			c.Error("读取建表脚本失败")
			return
		}
		// PostgreSQL 建表可在事务内串行完成，MySQL 的 DDL 会隐式提交。
		// 菜单在后续管理员事务中写入，启动业务前必须先提交表结构。
		var menuSQL []string
		createTables := func(tx *gorm.DB) error {
			for statement := range strings.SplitSeq(string(schema), ";") {
				statement = strings.TrimSpace(statement)
				if statement == "" {
					continue
				}
				if strings.HasPrefix(statement, "INSERT INTO") {
					menuSQL = append(menuSQL, statement)
					continue
				}
				if err := tx.Exec(statement).Error; err != nil {
					return err
				}
			}
			return nil
		}
		if db.Name() == constant.DriverPostgres {
			err = db.Transaction(func(tx *gorm.DB) error {
				if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('sinking-admin:install'))").Error; err != nil {
					return err
				}
				return createTables(tx)
			})
		} else {
			err = createTables(db)
		}
		if err != nil {
			c.Error("初始化数据表失败，请检查数据库版本和建表权限")
			return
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
			if db.Name() == constant.DriverPostgres {
				// PostgreSQL 的 FOR UPDATE 无法锁住尚未创建的管理员。
				if err := tx.Exec("LOCK TABLE cloud_admins IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
					return errors.New("锁定管理员表失败")
				}
			}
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
				return errors.New("启动业务服务失败，请检查数据库表结构、Redis 和消息队列权限")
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
