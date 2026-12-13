package dao

import "github.com/xionghengheng/ff_plib/db/model"

// OfficialArchiveInterface 官方档案（教练/门店）主表、附件表及操作日志 DAO 接口。
type OfficialArchiveInterface interface {
	GetOfficialArchiveProfileListByType(targetType int) ([]model.OfficialArchiveProfileModel, error)
	GetOfficialArchiveProfile(targetType, targetID int) (*model.OfficialArchiveProfileModel, error)
	SaveOfficialArchiveProfile(profile *model.OfficialArchiveProfileModel) error

	GetActiveOfficialArchiveAttachmentsByType(targetType int) ([]model.OfficialArchiveAttachmentModel, error)
	GetOfficialArchiveAttachmentsByTarget(targetType, targetID int, activeOnly bool) ([]model.OfficialArchiveAttachmentModel, error)
	GetOfficialArchiveAttachmentByID(id int64) (*model.OfficialArchiveAttachmentModel, error)
	GetOfficialArchiveMaxVersion(targetType, targetID int, category string) (int, error)
	AddOfficialArchiveAttachment(att *model.OfficialArchiveAttachmentModel) error
	ReplaceOfficialArchiveCategoryAttachments(targetType, targetID int, category string, newAtt *model.OfficialArchiveAttachmentModel) error
	DeactivateOfficialArchiveAttachment(id int64) error

	AddOfficialArchiveLog(log *model.OfficialArchiveLogModel) error
	GetOfficialArchiveLogList(targetType, targetID int, limit int) ([]model.OfficialArchiveLogModel, error)
}

type OfficialArchiveInterfaceImp struct{}

var ImpOfficialArchive OfficialArchiveInterface = &OfficialArchiveInterfaceImp{}
