package dao

import (
	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	lowRemainLessonPoolTableName      = "low_remain_lesson_pool_record"
	defaultLowRemainLessonPoolPageLim = 500
)

func (imp *LowRemainLessonPoolInterfaceImp) HasAnyLowRemainLessonPoolRecord() (bool, error) {
	record := new(model.LowRemainLessonPoolRecordModel)
	err := db.Get().Table(lowRemainLessonPoolTableName).Select("id").Limit(1).First(record).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return record.ID > 0, nil
}

func (imp *LowRemainLessonPoolInterfaceImp) GetActiveLowRemainLessonPoolRecordList(lastID int64, limit int) ([]model.LowRemainLessonPoolRecordModel, error) {
	if limit <= 0 {
		limit = defaultLowRemainLessonPoolPageLim
	}
	var records []model.LowRemainLessonPoolRecordModel
	query := db.Get().Table(lowRemainLessonPoolTableName).
		Where("status = ?", model.LowRemainLessonPoolStatusActive)
	if lastID > 0 {
		query = query.Where("id > ?", lastID)
	}
	err := query.Order("id ASC").Limit(limit).Find(&records).Error
	return records, err
}

func (imp *LowRemainLessonPoolInterfaceImp) AddLowRemainLessonPoolRecord(record *model.LowRemainLessonPoolRecordModel) error {
	return db.Get().Table(lowRemainLessonPoolTableName).Create(record).Error
}

func (imp *LowRemainLessonPoolInterfaceImp) MarkLowRemainLessonPoolRecordExited(id int64, exitDate int, exitTs int64, exitReason int) error {
	updates := map[string]interface{}{
		"status":      model.LowRemainLessonPoolStatusExited,
		"exit_date":   exitDate,
		"exit_ts":     exitTs,
		"exit_reason": exitReason,
		"updated_ts":  exitTs,
	}
	return db.Get().Table(lowRemainLessonPoolTableName).
		Model(&model.LowRemainLessonPoolRecordModel{}).
		Where("id = ? AND status = ?", id, model.LowRemainLessonPoolStatusActive).
		Updates(updates).Error
}

func (imp *LowRemainLessonPoolInterfaceImp) GetLowRemainLessonPoolRecordListByEnterDateRange(startDate int, endDate int, excludeInitStock bool, lastID int64, limit int) ([]model.LowRemainLessonPoolRecordModel, error) {
	if limit <= 0 {
		limit = defaultLowRemainLessonPoolPageLim
	}
	var records []model.LowRemainLessonPoolRecordModel
	query := db.Get().Table(lowRemainLessonPoolTableName).
		Where("enter_date >= ? AND enter_date <= ?", startDate, endDate)
	if excludeInitStock {
		query = query.Where("is_init_stock = ?", false)
	}
	if lastID > 0 {
		query = query.Where("id > ?", lastID)
	}
	err := query.Order("id ASC").Limit(limit).Find(&records).Error
	return records, err
}
