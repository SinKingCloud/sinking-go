package admin

import (
	"errors"
	"server/app/enum/user_status"
	repositoryAdmin "server/app/repository/admin"
	"server/app/util/page"
)

// SelectUser 查询用户列表
func (s *service) SelectUser(where *repositoryAdmin.SelectAdmin, queryPage *page.Query) (*page.Result[*User], error) {
	if where != nil && where.Status != nil {
		if _, ok := user_status.Map()[*where.Status]; !ok {
			return nil, errors.New("状态参数不合法")
		}
	}
	result, err := s.repositoryAdmin.Select(where, queryPage)
	if err != nil {
		return nil, err
	}
	list := result.List
	userIds := make([]int64, 0, len(list))
	for _, item := range list {
		userIds = append(userIds, item.Id)
	}
	items, err := s.repositoryRbacUserRole.SelectByUserIds(userIds)
	if err != nil {
		return nil, err
	}
	roleMap := make(map[int64][]int64, len(userIds))
	for _, item := range items {
		if item == nil || item.UserId <= 0 || item.RoleId <= 0 {
			continue
		}
		roleIds := roleMap[item.UserId]
		if len(roleIds) > 0 && roleIds[len(roleIds)-1] == item.RoleId {
			continue
		}
		roleMap[item.UserId] = append(roleMap[item.UserId], item.RoleId)
	}
	users := make([]*User, 0, len(result.List))
	for _, item := range result.List {
		users = append(users, &User{Admin: item, RoleIds: roleMap[item.Id]})
	}
	return &page.Result[*User]{
		Total:            result.Total,
		Page:             result.Page,
		PageSize:         result.PageSize,
		List:             users,
		HasMore:          result.HasMore,
		NextCursorId:     result.NextCursorId,
		NextCursorLastId: result.NextCursorLastId,
	}, nil
}
