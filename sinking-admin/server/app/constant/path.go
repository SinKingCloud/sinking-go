package constant

const (
	BasePath       = "."                   //基础目录
	RuntimePath    = BasePath + "/runtime" //运行时数据目录
	DataPath       = BasePath + "/data"    //数据目录
	ServerDataPath = DataPath + "/server"  //服务配置目录
	StoragePath    = DataPath + "/storage" //本地存储目录

	ConfFile   = ServerDataPath + "/application.yml" //配置文件
	TempPath   = RuntimePath + "/temp"               //临时目录
	DaemonPath = RuntimePath + "/daemon"             //守护进程目录
)
