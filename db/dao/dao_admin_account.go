package dao

import (
	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	adminAccountTableName           = "admin_account"
	adminRoleTabPermissionTableName = "admin_role_tab_permission"
)

func (imp *AdminAccountInterfaceImp) GetAdminAccountByUsername(username string) (*model.AdminAccountModel, error) {
	record := new(model.AdminAccountModel)
	err := db.Get().Table(adminAccountTableName).Where("username = ?", username).First(record).Error
	return record, err
}

func (imp *AdminAccountInterfaceImp) GetAdminAccountByID(id int64) (*model.AdminAccountModel, error) {
	record := new(model.AdminAccountModel)
	err := db.Get().Table(adminAccountTableName).Where("id = ?", id).First(record).Error
	return record, err
}

func (imp *AdminAccountInterfaceImp) GetAdminAccountList() ([]model.AdminAccountModel, error) {
	var records []model.AdminAccountModel
	err := db.Get().Table(adminAccountTableName).Order("id ASC").Find(&records).Error
	return records, err
}

func (imp *AdminAccountInterfaceImp) AddAdminAccount(record *model.AdminAccountModel) error {
	return db.Get().Table(adminAccountTableName).Create(record).Error
}

func (imp *AdminAccountInterfaceImp) UpdateAdminAccount(id int64, updates map[string]interface{}) error {
	return db.Get().Table(adminAccountTableName).Where("id = ?", id).Updates(updates).Error
}

func (imp *AdminAccountInterfaceImp) DeleteAdminAccount(id int64) error {
	return db.Get().Table(adminAccountTableName).Where("id = ?", id).Delete(&model.AdminAccountModel{}).Error
}

func (imp *AdminRoleTabPermissionInterfaceImp) GetAdminRoleTabPermissionList(role int) ([]model.AdminRoleTabPermissionModel, error) {
	var records []model.AdminRoleTabPermissionModel
	query := db.Get().Table(adminRoleTabPermissionTableName)
	if role != 0 {
		query = query.Where("role = ?", role)
	}
	err := query.Order("role ASC, id ASC").Find(&records).Error
	return records, err
}

func (imp *AdminRoleTabPermissionInterfaceImp) SaveAdminRoleTabPermissions(records []model.AdminRoleTabPermissionModel) error {
	if len(records) == 0 {
		return nil
	}
	return db.Get().Transaction(func(tx *gorm.DB) error {
		for _, record := range records {
			err := tx.Exec(`INSERT INTO admin_role_tab_permission (role, tab_key, allowed, updated_by, created_ts, updated_ts)
VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE allowed = VALUES(allowed), updated_by = VALUES(updated_by), updated_ts = VALUES(updated_ts)`,
				record.Role, record.TabKey, record.Allowed, record.UpdatedBy, record.CreatedTs, record.UpdatedTs).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}
