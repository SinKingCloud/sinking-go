package file_scene

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"
)

// Interface 存储场景仓储接口
type Interface interface {
	Create(data *model.FileScene) error
	DeleteById(id int64) error
	ExistsByChannelId(channelId int64) (bool, error)
	FindById(id int64) (*model.FileScene, error)
	SelectIdNameMap() (map[int64]string, error)
	Select(where *SelectScene, queryPage *page.Query) (*page.Result[*model.FileScene], error)
	UpdateById(id int64, data *UpdateScene) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.FileScene]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.FileScene](db)}
}
