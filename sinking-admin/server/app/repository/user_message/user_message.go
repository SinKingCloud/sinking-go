package user_message

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 用户消息仓储接口
type Interface interface {
	Create(data *model.UserMessage) error
	Creates(data []*model.UserMessage, tx ...*gorm.DB) error
	DeleteByIdsAndUserId(ids []int64, userId int64, tx ...*gorm.DB) error
	DeleteByUserId(userId int64, tx ...*gorm.DB) error
	FindByIdAndUserId(id int64, userId int64) (*model.UserMessage, error)
	Select(where *SelectMessage, queryPage *page.Query) (*page.Result[*Message], error)
	UpdateByIdAndUserId(id int64, userId int64, data *UpdateMessage, tx ...*gorm.DB) error
	UpdateByIdsAndUserId(ids []int64, userId int64, data *UpdateMessage, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Message]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Message](db)}
}
