package admin

import (
	"encoding/json"
	"errors"
	"server/app/constant"
	"server/app/enum/user_status"
	"server/app/model"
	repositoryUserSession "server/app/repository/user_session"
	"server/app/util/page"
	"time"

	"gorm.io/gorm"
)

// CheckSession 校验登录会话及账户状态
func (s *service) CheckSession(userId int64, token string) error {
	expired := errors.New("登录已失效,请重新登录")
	if userId <= 0 || token == "" {
		return expired
	}
	session := s.GetSessionInfo(token)
	if session == nil || session.UserId != userId || session.Token != token {
		return expired
	}
	user, err := s.GetInfo(userId, false)
	if err != nil {
		return errors.New("校验登录会话失败")
	}
	if user == nil || user.Id != userId || user.Status != user_status.Enable {
		return expired
	}
	return nil
}

// GetSessionInfo 获取会话详情
func (s *service) GetSessionInfo(token string) *model.UserSession {
	cacheKey := constant.CacheNameWithAdminSession + token
	if data, exists := s.cache.Get(cacheKey); exists && data != "" {
		var session *model.UserSession
		if err := json.Unmarshal([]byte(data), &session); err == nil && session != nil {
			if time.Time(session.ExpireTime).Before(time.Now()) {
				s.cache.Delete(cacheKey)
				return nil
			}
			return session
		}
	}
	session, err := s.repositoryAdminSession.FindByToken(token)
	if err != nil || session == nil || session.Token == "" {
		return nil
	}
	if time.Time(session.ExpireTime).Before(time.Now()) {
		return nil
	}
	if data, err := json.Marshal(session); err == nil {
		s.cache.SetWithExpire(cacheKey, string(data), constant.CacheTimeWithSession)
	}
	return session
}

// SelectSessionByUserId 查询管理员会话列表
func (s *service) SelectSessionByUserId(userId int64, where *repositoryUserSession.SelectSession, queryPage *page.Query) (*page.Result[*model.UserSession], error) {
	if userId <= 0 {
		return nil, errors.New("用户ID错误")
	}
	if where == nil {
		where = &repositoryUserSession.SelectSession{}
	}
	where.UserId = &userId
	result, err := s.repositoryAdminSession.Select(where, queryPage)
	if err != nil {
		return nil, errors.Join(errors.New("查询会话失败"), err)
	}
	// 后台会话列表不返回用户编号。
	for _, item := range result.List {
		item.UserId = 0
	}
	return result, nil
}

// Logout 注销登录
func (s *service) Logout(token string) error {
	err := s.repositoryAdminSession.DeleteByToken(token)
	if err != nil {
		return errors.New("注销登录失败")
	}
	s.clearSessionCache(token)
	return nil
}

// LogoutByUserIdAndTokens 根据用户ID和token集合注销会话
func (s *service) LogoutByUserIdAndTokens(userId int64, tokens []string) error {
	if userId <= 0 || len(tokens) == 0 {
		return errors.New("参数错误")
	}
	if err := s.repositoryAdminSession.DeleteByUserIdAndTokens(userId, tokens); err != nil {
		return errors.Join(errors.New("注销会话失败"), err)
	}
	s.clearSessionCache(tokens...)
	return nil
}

// ClearExpireSessions 清理过期会话
func (s *service) ClearExpireSessions() error {
	tokens := make([]string, 0, 100)
	err := s.database.Transaction(func(tx *gorm.DB) error {
		expireSessions, err := s.repositoryAdminSession.SelectExpireSessions(tx)
		if err != nil {
			return errors.Join(errors.New("查询过期会话失败"), err)
		}
		if len(expireSessions) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(expireSessions))
		for id, token := range expireSessions {
			ids = append(ids, id)
			tokens = append(tokens, token)
		}
		if err = s.repositoryAdminSession.DeleteByIds(ids, tx); err != nil {
			return errors.Join(errors.New("删除过期会话失败"), err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.clearSessionCache(tokens...)
	return nil
}

// clearSessionCache 清理会话缓存
func (s *service) clearSessionCache(tokens ...string) {
	if len(tokens) == 0 {
		return
	}
	keys := make([]string, 0, len(tokens))
	for _, token := range tokens {
		keys = append(keys, constant.CacheNameWithAdminSession+token)
	}
	s.cache.Delete(keys...)
}

// deleteSessionsByUserId 删除管理员的全部会话，事务提交后再清理缓存。
func (s *service) deleteSessionsByUserId(userId int64, tx *gorm.DB) ([]string, error) {
	tokens, err := s.repositoryAdminSession.SelectTokensByUserId(userId, tx)
	if err != nil {
		return nil, err
	}
	return tokens, s.repositoryAdminSession.DeleteByUserId(userId, tx)
}
