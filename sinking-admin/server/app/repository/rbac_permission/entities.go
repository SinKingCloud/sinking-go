package rbac_permission

// SelectPermission 权限查询条件
type SelectPermission struct {
	Name            *string
	Code            *string
	Path            *string
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdatePermission 权限更新
type UpdatePermission struct {
	Name *string
	Path *string
}
