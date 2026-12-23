package user

import (
	"server/app/model"
	queueMessage "server/app/queue/message"
	repositoryUser "server/app/repository/user"
	repositoryUserMessage "server/app/repository/user_message"
	repositoryUserRealAuth "server/app/repository/user_real_auth"
	repositoryUserSession "server/app/repository/user_session"
	serviceConfig "server/app/service/config"
	serviceSocket "server/app/service/socket"
	serviceTask "server/app/service/task"
	serviceVerify "server/app/service/verify"
	"server/app/util/aliyun"
	"server/app/util/cache"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/queue"
)

// Service service接口
type Service interface {
	GetInfo(userId int64, refresh bool) (*model.User, error)                                                               // 获取用户信息
	SelectUser(where *repositoryUser.SelectUser, queryPage *page.Query) (*page.Result[*repositoryUser.User], error)        // 查询用户列表
	UpdateUser(id int64, data *repositoryUser.UpdateUser) error                                                            // 更新用户信息
	UpdateUsers(ids []int64, data *repositoryUser.UpdateUser) error                                                        // 批量更新用户信息
	GetRealAuthInfo(userId int64, refresh bool) (*RealAuthInfo, error)                                                     // 获取实名信息
	InitRealAuth(userId int64, authType int, cardName, cardNo, companyName, companyNo, env string) (string, string, error) // 发起实名
	VerifyRealAuth(certifyId string) (*RealAuthInfo, *aliyun.FaceQueryResult, error)                                       // 查询实名状态

	Login(account, password, code, userAgent, ip string) (string, error)                                                                             // 账号登录
	CheckSession(userId int64, token string) error                                                                                                   // 校验登录会话及账户状态
	GetSessionInfo(token string) *model.UserSession                                                                                                  // 获取会话详情
	SelectSessionByUserId(userId int64, where *repositoryUserSession.SelectSession, queryPage *page.Query) (*page.Result[*model.UserSession], error) // 查询会话列表
	Logout(token string) error                                                                                                                       // 注销登录
	LogoutByUserIdAndTokens(userId int64, tokens []string) error                                                                                     // 注销指定会话
	ClearExpireSessions() error                                                                                                                      // 清理过期会话
	GenSocketToken(token string) (string, error)                                                                                                     // 获取会话连接凭证

	CreateMessage(userId int64, title string, content string) error                                                                                       // 创建用户消息
	CreateMessages(userIds []int64, title string, content string) error                                                                                   // 批量创建用户消息
	ReadMessage(userId int64, ids []int64) error                                                                                                          // 设置消息已读
	ReadAllMessages(userId int64) error                                                                                                                   // 设置全部消息已读
	DeleteMessages(userId int64, ids []int64) error                                                                                                       // 删除用户消息
	ClearMessages(userId int64) error                                                                                                                     // 清空用户消息
	SelectMessages(userId int64, where *repositoryUserMessage.SelectMessage, queryPage *page.Query) (*page.Result[*repositoryUserMessage.Message], error) // 消息列表
	GetMessageInfo(userId int64, id int64) (*Message, error)                                                                                              // 消息详情
}

// service 注入结构
type service struct {
	repositoryUser         repositoryUser.Interface
	repositoryUserRealAuth repositoryUserRealAuth.Interface
	repositoryUserMessage  repositoryUserMessage.Interface
	repositoryUserSession  repositoryUserSession.Interface
	verifyService          serviceVerify.Service
	configService          serviceConfig.Service
	socketService          serviceSocket.Service
	database               *database.Database
	cache                  cache.Interface
	messageQueue           *queue.UnicastClient[*queueMessage.Task]
}

// NewService 实例化service
func NewService(repositoryUser repositoryUser.Interface, repositoryUserRealAuth repositoryUserRealAuth.Interface, repositoryUserMessage repositoryUserMessage.Interface, repositoryUserSession repositoryUserSession.Interface, verifyService serviceVerify.Service, configService serviceConfig.Service, socketService serviceSocket.Service, taskService serviceTask.Service, database *database.Database, cache cache.Interface, messageQueue *queue.UnicastClient[*queueMessage.Task]) *service {
	ins := &service{
		repositoryUser:         repositoryUser,
		repositoryUserRealAuth: repositoryUserRealAuth,
		repositoryUserMessage:  repositoryUserMessage,
		repositoryUserSession:  repositoryUserSession,
		verifyService:          verifyService,
		configService:          configService,
		socketService:          socketService,
		database:               database,
		cache:                  cache,
		messageQueue:           messageQueue,
	}
	if messageQueue != nil {
		messageQueue.SetConsumer(ins.consumeMessage)
	}
	taskService.Register("user.ClearExpireSessions", serviceTask.Method{
		Id:   2,
		Name: "清理用户过期会话",
		Spec: "0 * * * * *",
		Run:  ins.ClearExpireSessions,
	})
	return ins
}
