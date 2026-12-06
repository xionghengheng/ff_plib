package dao

import "github.com/xionghengheng/ff_plib/db/model"

// AlertPoolInterface 用户预警池通用数据访问接口。
type AlertPoolInterface interface {
	// HasAnyAlertPoolRecord 检查指定预警池是否已有任意记录，用于区分首次上线存量初始化与日常增量扫描。
	HasAnyAlertPoolRecord(poolType string) (bool, error)

	// GetActiveAlertPoolRecordList 按 id 升序游标分页获取指定预警池当前在池（status=1）记录。
	// 首页传 lastID=0；后续传上一页最后一条记录的 id。
	GetActiveAlertPoolRecordList(poolType string, lastID int64, limit int) ([]model.AlertPoolRecordModel, error)

	// AddAlertPoolRecord 新增一条预警池入池记录。
	AddAlertPoolRecord(record *model.AlertPoolRecordModel) error

	// MarkAlertPoolRecordExited 将指定在池记录原子标记为已出池。
	MarkAlertPoolRecordExited(id int64, exitDate int, exitTs int64, exitReason int) error

	// GetAlertPoolRecordByID 根据记录 ID 获取单条预警池记录。
	GetAlertPoolRecordByID(id int64) (*model.AlertPoolRecordModel, error)

	// UpdateAlertPoolRecordRemark 更新指定预警池记录的人工跟进备注。
	UpdateAlertPoolRecordRemark(id int64, remark string, updatedBy string, updatedTs int64) error

	// GetAlertPoolRecordListByEnterDateRange 按预警池类型与入池日期区间游标分页查询记录（按 id 升序）。
	// excludeInitStock=true 时仅返回非上线初始化存量的新增记录。
	GetAlertPoolRecordListByEnterDateRange(poolType string, startDate int, endDate int, excludeInitStock bool, lastID int64, limit int) ([]model.AlertPoolRecordModel, error)
}

// AlertPoolInterfaceImp 预警池数据访问实现。
type AlertPoolInterfaceImp struct{}

// ImpAlertPool 预警池通用 DAO 实例。
var ImpAlertPool AlertPoolInterface = &AlertPoolInterfaceImp{}
