package dao

import "github.com/xionghengheng/ff_plib/db/model"

// AdminAccountInterface 管理平台账号接口，参数校验、密码摘要和时间字段由业务层负责。
type AdminAccountInterface interface {
	// GetAdminAccountByUsername 按登录账号查询；不存在时返回 gorm.ErrRecordNotFound。
	GetAdminAccountByUsername(username string) (*model.AdminAccountModel, error)
	// GetAdminAccountByID 按账号 ID 查询；不存在时返回 gorm.ErrRecordNotFound。
	GetAdminAccountByID(id int64) (*model.AdminAccountModel, error)
	// GetAdminAccountList 查询全部账号，按 ID 升序。
	GetAdminAccountList() ([]model.AdminAccountModel, error)
	// AddAdminAccount 新增账号，自增 ID 回填到 record；账号重复时返回数据库唯一键错误。
	AddAdminAccount(record *model.AdminAccountModel) error
	// UpdateAdminAccount 按账号 ID 更新指定字段，支持写入零值。
	UpdateAdminAccount(id int64, updates map[string]interface{}) error
	// DeleteAdminAccount 按账号 ID 删除。
	DeleteAdminAccount(id int64) error
}

type AdminAccountInterfaceImp struct{}

var ImpAdminAccount AdminAccountInterface = &AdminAccountInterfaceImp{}

var _ AdminAccountInterface = (*AdminAccountInterfaceImp)(nil)

// AdminRoleTabPermissionInterface 管理平台角色 tab 权限接口。
type AdminRoleTabPermissionInterface interface {
	// GetAdminRoleTabPermissionList 查询角色权限，role=0 查全部，否则按角色过滤；按角色、ID 升序。
	GetAdminRoleTabPermissionList(role int) ([]model.AdminRoleTabPermissionModel, error)
	// SaveAdminRoleTabPermissions 在同一事务内按 (role, tab_key) 覆盖写入：
	// 已存在则更新 allowed/updated_by/updated_ts，不存在则插入。
	SaveAdminRoleTabPermissions(records []model.AdminRoleTabPermissionModel) error
}

type AdminRoleTabPermissionInterfaceImp struct{}

var ImpAdminRoleTabPermission AdminRoleTabPermissionInterface = &AdminRoleTabPermissionInterfaceImp{}

var _ AdminRoleTabPermissionInterface = (*AdminRoleTabPermissionInterfaceImp)(nil)
