package file_scene

// SelectScene 存储场景查询条件
type SelectScene struct {
	Name            *string
	ChannelId       *int64
	Status          *int
	Login           *int
	Remark          *string
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateScene 存储场景更新
type UpdateScene struct {
	Name      *string
	MaxSize   *int64
	AllowExt  *string
	Login     *int
	ChannelId *int64
	Remark    *string
	Status    *int
}
