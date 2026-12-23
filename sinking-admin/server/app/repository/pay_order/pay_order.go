package pay_order

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/page"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 订单仓储接口
type Interface interface {
	Create(data *model.PayOrder, tx ...*gorm.DB) error
	DeleteByIds(ids []int64, tx ...*gorm.DB) error
	FindById(id int64) (*model.PayOrder, error)
	FindExpiredUnPayIds(expiredTime string, limit int, tx *gorm.DB) ([]int64, error)
	CheckChannelHasUnPayOrder(channelId int64) (bool, error)
	Select(where *SelectOrder, queryPage *page.Query) (*page.Result[*Order], error)
	UpdateById(id int64, data *UpdateOrder, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*Order]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*Order](db)}
}
