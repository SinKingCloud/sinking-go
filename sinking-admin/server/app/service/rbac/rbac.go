package rbac

import (
	"server/app/model"
	repositoryAdminRole "server/app/repository/admin_role"
	repositoryRbacMenu "server/app/repository/rbac_menu"
	repositoryRbacMenuPermission "server/app/repository/rbac_menu_permission"
	repositoryRbacPermission "server/app/repository/rbac_permission"
	repositoryRbacRole "server/app/repository/rbac_role"
	repositoryRbacRoleMenu "server/app/repository/rbac_role_menu"
	"server/app/util/cache"
	"server/app/util/database"
	"server/app/util/page"
)

// Service 角色和权限管理服务
type Service interface {
	RegisterPermissions() error                                                                                                            // 注册后台权限
	CheckUserHasPermission(userId int64, path string) error                                                                                // 判断用户是否含有权限
	GetPermissionEnum(refresh bool) (map[string]string, error)                                                                             // 获取权限枚举
	CreatePermission(data *model.RbacPermission) error                                                                                     // 新增权限数据
	SelectPermission(where *repositoryRbacPermission.SelectPermission, queryPage *page.Query) (*page.Result[*model.RbacPermission], error) // 查询权限数据
	UpdatePermissionByIds(ids []int64, data *repositoryRbacPermission.UpdatePermission) error                                              // 根据id集合更新权限
	DeletePermissionByIds(ids []int64) error                                                                                               // 根据ID集合删除权限

	GetRoleNameEnum(refresh bool) (map[int64]string, error)                                                        // 获取角色名称枚举
	GetRoleInfoById(id int64) (*Role, error)                                                                       // 获取角色详情
	CreateRole(name string, status int, menuIds []int64) error                                                     // 创建角色
	SelectRole(where *repositoryRbacRole.SelectRole, queryPage *page.Query) (*page.Result[*model.RbacRole], error) // 查询角色数据
	UpdateRole(id int64, data *repositoryRbacRole.UpdateRole, menuIds *[]int64) error                              // 修改角色
	DeleteRoleByIds(ids []int64) error                                                                             // 根据ID集合删除角色

	GetUserMenuTree(userId int64) []*UserMenuTree                                                                                                  // 获取用户菜单
	GetAllMenuTreeByDirAndPage() []*MenuTree                                                                                                       // 获取所有菜单
	GetAllMenuTreeByStatusEnabled() []*MenuTree                                                                                                    // 获取角色菜单树
	GetMenuOrControlInfoById(id int64) (interface{}, error)                                                                                        // 获取页面或控件信息
	GetPageControlsByUserId(userId int64, pageCode string) []*UserControl                                                                          // 根据用户ID获取页面控件
	GetPageControlsByMenuId(id int64, where *repositoryRbacMenu.SelectMenu, queryPage *page.Query) (*page.Result[*Control], error)                 // 根据菜单ID获取页面控件
	CreateMenuOrControl(parentId int64, code string, name string, icon string, menuType int, sort int, status int, permissionCodes []string) error // 创建菜单或控件数据
	UpdateMenuOrControl(id int64, data *repositoryRbacMenu.UpdateMenu, permissionCodes *[]string) error                                            // 更新菜单或控件数据
	DeleteMenuOrControlByIds(ids []int64) error                                                                                                    // 根据ID列表删除菜单或控件数据

	LockRolesForAssignment(currentRoleIds, roleIds []int64) (func(), error) // 分配角色前锁定并校验角色
	ClearUserRoleCache(userId int64)                                        // 清理用户角色缓存
}

// service 注入结构
type service struct {
	repositoryAdminRole          repositoryAdminRole.Interface
	repositoryRbacRole           repositoryRbacRole.Interface
	repositoryRbacRoleMenu       repositoryRbacRoleMenu.Interface
	repositoryRbacMenu           repositoryRbacMenu.Interface
	repositoryRbacMenuPermission repositoryRbacMenuPermission.Interface
	repositoryRbacPermission     repositoryRbacPermission.Interface
	database                     *database.Database
	cache                        cache.Interface
}

// NewService 实例化权限管理服务
func NewService(repositoryAdminRole repositoryAdminRole.Interface, repositoryRbacRole repositoryRbacRole.Interface, repositoryRbacRoleMenu repositoryRbacRoleMenu.Interface, repositoryRbacMenu repositoryRbacMenu.Interface, repositoryRbacMenuPermission repositoryRbacMenuPermission.Interface, repositoryRbacPermission repositoryRbacPermission.Interface, database *database.Database, cache cache.Interface) *service {
	return &service{
		repositoryAdminRole:          repositoryAdminRole,
		repositoryRbacRole:           repositoryRbacRole,
		repositoryRbacRoleMenu:       repositoryRbacRoleMenu,
		repositoryRbacMenu:           repositoryRbacMenu,
		repositoryRbacMenuPermission: repositoryRbacMenuPermission,
		repositoryRbacPermission:     repositoryRbacPermission,
		database:                     database,
		cache:                        cache,
	}
}
