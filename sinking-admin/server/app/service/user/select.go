package user

import (
	"errors"
	"server/app/enum/real_auth_status"
	"server/app/enum/user_status"
	repositoryUser "server/app/repository/user"
	"server/app/util/page"
)

// SelectUser 查询用户列表
func (s *service) SelectUser(where *repositoryUser.SelectUser, queryPage *page.Query) (*page.Result[*repositoryUser.User], error) {
	if where != nil && where.RealAuthStatus != nil {
		if _, ok := real_auth_status.Map()[*where.RealAuthStatus]; !ok {
			return nil, errors.New("实名状态参数不合法")
		}
	}
	if where != nil && where.Status != nil {
		if _, ok := user_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	return s.repositoryUser.Select(where, queryPage)
}
