# database MySQL 与 PostgreSQL 连接、事务与分批处理

[文档库](../../../README.md) · [Sinking-Admin](../../README.md) · [工具包索引](../README.md) · [源码](../../../../sinking-admin/server/app/util/database)

使用 `server/app/util/database` 中的 `*database.Database` 管理 MySQL 或 PostgreSQL 连接。服务内复用 `global.App.Database`，仓储通过 `db.Db` 构建 GORM 查询，见[文件仓储](../../../../sinking-admin/server/app/repository/file/file.go)。

## 初始化

[bootstrap.LoadDatabase](../../../../sinking-admin/server/bootstrap/database.go) 根据 `database.driver` 选择驱动，读取对应分组的 `master`、`slave`、`port`、`user`、`pwd`、`name`。配置文件和环境变量示例见[数据库、缓存和队列配置](../../operations.md#数据库缓存和队列配置)。

| 驱动 | 构造函数 | 默认端口和用户 | 安装脚本 |
| --- | --- | --- | --- |
| `mysql`（默认） | [NewMysql](../../../../sinking-admin/server/app/util/database/mysql.go) | `3306`、`root` | [mysql.sql](../../../../sinking-admin/server/public/install/mysql.sql) |
| `postgres` | [NewPostgresSql](../../../../sinking-admin/server/app/util/database/postgres.go) | `5432`、`postgres` | [postgres.sql](../../../../sinking-admin/server/public/install/postgres.sql) |

两个构造函数都接收 `(master, slave []string, port, user, pwd, database string)` 并返回 `*Database`。至少配置一个可写主库，只有一个数据库时可给 `slave` 传 `nil`。各节点共用端口、账号、密码和库名。主机列表里只填域名或 IP。

构造函数和连接测试均不建库、建表。[正式安装](../../../../sinking-admin/server/app/http/controller/install/database.go)遇到缺库时才会尝试在首个主库上建库。PostgreSQL 自动建库需要连接维护库 `postgres`。连接成功后，[安装控制器](../../../../sinking-admin/server/app/http/controller/install/install.go) 根据 `db.Name()` 读取对应脚本，创建数据表并初始化默认菜单。

下例供独立工具连接一主两从的 MySQL 开发环境。连接成功后由调用方在使用结束时调用 `db.Close()`。服务内部直接复用已有实例。

```go
package example

import (
	"errors"
	"server/app/util/database"
)

func Open(user, password string) (*database.Database, error) {
	db := database.NewMysql(
		[]string{"mysql-primary"},
		[]string{"mysql-read-1", "mysql-read-2"},
		"3306", user, password, "sinking_admin",
	)
	if db.DbError != nil {
		return nil, errors.Join(db.DbError, db.Close())
	}
	return db, nil
}
```

连接 PostgreSQL 时，导入 `server/bootstrap`，将上例的 `db := ...` 替换为以下调用。[OpenPostgres](../../../../sinking-admin/server/bootstrap/database.go) 会按 PostgreSQL 连接串规则转义用户名、密码和库名，再调用 `database.NewPostgresSql`。安装测试、建库和启动都使用这个入口。连接和握手默认超时为 5 秒，可通过环境变量 `PGCONNECT_TIMEOUT` 指定秒数。

```go
db := bootstrap.OpenPostgres(
	[]string{"pg-primary"},
	[]string{"pg-read-1", "pg-read-2"},
	"5432", user, password, "sinking_admin",
)
```

## 读写分离

GORM 的 `dbresolver.RandomPolicy` 在对应节点中随机选择连接。新增、修改、删除和默认事务走主库，普通查询走从库。未配置从库时，普通查询也使用主库。多个主库需要在数据库侧提前配置好可写和数据同步，应用只负责选择连接。

例如保存角色后立即核对关联，异步复制可能导致从库暂时查不到新记录。在事务里用同一个 `tx` 完成读写。如果在事务外需要直接查询主库，可在查询前加 `db.Db.Clauses(dbresolver.Write)`，其中 `dbresolver` 来自 `gorm.io/plugin/dbresolver`。

| 设置 | 默认行为 |
| --- | --- |
| 连接 | MySQL 使用 `utf8mb4`，PostgreSQL 通过 pgx 连接，当前设置为 `sslmode=disable`。 |
| 时间 | MySQL 使用 `time.Local`，PostgreSQL 的连接时区为 `Asia/Shanghai`。两种数据库的业务时间字段均按应用本地时间读写，多实例请使用相同的时区。 |
| 更新行数 | MySQL 默认按实际修改的行数计数，PostgreSQL 更新为原值时也可能返回受影响行数。 |
| 连接池 | MySQL 为每个节点设置连接池参数，PostgreSQL 在默认主库连接池上设置。上限为 10000 个连接，最多保留 1000 个空闲连接，连接最长生命周期 10 分钟。 |
| 日志 | GORM 日志级别为 `Silent`。查询和写入后要检查 `.Error`。 |

## 分批写入示例

[RBAC 用户角色仓储](../../../../sinking-admin/server/app/repository/rbac_user_role/create.go) 在同一事务中分批写入多条关联。以下函数接收已经初始化的数据库，每批最多 200 条。如果某批插入失败，例如主键重复，事务会回滚此前的批次。

```go
package example

import (
	"server/app/model"
	"server/app/util/database"

	"gorm.io/gorm"
)

func SaveRoles(db *database.Database, roles []*model.RbacUserRole) error {
	if len(roles) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return db.BatchExecute(roles, 200, func(batch interface{}) error {
			rows := batch.([]*model.RbacUserRole)
			return tx.Create(&rows).Error
		})
	})
}
```

## 事务、批次与关闭

- `Transaction(func(tx *gorm.DB) error) error` 由 GORM 管理事务。回调返回 nil 时尝试提交，返回错误时回滚。调用方还需检查事务返回的错误。接收者或 `Db` 为 nil 时返回 `gorm.ErrInvalidDB`。事务内所有读写都使用 `tx`，通过外层 `db.Db` 发出的语句不在该事务内。
- `BatchExecute(slice interface{}, batchSize int, fn func(interface{}) error) error` 按原顺序同步处理，最后一批可以不足指定大小。`batchSize <= 0` 时取 1000。非切片、切片指针或空切片直接返回 nil，不执行回调。
- 每批保留原切片类型并共用底层数组。任一批返回错误即停止，`BatchExecute` 自身不会回滚已完成的操作。分批更新可参考 [文件状态更新](../../../../sinking-admin/server/app/repository/file/update.go)。
- `Close() error` 关闭默认连接池和主从连接池，复用的连接池只关闭一次。独立创建的实例由创建方关闭。共享实例由 [bootstrap.Close](../../../../sinking-admin/server/bootstrap/bootstrap.go) 在退出时统一释放。

连接池关闭与事务实现见 [database.go](../../../../sinking-admin/server/app/util/database/database.go)。分页查询见 [repository](../repository/README.md)。
