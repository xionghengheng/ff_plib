package dao

import (
	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	alertPoolRecordTableName = "alert_pool_record"
	defaultAlertPoolPageLim  = 500
)

func (imp *AlertPoolInterfaceImp) HasAnyAlertPoolRecord(poolType string) (bool, error) {
	record := new(model.AlertPoolRecordModel)
	err := db.Get().Table(alertPoolRecordTableName).
		Select("id").
		Where("pool_type = ?", poolType).
		Limit(1).
		First(record).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return record.ID > 0, nil
}

func (imp *AlertPoolInterfaceImp) GetActiveAlertPoolRecordList(poolType string, lastID int64, limit int) ([]model.AlertPoolRecordModel, error) {
	if limit <= 0 {
		limit = defaultAlertPoolPageLim
	}
	var records []model.AlertPoolRecordModel
	query := db.Get().Table(alertPoolRecordTableName).
		Where("pool_type = ? AND status = ?", poolType, model.AlertPoolStatusActive)
	if lastID > 0 {
		query = query.Where("id > ?", lastID)
	}
	err := query.Order("id ASC").Limit(limit).Find(&records).Error
	return records, err
}

func (imp *AlertPoolInterfaceImp) AddAlertPoolRecord(record *model.AlertPoolRecordModel) error {
	return db.Get().Table(alertPoolRecordTableName).Create(record).Error
}

func (imp *AlertPoolInterfaceImp) MarkAlertPoolRecordExited(id int64, exitDate int, exitTs int64, exitReason int) error {
	updates := map[string]interface{}{
		"status":      model.AlertPoolStatusExited,
		"exit_date":   exitDate,
		"exit_ts":     exitTs,
		"exit_reason": exitReason,
		"updated_ts":  exitTs,
	}
	return db.Get().Table(alertPoolRecordTableName).
		Model(&model.AlertPoolRecordModel{}).
		Where("id = ? AND status = ?", id, model.AlertPoolStatusActive).
		Updates(updates).Error
}

func (imp *AlertPoolInterfaceImp) GetAlertPoolRecordByID(id int64) (*model.AlertPoolRecordModel, error) {
	record := new(model.AlertPoolRecordModel)
	err := db.Get().Table(alertPoolRecordTableName).Where("id = ?", id).First(record).Error
	return record, err
}

func (imp *AlertPoolInterfaceImp) UpdateAlertPoolRecordRemark(id int64, remark string, updatedBy string, updatedTs int64) error {
	updates := map[string]interface{}{
		"remark":     remark,
		"updated_by": updatedBy,
		"updated_ts": updatedTs,
	}
	return db.Get().Table(alertPoolRecordTableName).
		Model(&model.AlertPoolRecordModel{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (imp *AlertPoolInterfaceImp) GetAlertPoolRecordListByEnterDateRange(poolType string, startDate int, endDate int, excludeInitStock bool, lastID int64, limit int) ([]model.AlertPoolRecordModel, error) {
	if limit <= 0 {
		limit = defaultAlertPoolPageLim
	}
	var records []model.AlertPoolRecordModel
	query := db.Get().Table(alertPoolRecordTableName).
		Where("pool_type = ? AND enter_date >= ? AND enter_date <= ?", poolType, startDate, endDate)
	if excludeInitStock {
		query = query.Where("is_init_stock = ?", false)
	}
	if lastID > 0 {
		query = query.Where("id > ?", lastID)
	}
	err := query.Order("id ASC").Limit(limit).Find(&records).Error
	return records, err
}
