package file_channel

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"
)

// Interface 存储通道仓储接口
type Interface interface {
	Create(data *model.FileChannel) error
	DeleteById(id int64) error
	FindById(id int64) (*model.FileChannel, error)
	SelectIdNameMap() (map[int64]string, error)
	Select(where *SelectChannel, queryPage *page.Query) (*page.Result[*Channel], error)
	UpdateById(id int64, data *UpdateChannel) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Channel]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Channel](db)}
}
