package admin

import (
	"server/app/model"
	queueUserLog "server/app/queue/user_log"
	repositoryAdmin "server/app/repository/admin"
	repositoryAdminConfig "server/app/repository/admin_config"
	repositoryAdminLog "server/app/repository/admin_log"
	repositoryAdminRole "server/app/repository/admin_role"
	repositoryAdminSession "server/app/repository/admin_session"
	repositoryUserSession "server/app/repository/user_session"
	serviceRbac "server/app/service/rbac"
	serviceTask "server/app/service/task"
	serviceVerify "server/app/service/verify"
	"server/app/util/cache"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/queue"
	"sync"

	"github.com/redis/go-redis/v9"
)

// Service service接口
type Service interface {
	Start()                                                                                                           // 启动实例心跳
	Close()                                                                                                           // 移除当前实例
	GetServiceCount() map[string]int                                                                                  // 获取各服务实例数
	GetInfo(userId int64, refresh bool) (*model.Admin, error)                                                         // 获取管理员信息
	SelectUser(where *repositoryAdmin.SelectAdmin, queryPage *page.Query) (*page.Result[*User], error)                // 查询管理员列表
	CreateUser(data *model.Admin) error                                                                               // 创建管理员
	UpdateUser(id int64, data *repositoryAdmin.UpdateAdmin) error                                                     // 更新管理员
	UpdateAccount(account string, password string) error                                                              // 重置超级管理员账号或密码
	DeleteUser(id int64) error                                                                                        // 删除管理员
	AssignRoleToUser(userId int64, roleIds []int64) error                                                             // 分配管理员角色
	SelectLog(where *repositoryAdminLog.SelectAdminLog, queryPage *page.Query) (*page.Result[*model.AdminLog], error) // 查询操作日志
	CreateLog(userId int64, requestId string, requestIp string, types int, title string, content string) error        // 创建操作日志

	Login(account, password, code, userAgent, ip string) (string, error)                                                                             // 账号登录
	CheckSession(userId int64, token string) error                                                                                                   // 校验登录会话及账户状态
	GetSessionInfo(token string) *model.UserSession                                                                                                  // 获取会话详情
	SelectSessionByUserId(userId int64, where *repositoryUserSession.SelectSession, queryPage *page.Query) (*page.Result[*model.UserSession], error) // 查询会话列表
	Logout(token string) error                                                                                                                       // 注销登录
	LogoutByUserIdAndTokens(userId int64, tokens []string) error                                                                                     // 注销指定会话
	ClearExpireSessions() error                                                                                                                      // 清理过期会话
}

// service 注入结构
type service struct {
	repositoryAdmin        repositoryAdmin.Interface
	repositoryAdminSession repositoryAdminSession.Interface
	repositoryAdminLog     repositoryAdminLog.Interface
	repositoryAdminConfig  repositoryAdminConfig.Interface
	repositoryAdminRole    repositoryAdminRole.Interface
	verifyService          serviceVerify.Service
	rbacService            serviceRbac.Service
	database               *database.Database
	cache                  cache.Interface
	client                 redis.UniversalClient
	logQueue               *queue.UnicastClient[*queueUserLog.Task]
	lifecycle              sync.Mutex
	closed                 bool
	stop                   chan struct{}
	wg                     sync.WaitGroup
}

// NewService 实例化service
func NewService(repositoryAdmin repositoryAdmin.Interface, repositoryAdminSession repositoryAdminSession.Interface, repositoryAdminLog repositoryAdminLog.Interface, repositoryAdminConfig repositoryAdminConfig.Interface, repositoryAdminRole repositoryAdminRole.Interface, verifyService serviceVerify.Service, rbacService serviceRbac.Service, taskService serviceTask.Service, database *database.Database, cache cache.Interface, client redis.UniversalClient, logQueue *queue.UnicastClient[*queueUserLog.Task]) *service {
	ins := &service{
		repositoryAdmin:        repositoryAdmin,
		repositoryAdminSession: repositoryAdminSession,
		repositoryAdminLog:     repositoryAdminLog,
		repositoryAdminConfig:  repositoryAdminConfig,
		repositoryAdminRole:    repositoryAdminRole,
		verifyService:          verifyService,
		rbacService:            rbacService,
		database:               database,
		cache:                  cache,
		client:                 client,
		logQueue:               logQueue,
	}
	if logQueue != nil {
		logQueue.SetConsumer(ins.consumeLogTask)
	}
	taskService.Register("admin.ClearExpireSessions", serviceTask.Method{
		Id:   3,
		Name: "清理后台过期会话",
		Spec: "0 * * * * *",
		Run:  ins.ClearExpireSessions,
	})
	return ins
}
