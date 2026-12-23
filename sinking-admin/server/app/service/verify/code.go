package verify

import (
	"crypto/rand"
	"errors"
	"math/big"
	"regexp"
	"server/app/constant"
	"strconv"
)

var (
	phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)
	mailPattern  = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	codePattern  = regexp.MustCompile(`^\d{6}$`)
)

// CheckLoginCode 根据手机号或邮箱校验登录验证码
func (s *service) CheckLoginCode(account, code string) error {
	check := s.CheckSms
	if !phonePattern.MatchString(account) {
		if !mailPattern.MatchString(account) {
			return errors.New("手机号或邮箱格式不正确")
		}
		check = s.CheckMail
	}
	if !codePattern.MatchString(code) {
		return errors.New("验证码格式不正确")
	}
	if !check(account, code) {
		return errors.New("验证码错误")
	}
	return nil
}

// sendCode 同一接收地址在验证码有效期内只发送一次。
func (s *service) sendCode(key string, ttl int64, send func(string) bool) bool {
	unlock, ok := s.cache.Lock(constant.LockVerify+key, constant.LockTimeVerify)
	if !ok {
		return false
	}
	defer unlock()
	if _, exists := s.cache.Get(key); exists {
		return false
	}
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return false
	}
	code := strconv.FormatInt(100000+n.Int64(), 10)
	if !send(code) {
		return false
	}
	s.cache.Delete(key + "Num")
	return s.cache.SetWithExpire(key, code, ttl)
}

// checkCode 核验成功立即失效，连续错误达到上限后重新获取。
func (s *service) checkCode(key, code string, ttl int64) bool {
	unlock, ok := s.cache.Lock(constant.LockVerify+key, constant.LockTimeVerify)
	if !ok {
		return false
	}
	defer unlock()
	expected, exists := s.cache.Get(key)
	if !exists {
		return false
	}
	if expected == code {
		return s.cache.Delete(key, key+"Num")
	}
	count := s.cache.Inc(key + "Num")
	if count >= 10 {
		s.cache.Delete(key, key+"Num")
	} else {
		s.cache.SetExpire(key+"Num", ttl)
	}
	return false
}
