package pay_balance

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 用户余额仓储接口
type Interface interface {
	FindOrCreateByUserId(userId int64, tx ...*gorm.DB) (*model.PayBalance, error)
	Money(userId int64, money float64, tx ...*gorm.DB) error
	Frozen(userId int64, money float64, tx ...*gorm.DB) error
	TotalRecharge(userId int64, money float64, tx ...*gorm.DB) error
	TotalConsume(userId int64, money float64, tx ...*gorm.DB) error
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.PayBalance]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.PayBalance](db)}
}
