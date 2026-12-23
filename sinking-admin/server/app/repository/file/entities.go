package file

// SelectFile 文件查询条件
type SelectFile struct {
	ChannelId       *int64
	SceneId         *int64
	Ext             *string
	Hash            *string
	Status          *int
	Name            *string
	Path            *string
	CreateTimeStart *string
	CreateTimeEnd   *string
	UpdateTimeStart *string
	UpdateTimeEnd   *string
}

// UpdateFile 文件更新
type UpdateFile struct {
	Status *int
}
