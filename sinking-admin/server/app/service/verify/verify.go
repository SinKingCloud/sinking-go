package verify

import (
	repositoryAdmin "server/app/repository/admin"
	repositoryUser "server/app/repository/user"
	serviceConfig "server/app/service/config"
	"server/app/util/cache"
)

// Service service接口
type Service interface {
	GetCaptcha(key string) (map[string]interface{}, error)                                // 获取滑块验证码
	CheckCaptcha(key string, x int, y int) bool                                           // 校验滑块验证码
	SendSms(phone string) bool                                                            // 发送短信验证码
	CheckSms(phone, code string) bool                                                     // 校验短信验证码
	SendMail(mail string) bool                                                            // 发送邮箱验证码
	CheckMail(mail, code string) bool                                                     // 校验邮箱验证码
	CheckLoginCode(account, code string) error                                            // 校验登录验证码
	CheckAccount(isAdmin bool, account, phone, email *string, status *int) error          // 检查账号唯一性和状态
	VerifyAccount(isAdmin bool, userId int64, method, code, password string) (int, error) // 验证账户身份
	CheckVerifyStatus(isAdmin bool, userId int64) bool                                    // 检查账户验证状态
}

// service 注入结构
type service struct {
	repositoryAdmin repositoryAdmin.Interface
	repositoryUser  repositoryUser.Interface
	configService   serviceConfig.Service
	cache           cache.Interface
}

// NewService 实例化service
func NewService(repositoryAdmin repositoryAdmin.Interface, repositoryUser repositoryUser.Interface, configService serviceConfig.Service, cache cache.Interface) *service {
	return &service{
		repositoryAdmin: repositoryAdmin,
		repositoryUser:  repositoryUser,
		configService:   configService,
		cache:           cache,
	}
}
