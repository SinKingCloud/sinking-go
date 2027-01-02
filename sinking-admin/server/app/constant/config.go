package constant

const (
	ServerMode = "server.mode" //运行模式
	ServerHost = "server.host" //服务器地址
	ServerPort = "server.port" //服务器端口

	DatabaseDriver = "database.driver" //数据库驱动
	QueueDriver    = "queue.driver"    //消息队列驱动

	DriverMysql    = "mysql"
	DriverPostgres = "postgres"
	DriverRedis    = "redis"
	DriverNats     = "nats"

	MysqlMaster = "mysql.master" //MySQL主库地址，多个用逗号分隔
	MysqlSlave  = "mysql.slave"  //MySQL从库地址，多个用逗号分隔
	MysqlPort   = "mysql.port"   //MySQL端口
	MysqlUser   = "mysql.user"   //MySQL用户名
	MysqlPwd    = "mysql.pwd"    //MySQL密码
	MysqlName   = "mysql.name"   //MySQL数据库名

	PostgresMaster = "postgres.master" //PostgreSQL主库地址，多个用逗号分隔
	PostgresSlave  = "postgres.slave"  //PostgreSQL从库地址，多个用逗号分隔
	PostgresPort   = "postgres.port"   //PostgreSQL端口
	PostgresUser   = "postgres.user"   //PostgreSQL用户名
	PostgresPwd    = "postgres.pwd"    //PostgreSQL密码
	PostgresName   = "postgres.name"   //PostgreSQL数据库名

	RedisHost = "redis.host" //Redis地址
	RedisPort = "redis.port" //Redis端口
	RedisPwd  = "redis.pwd"  //Redis密码
	RedisDb   = "redis.db"   //Redis数据库编号

	NatsHost = "nats.host" //NATS地址，多个用逗号分隔
	NatsPort = "nats.port" //NATS端口
	NatsUser = "nats.user" //NATS用户名
	NatsPwd  = "nats.pwd"  //NATS密码或令牌
)
