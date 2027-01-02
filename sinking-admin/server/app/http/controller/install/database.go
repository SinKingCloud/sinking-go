package install

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"server/app/constant"
	"server/app/util/database"
	"server/bootstrap"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// databaseMissing 只在数据库不存在时尝试建库，认证和网络错误直接返回。
func databaseMissing(err error) bool {
	if e, ok := errors.AsType[*mysql.MySQLError](err); ok {
		return e.Number == 1049
	}
	e, ok := errors.AsType[*pgconn.PgError](err)
	return ok && e.Code == "3D000"
}

// testDatabase 逐个检查主从节点，不修改目标数据库。
func (f *config) testDatabase() (bool, error) {
	open := database.NewMysql
	master, slave, port, user, pwd, name := f.MysqlMaster, f.MysqlSlave, f.MysqlPort, f.MysqlUser, f.MysqlPwd, f.MysqlName
	if f.DatabaseDriver == constant.DriverPostgres {
		open = bootstrap.OpenPostgres
		master, slave, port, user, pwd, name = f.PostgresMaster, f.PostgresSlave, f.PostgresPort, f.PostgresUser, f.PostgresPwd, f.PostgresName
	}
	hosts := strings.Split(master, ",")
	if slave != "" {
		hosts = append(hosts, strings.Split(slave, ",")...)
	}
	missing := false
	for i, host := range hosts {
		db := open([]string{host}, nil, strconv.Itoa(port), user, pwd, name)
		_ = db.Close()
		if db.DbError != nil && !databaseMissing(db.DbError) {
			return false, errors.New("数据库连接失败，请检查主从地址、端口、账号密码和数据库权限")
		}
		if i > 0 && missing != (db.DbError != nil) {
			return false, errors.New("各节点的数据库状态不一致，请检查主从同步")
		}
		missing = db.DbError != nil
	}
	return missing, nil
}

// loadDatabase 已有库直接复用业务连接，缺库时只在首个主库建库。
func (f *config) loadDatabase(ctx context.Context) error {
	if err := bootstrap.LoadDatabase(); err == nil {
		return nil
	} else if !databaseMissing(err) {
		return errors.New("数据库连接失败，请检查主从地址、端口、账号密码和数据库权限")
	}

	// 连接池返回的缺库错误也可能来自从库，确认各节点状态后再建库。
	missing, err := f.testDatabase()
	if err != nil {
		return err
	}
	if missing && f.DatabaseDriver == constant.DriverPostgres {
		host, _, _ := strings.Cut(f.PostgresMaster, ",")
		master := bootstrap.OpenPostgres([]string{host}, nil, strconv.Itoa(f.PostgresPort), f.PostgresUser, f.PostgresPwd, "postgres")
		defer master.Close()
		if master.DbError != nil {
			return errors.New("连接 PostgreSQL 维护库 postgres 失败，请预先建库或检查权限")
		}
		name := pgx.Identifier{f.PostgresName}.Sanitize()
		if err := master.Db.WithContext(ctx).Exec("CREATE DATABASE " + name).Error; err != nil {
			// 并发建库可能返回重名或目录唯一键冲突，随后重新连接确认。
			if e, ok := errors.AsType[*pgconn.PgError](err); !ok || (e.Code != "42P04" && e.Code != "23505") {
				return errors.New("创建 PostgreSQL 数据库失败，请预先建库或授予建库权限")
			}
		}
	} else if missing {
		host, _, _ := strings.Cut(f.MysqlMaster, ",")
		master := database.NewMysql([]string{host}, nil, strconv.Itoa(f.MysqlPort), f.MysqlUser, f.MysqlPwd, "")
		defer master.Close()
		if master.DbError != nil {
			return errors.New("连接 MySQL 主库失败，请检查主库配置")
		}
		name := strings.ReplaceAll(f.MysqlName, "`", "``")
		if err := master.Db.WithContext(ctx).Exec("CREATE DATABASE IF NOT EXISTS `" + name + "` CHARACTER SET utf8mb4").Error; err != nil {
			return errors.New("创建 MySQL 数据库失败，请预先建库或授予建库权限")
		}
	}
	if err := bootstrap.LoadDatabase(); err != nil {
		return errors.New("初始化数据库连接失败，请检查主从配置和数据库同步")
	}
	return nil
}
