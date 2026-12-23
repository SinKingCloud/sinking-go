package rbac_user_role

import (
	"server/app/model"
	"server/app/util/database"
	"server/app/util/repository"

	"gorm.io/gorm"
)

// Interface 管理员角色关联仓储接口
type Interface interface {
	Creates(data []*model.RbacUserRole, tx ...*gorm.DB) error
	DeleteByUserId(userId int64, tx ...*gorm.DB) error
	DeleteByUserIds(userIds []int64, tx ...*gorm.DB) error
	CountByRoleIds(roleIds []int64) (int64, error)
	SelectRoleIdsByUserId(userId int64) ([]int64, error)
	SelectByUserIds(userIds []int64) ([]*model.RbacUserRole, error)
}

// Repository 仓储
type Repository struct {
	*repository.Repository[*model.RbacUserRole]
}

// NewRepository 创建仓储
func NewRepository(db *database.Database) *Repository {
	return &Repository{Repository: repository.NewRepository[*model.RbacUserRole](db)}
}
