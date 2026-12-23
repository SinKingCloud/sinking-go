package admin

import repositoryAdmin "server/app/repository/admin"

// User 用户列表展示数据
type User struct {
	*repositoryAdmin.Admin
	RoleIds []int64 `json:"role_ids"`
}
