package file

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"
)

// Interface 文件仓储接口
type Interface interface {
	Create(data *model.File) error
	DeleteByIds(ids []int64) error
	ExistsByChannelId(channelId int64) (bool, error)
	ExistsBySceneId(sceneId int64) (bool, error)
	FindByHashWithSceneId(hash string, sceneId int64) (*model.File, error)
	SelectChannelIdSceneIdHashPathByIds(ids []int64) ([]*model.File, error)
	Select(where *SelectFile, queryPage *page.Query) (*page.Result[*model.File], error)
	UpdateByIds(ids []int64, data *UpdateFile) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.File]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.File](db)}
}
