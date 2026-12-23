package rbac_role

// SelectRole 角色查询条件
type SelectRole struct {
	Name            *string
	Status          *int
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateRole 角色更新
type UpdateRole struct {
	Name   *string
	Status *int
}
