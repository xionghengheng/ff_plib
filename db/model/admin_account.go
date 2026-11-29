package model

// 管理平台账号角色。
const (
	AdminRoleSuperAdmin = 1 // 全量管理，拥有全部 tab 权限，不受角色权限表约束
	AdminRoleSales      = 2 // 销售顾问
	AdminRoleDelivery   = 3 // 交付顾问
	AdminRoleTrial      = 4 // 试岗同学
)

// 管理平台账号状态。
const (
	AdminAccountStatusEnabled  = 1 // 启用
	AdminAccountStatusDisabled = 2 // 停用
)

// AdminAccountModel 管理平台账号，对应 admin_account 表。
type AdminAccountModel struct {
	ID           int64  `json:"id"`         // 账号 ID
	Username     string `json:"username"`   // 登录账号，唯一
	PasswordHash string `json:"-"`          // 密码摘要，不对外输出
	PasswordSalt string `json:"-"`          // 密码盐，不对外输出
	Role         int    `json:"role"`       // 角色：1=全量管理，2=销售顾问，3=交付顾问，4=试岗同学
	Status       int    `json:"status"`     // 状态：1=启用，2=停用
	CreatedBy    string `json:"created_by"` // 创建人账号
	CreatedTs    int64  `json:"created_ts"` // 创建时间，Unix 秒
	UpdatedTs    int64  `json:"updated_ts"` // 最近修改时间，Unix 秒
}

// AdminRoleTabPermissionModel 管理平台角色 tab 访问权限，对应 admin_role_tab_permission 表。
type AdminRoleTabPermissionModel struct {
	ID        int64  `json:"id"`         // 记录 ID
	Role      int    `json:"role"`       // 角色，取值同 AdminAccountModel.Role
	TabKey    string `json:"tab_key"`    // 管理后台 tab 标识
	Allowed   bool   `json:"allowed"`    // 是否允许访问
	UpdatedBy string `json:"updated_by"` // 最近修改人账号
	CreatedTs int64  `json:"created_ts"` // 创建时间，Unix 秒
	UpdatedTs int64  `json:"updated_ts"` // 最近修改时间，Unix 秒
}
