package constant

const (
	BasePath       = "."                   //基础目录
	RuntimePath    = BasePath + "/runtime" //运行时数据目录
	DataPath       = BasePath + "/data"    //数据目录
	ServerDataPath = DataPath + "/server"  //服务配置和数据库目录

	DBFile     = ServerDataPath + "/server.db"       //数据库文件
	ConfFile   = ServerDataPath + "/application.yml" //配置文件
	DaemonPath = RuntimePath + "/daemon"             //守护进程目录

	ServerMode = "server.mode" //运行模式
	ServerHost = "server.host" //服务器地址
	ServerPort = "server.port" //服务器端口
)
