package verify

import (
	"errors"
	"server/app/constant"
	"server/app/enum/user_status"
	"server/app/util/str"
	"strconv"
)

// accountRepository 前后台账号共用的唯一性检查。
type accountRepository interface {
	ExistsByAccount(account string) (bool, error)
	ExistsByPhone(phone string) (bool, error)
	ExistsByEmail(email string) (bool, error)
}

// CheckAccount 只校验本次新增或修改的登录标识和状态。
func (s *service) CheckAccount(isAdmin bool, account, phone, email *string, status *int) error {
	var repository accountRepository = s.repositoryUser
	if isAdmin {
		repository = s.repositoryAdmin
	}
	if err := s.checkIdentifier("账号", account, repository.ExistsByAccount); err != nil {
		return err
	}
	if err := s.checkIdentifier("手机号", phone, repository.ExistsByPhone); err != nil {
		return err
	}
	if err := s.checkIdentifier("邮箱", email, repository.ExistsByEmail); err != nil {
		return err
	}
	if status != nil {
		if _, ok := user_status.Map()[*status]; !ok {
			return errors.New("状态数据不合法")
		}
	}
	return nil
}

// checkIdentifier 检查账号、手机号或邮箱是否已被使用。
func (s *service) checkIdentifier(name string, value *string, exists func(string) (bool, error)) error {
	if value == nil {
		return nil
	}
	if *value == "" {
		return errors.New(name + "不能为空")
	}
	used, err := exists(*value)
	if err != nil {
		return errors.New("获取结果失败")
	}
	if used {
		return errors.New("该" + name + "已被使用")
	}
	return nil
}

// verifyKey 获取前后台账号验证缓存键
func (s *service) verifyKey(isAdmin bool, userId int64) string {
	prefix := constant.CacheNameWithUserVerify
	if isAdmin {
		prefix = constant.CacheNameWithAdminUserVerify
	}
	return prefix + strconv.FormatInt(userId, 10)
}

// setVerifyStatus 记录账户安全验证状态
func (s *service) setVerifyStatus(isAdmin bool, userId int64, minute int) bool {
	return s.cache.SetWithExpire(s.verifyKey(isAdmin, userId), "1", int64(minute)*60*1000)
}

// CheckVerifyStatus 检查账户安全验证状态
func (s *service) CheckVerifyStatus(isAdmin bool, userId int64) bool {
	value, ok := s.cache.Get(s.verifyKey(isAdmin, userId))
	return ok && value == "1"
}

// VerifyAccount 以当前绑定信息核验身份，返回验证有效分钟数。
func (s *service) VerifyAccount(isAdmin bool, userId int64, method, code, password string) (int, error) {
	var phone, email, hash string
	if isAdmin {
		u, err := s.repositoryAdmin.FindById(userId)
		if err != nil || u == nil || u.Id != userId {
			return 0, errors.New("获取用户信息失败")
		}
		phone, email, hash = u.Phone, u.Email, u.Password
	} else {
		u, err := s.repositoryUser.FindById(userId)
		if err != nil || u == nil || u.Id != userId {
			return 0, errors.New("获取用户信息失败")
		}
		phone, email, hash = u.Phone, u.Email, u.Password
	}
	if method == "password" {
		if phone != "" || email != "" {
			return 0, errors.New("暂不支持此种验证方式")
		}
		if hash == "" {
			return 0, errors.New("当前账号未设置密码")
		}
		if password == "" {
			return 0, errors.New("请输入登录密码")
		}
		if !str.NewStringTool(hash).CheckPassword(password) {
			return 0, errors.New("密码错误")
		}
	} else {
		if code == "" {
			return 0, errors.New("请输入验证码")
		}
		account := email
		check := s.CheckMail
		if method == "phone" {
			check = s.CheckSms
			account = phone
		}
		if account == "" {
			return 0, errors.New("当前验证方式未绑定")
		}
		if !check(account, code) {
			return 0, errors.New("验证码校验失败")
		}
	}

	const minute = 10
	if !s.setVerifyStatus(isAdmin, userId, minute) {
		return 0, errors.New("系统繁忙,请稍后再试")
	}
	return minute, nil
}
