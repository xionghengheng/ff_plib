package dao

import (
	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	officialArchiveProfileTableName    = "official_archive_profile"
	officialArchiveAttachmentTableName = "official_archive_attachment"
	officialArchiveLogTableName        = "official_archive_log"
	defaultOfficialArchiveLogLimit     = 100
)

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveProfileListByType(targetType int) ([]model.OfficialArchiveProfileModel, error) {
	var records []model.OfficialArchiveProfileModel
	err := db.Get().Table(officialArchiveProfileTableName).
		Where("target_type = ?", targetType).
		Find(&records).Error
	return records, err
}

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveProfile(targetType, targetID int) (*model.OfficialArchiveProfileModel, error) {
	record := new(model.OfficialArchiveProfileModel)
	err := db.Get().Table(officialArchiveProfileTableName).
		Where("target_type = ? AND target_id = ?", targetType, targetID).
		First(record).Error
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (imp *OfficialArchiveInterfaceImp) SaveOfficialArchiveProfile(profile *model.OfficialArchiveProfileModel) error {
	cli := db.Get()
	existing := new(model.OfficialArchiveProfileModel)
	err := cli.Table(officialArchiveProfileTableName).
		Where("target_type = ? AND target_id = ?", profile.TargetType, profile.TargetID).
		First(existing).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return cli.Table(officialArchiveProfileTableName).Create(profile).Error
		}
		return err
	}
	profile.ID = existing.ID
	updates := map[string]interface{}{
		"real_name":           profile.RealName,
		"intro_remark":        profile.IntroRemark,
		"legal_person_name":   profile.LegalPersonName,
		"contact_name":        profile.ContactName,
		"contact_phone":       profile.ContactPhone,
		"gym_address":         profile.GymAddress,
		"contract_start_date": profile.ContractStartDate,
		"contract_end_date":   profile.ContractEndDate,
		"updated_by":          profile.UpdatedBy,
		"updated_ts":          profile.UpdatedTs,
	}
	return cli.Table(officialArchiveProfileTableName).
		Model(&model.OfficialArchiveProfileModel{}).
		Where("id = ?", existing.ID).
		Updates(updates).Error
}

func (imp *OfficialArchiveInterfaceImp) GetActiveOfficialArchiveAttachmentsByType(targetType int) ([]model.OfficialArchiveAttachmentModel, error) {
	var records []model.OfficialArchiveAttachmentModel
	err := db.Get().Table(officialArchiveAttachmentTableName).
		Where("target_type = ? AND is_active = ?", targetType, true).
		Order("id ASC").
		Find(&records).Error
	return records, err
}

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveAttachmentsByTarget(targetType, targetID int, activeOnly bool) ([]model.OfficialArchiveAttachmentModel, error) {
	var records []model.OfficialArchiveAttachmentModel
	query := db.Get().Table(officialArchiveAttachmentTableName).
		Where("target_type = ? AND target_id = ?", targetType, targetID)
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	err := query.Order("version DESC, id DESC").Find(&records).Error
	return records, err
}

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveAttachmentByID(id int64) (*model.OfficialArchiveAttachmentModel, error) {
	record := new(model.OfficialArchiveAttachmentModel)
	err := db.Get().Table(officialArchiveAttachmentTableName).
		Where("id = ?", id).
		First(record).Error
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveMaxVersion(targetType, targetID int, category string) (int, error) {
	type maxVerRow struct {
		MaxVersion int `gorm:"column:max_version"`
	}
	var row maxVerRow
	err := db.Get().Table(officialArchiveAttachmentTableName).
		Select("COALESCE(MAX(version), 0) AS max_version").
		Where("target_type = ? AND target_id = ? AND category = ?", targetType, targetID, category).
		Scan(&row).Error
	return row.MaxVersion, err
}

func (imp *OfficialArchiveInterfaceImp) AddOfficialArchiveAttachment(att *model.OfficialArchiveAttachmentModel) error {
	return db.Get().Table(officialArchiveAttachmentTableName).Create(att).Error
}

// ReplaceOfficialArchiveCategoryAttachments 在同一事务内将该类别原有生效附件置为历史版本，并写入新版本。
func (imp *OfficialArchiveInterfaceImp) ReplaceOfficialArchiveCategoryAttachments(targetType, targetID int, category string, newAtt *model.OfficialArchiveAttachmentModel) error {
	return db.Get().Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(officialArchiveAttachmentTableName).
			Where("target_type = ? AND target_id = ? AND category = ? AND is_active = ?", targetType, targetID, category, true).
			Update("is_active", false).Error; err != nil {
			return err
		}
		return tx.Table(officialArchiveAttachmentTableName).Create(newAtt).Error
	})
}

func (imp *OfficialArchiveInterfaceImp) DeactivateOfficialArchiveAttachment(id int64) error {
	return db.Get().Table(officialArchiveAttachmentTableName).
		Where("id = ?", id).
		Update("is_active", false).Error
}

func (imp *OfficialArchiveInterfaceImp) AddOfficialArchiveLog(log *model.OfficialArchiveLogModel) error {
	return db.Get().Table(officialArchiveLogTableName).Create(log).Error
}

func (imp *OfficialArchiveInterfaceImp) GetOfficialArchiveLogList(targetType, targetID int, limit int) ([]model.OfficialArchiveLogModel, error) {
	if limit <= 0 {
		limit = defaultOfficialArchiveLogLimit
	}
	var records []model.OfficialArchiveLogModel
	err := db.Get().Table(officialArchiveLogTableName).
		Where("target_type = ? AND target_id = ?", targetType, targetID).
		Order("created_ts DESC, id DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}
