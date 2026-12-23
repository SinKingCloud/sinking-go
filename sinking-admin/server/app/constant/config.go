package constant

const (
	ServerMode = "server.mode" //运行模式
	ServerHost = "server.host" //服务器地址
	ServerPort = "server.port" //服务器端口

	MysqlMaster = "mysql.master" //MySQL主库地址，多个用逗号分隔
	MysqlSlave  = "mysql.slave"  //MySQL从库地址，多个用逗号分隔
	MysqlPort   = "mysql.port"   //MySQL端口
	MysqlUser   = "mysql.user"   //MySQL用户名
	MysqlPwd    = "mysql.pwd"    //MySQL密码
	MysqlName   = "mysql.name"   //MySQL数据库名

	RedisHost = "redis.host" //Redis地址，多个用逗号分隔
	RedisPort = "redis.port" //Redis端口
	RedisPwd  = "redis.pwd"  //Redis密码
	RedisDb   = "redis.db"   //Redis数据库编号
)
