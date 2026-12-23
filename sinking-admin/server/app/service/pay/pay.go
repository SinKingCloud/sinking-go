package pay

import (
	"net/http"
	"server/app/model"
	repositoryPayBalance "server/app/repository/pay_balance"
	repositoryPayBalanceLog "server/app/repository/pay_balance_log"
	repositoryPayChannel "server/app/repository/pay_channel"
	repositoryPayOrder "server/app/repository/pay_order"
	repositoryPayOrderLog "server/app/repository/pay_order_log"
	serviceConfig "server/app/service/config"
	serviceTask "server/app/service/task"
	"server/app/util/cache"
	"server/app/util/database"
	"server/app/util/page"
)

// Service 支付服务
type Service interface {
	GetConfig(refresh bool) *Config                                                                                                  // 获取支付配置
	SetConfig(data *Config) error                                                                                                    // 更新支付配置
	CreateChannel(name string, Type string, plugin int, status int, config string) error                                             // 创建支付通道
	SelectChannel(where *repositoryPayChannel.SelectChannel, query *page.Query) (*page.Result[*repositoryPayChannel.Channel], error) // 查询支付通道
	DeleteChannelById(id int64) error                                                                                                // 删除支付通道
	UpdateChannelById(id int64, data *repositoryPayChannel.UpdateChannel) error                                                      // 更新支付通道
	FindChannelById(id int64, refresh bool) (*Channel, error)                                                                        // 查询支付通道详情
	GetChannelIdNameMap(refresh bool) (map[int64]string, error)                                                                      // 获取通道名称映射

	Submit(id int64) (string, error)                                               // 提交订单支付
	Callback(channelId int64, req *http.Request) (int, http.Header, string, error) // 验签并处理支付回调
	GetPayResultPageUrl(code int) string                                           // 获取支付结果页地址

	CreateRechargeOrder(userId int64, money int, payType string) (int64, error)                                                                                 // 创建充值订单
	FindOrderById(id int64) (*model.PayOrder, error)                                                                                                            // 查询订单详情
	SelectOrder(where *repositoryPayOrder.SelectOrder, query *page.Query) (*page.Result[*repositoryPayOrder.Order], error)                                      // 查询订单列表
	SelectOrderByUserId(userId int64, where *repositoryPayOrder.SelectOrder, query *page.Query) (*page.Result[*UserOrder], error)                               // 查询用户订单列表
	SelectOrderLog(where *repositoryPayOrderLog.SelectOrderLog, query *page.Query) (*page.Result[*repositoryPayOrderLog.OrderLog], error)                       // 查询订单日志
	SelectOrderLogByUserId(userId int64, where *repositoryPayOrderLog.SelectOrderLog, query *page.Query) (*page.Result[*repositoryPayOrderLog.OrderLog], error) // 查询用户订单日志
	FindOrderLogById(id int64) (*model.PayOrderLog, error)                                                                                                      // 查询订单日志详情
	DeliverOrder(id int64, operatorId int64) error                                                                                                              // 手动发货
	RefundOrder(id int64, money float64, operatorId int64) error                                                                                                // 退款到余额
	CleanExpiredUnPayOrder(day int) (int64, error)                                                                                                              // 清理过期未支付订单

	GetBalanceByUserId(userId int64, refresh bool) (*Balance, error)                                                        // 查询用户余额
	OperateBalance(userId int64, money float64, frozen bool, operatorId int64, remark string) (string, error)               // 调整用户余额并返回操作名称
	SelectBalanceLog(where *repositoryPayBalanceLog.SelectBalanceLog, query *page.Query) (*page.Result[*BalanceLog], error) // 查询用户余额明细
}

// service 注入结构
type service struct {
	repositoryPayChannel    repositoryPayChannel.Interface
	repositoryPayOrder      repositoryPayOrder.Interface
	repositoryPayOrderLog   repositoryPayOrderLog.Interface
	repositoryPayBalance    repositoryPayBalance.Interface
	repositoryPayBalanceLog repositoryPayBalanceLog.Interface
	configService           serviceConfig.Service
	database                *database.Database
	cache                   cache.Interface
}

// NewService 实例化支付服务
func NewService(repositoryPayChannel repositoryPayChannel.Interface, repositoryPayOrder repositoryPayOrder.Interface, repositoryPayOrderLog repositoryPayOrderLog.Interface, repositoryPayBalance repositoryPayBalance.Interface, repositoryPayBalanceLog repositoryPayBalanceLog.Interface, configService serviceConfig.Service, taskService serviceTask.Service, database *database.Database, cache cache.Interface) *service {
	ins := &service{
		repositoryPayChannel:    repositoryPayChannel,
		repositoryPayOrder:      repositoryPayOrder,
		repositoryPayOrderLog:   repositoryPayOrderLog,
		repositoryPayBalance:    repositoryPayBalance,
		repositoryPayBalanceLog: repositoryPayBalanceLog,
		configService:           configService,
		database:                database,
		cache:                   cache,
	}
	taskService.Register("pay.CleanExpiredUnPayOrder", serviceTask.Method{
		Id:   1,
		Name: "清理系统过期订单",
		Spec: "0 0 * * * *",
		Run: func() error {
			_, err := ins.CleanExpiredUnPayOrder(30)
			return err
		},
	})
	return ins
}
