package verify

import (
	"server/app/constant"
	"server/app/util/aliyun"
)

// CheckMail 核验验证码
func (s *service) CheckMail(mail, code string) bool {
	return s.checkCode(constant.CacheNameWithMail+mail, code, constant.CacheTimeWithMail)
}

// SendMail 发送验证码
func (s *service) SendMail(mail string) bool {
	return s.sendCode(constant.CacheNameWithMail+mail, constant.CacheTimeWithMail, func(code string) bool {
		//发送验证码
		configs := s.configService.GetSystemConfigs([]string{constant.AliGroup, constant.WebGroup}, false)
		ali := configs[constant.AliGroup]
		web := configs[constant.WebGroup]
		client, err := aliyun.New(
			ali[constant.AliKey],
			ali[constant.AliSecret],
		)
		if err != nil {
			return false
		}
		return client.Mail.Send(
			ali[constant.AliMailAccount],
			web[constant.WebName], mail, "验证码通知", "您的验证码为："+code+"，请勿泄露于他人！",
		)
	})
}
