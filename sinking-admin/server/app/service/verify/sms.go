package verify

import (
	"server/app/constant"
	"server/app/util/aliyun"
)

// CheckSms 核验验证码
func (s *service) CheckSms(phone, code string) bool {
	return s.checkCode(constant.CacheNameWithSms+phone, code, constant.CacheTimeWithSms)
}

// SendSms 发送验证码
func (s *service) SendSms(phone string) bool {
	return s.sendCode(constant.CacheNameWithSms+phone, constant.CacheTimeWithSms, func(code string) bool {
		//发送验证码
		configs := s.configService.GetSysConfigs(constant.AliGroup, false)
		ali, err := aliyun.New(
			configs[constant.AliKey],
			configs[constant.AliSecret],
		)
		if err != nil {
			return false
		}
		return ali.Sms.Send(
			phone,
			configs[constant.AliSmsSign],
			configs[constant.AliSmsTemplate],
			"{\""+configs[constant.AliSmsVar]+"\":"+code+"}",
		)
	})
}
