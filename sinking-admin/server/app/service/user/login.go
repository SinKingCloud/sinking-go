package user

import (
	"errors"
	"fmt"
	"server/app/constant"
	"server/app/enum/real_auth_status"
	"server/app/enum/real_auth_type"
	"server/app/enum/user_status"
	"server/app/model"
	utilIp "server/app/util/ip"
	"server/app/util/jwt"
	"server/app/util/str"
	"strings"
	"time"
)

// Login 用户登录，首次使用验证码登录时自动注册
func (s *service) Login(account, password, code, userAgent, ip string) (string, error) {
	if password == "" {
		if err := s.verifyService.CheckLoginCode(account, code); err != nil {
			return "", err
		}
	}
	info, err := s.findLoginUser(account, password == "")
	if err != nil {
		return "", err
	}
	if info == nil || info.Id <= 0 {
		if password == "" {
			return "", errors.New("用户不存在")
		}
		return "", errors.New("账号不存在")
	}
	if password != "" && !str.NewStringTool(info.Password).CheckPassword(password) {
		return "", errors.New("密码错误")
	}
	if info.Status != user_status.Enable {
		return "", errors.New("该账户已被封禁,如有问题请咨询官方客服")
	}
	return s.genLoginToken(info.Id, userAgent, ip)
}

// findLoginUser 验证码登录时对同一账号的查询和注册加锁。
func (s *service) findLoginUser(account string, autoRegister bool) (*model.User, error) {
	if autoRegister {
		lockKey := constant.LockUserCreate + account
		if !s.cache.Lock(lockKey, constant.LockTimeUserCreate) {
			return nil, errors.New("系统繁忙,请稍后再试")
		}
		defer s.cache.UnLock(lockKey)
	}
	info, err := s.repositoryUser.FindByIdentifier(account)
	if err != nil {
		return nil, errors.New("系统繁忙,请稍后再试")
	}
	if info != nil || !autoRegister {
		return info, nil
	}
	info = &model.User{
		NickName:       str.NewNickTool().GetRand(),
		RealAuthType:   real_auth_type.UnAuth,
		RealAuthStatus: real_auth_status.UnAuth,
		Status:         user_status.Enable,
	}
	if strings.Contains(account, "@") {
		info.Email = account
	} else {
		info.Phone = account
	}
	if err = s.repositoryUser.Create(info); err != nil {
		return nil, err
	}
	return info, nil
}

// genLoginToken 创建登录会话并签发令牌
func (s *service) genLoginToken(userId int64, userAgent, ip string) (string, error) {
	token := str.NewStringTool(str.GetSnowWorkIns().GetUuid()).Md5()
	expireTime := str.DateTime(time.Now().Add(constant.JwtExpireTime * time.Second))
	location := "未知"
	ipInfo, err := utilIp.Query(ip)
	if err == nil && ipInfo != nil {
		location = strings.ReplaceAll(fmt.Sprintf("%s %s %s %s", ipInfo.Country, ipInfo.Province, ipInfo.City, ipInfo.Isp), "  ", "")
	}
	device, types := str.NewStringTool(userAgent).ToDevice()
	if err = s.repositoryUserSession.Create(&model.UserSession{
		UserId:     userId,
		Token:      token,
		Device:     fmt.Sprintf("%s %s", device, types),
		Ip:         ip,
		Location:   location,
		ExpireTime: expireTime,
	}); err != nil {
		return "", err
	}
	return jwt.GetToken(&jwt.User{
		Id:        userId,
		Token:     token,
		Ip:        ip,
		LoginTime: str.DateTime(time.Now()),
	}, constant.JwtExpireTime), nil
}
