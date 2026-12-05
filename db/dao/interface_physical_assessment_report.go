package dao

import "github.com/xionghengheng/ff_plib/db/model"

// PhysicalAssessmentReportInterface 体测报告数据访问接口。
type PhysicalAssessmentReportInterface interface {
	// CreatePhysicalAssessmentReport 创建单个阶段的报告记录。
	CreatePhysicalAssessmentReport(report *model.PhysicalAssessmentReportModel) error

	// GetPhysicalAssessmentReport 获取课包指定阶段的报告。
	GetPhysicalAssessmentReport(packageID string, reportType int) (*model.PhysicalAssessmentReportModel, error)

	// GetPhysicalAssessmentReportByReportID 根据报告 ID 获取报告详情。
	GetPhysicalAssessmentReportByReportID(reportID string) (*model.PhysicalAssessmentReportModel, error)

	// GetPhysicalAssessmentReportListByPackageID 获取课包下全部三个阶段的报告。
	GetPhysicalAssessmentReportListByPackageID(packageID string) ([]model.PhysicalAssessmentReportModel, error)

	// GetPhysicalAssessmentReportListByUid 获取用户全部体测报告，按创建时间倒序。
	GetPhysicalAssessmentReportListByUid(uid int64) ([]model.PhysicalAssessmentReportModel, error)

	// GetPhysicalAssessmentReportListByStatus 按提交时间倒序游标分页获取指定状态的体测报告。
	// 首页传 lastReportID=""；后续传上一页最后一条记录的 submit_ts 和 report_id。
	GetPhysicalAssessmentReportListByStatus(status int, lastSubmitTs int64, lastReportID string, limit int) ([]model.PhysicalAssessmentReportModel, error)

	// UnlockPhysicalAssessmentReport 将待解锁报告原子地变更为未提交；已解锁或已提交时不回退。
	UnlockPhysicalAssessmentReport(packageID string, reportType int, unlockTs int64) error

	// SubmitPhysicalAssessmentReport 保存报告内容；未提交和已提交的报告均允许更新。
	SubmitPhysicalAssessmentReport(reportID string, submitTs int64, mapUpdates map[string]interface{}) error

	// UpdatePhysicalAssessmentReportFields 通用更新报告字段，供后台修改任意字段；自动写入 update_ts。
	UpdatePhysicalAssessmentReportFields(reportID string, updateTs int64, mapUpdates map[string]interface{}) error
}

// PhysicalAssessmentReportInterfaceImp 体测报告数据访问实现。
type PhysicalAssessmentReportInterfaceImp struct{}

// ImpPhysicalAssessmentReport 体测报告 DAO 实例。
var ImpPhysicalAssessmentReport PhysicalAssessmentReportInterface = &PhysicalAssessmentReportInterfaceImp{}
