package dao

import "github.com/xionghengheng/ff_plib/db/model"

// LowRemainLessonPoolInterface 付费课包剩余课时(<5节)预警池数据访问接口。
type LowRemainLessonPoolInterface interface {
	// HasAnyLowRemainLessonPoolRecord 检查表中是否已有任意记录，用于区分首次上线存量初始化与日常增量扫描。
	HasAnyLowRemainLessonPoolRecord() (bool, error)

	// GetActiveLowRemainLessonPoolRecordList 按 id 升序游标分页获取当前在池（status=1）记录。
	// 首页传 lastID=0；后续传上一页最后一条记录的 id。
	GetActiveLowRemainLessonPoolRecordList(lastID int64, limit int) ([]model.LowRemainLessonPoolRecordModel, error)

	// AddLowRemainLessonPoolRecord 新增一条入池记录。
	AddLowRemainLessonPoolRecord(record *model.LowRemainLessonPoolRecordModel) error

	// MarkLowRemainLessonPoolRecordExited 将指定在池记录原子标记为已出池。
	MarkLowRemainLessonPoolRecordExited(id int64, exitDate int, exitTs int64, exitReason int) error

	// GetLowRemainLessonPoolRecordListByEnterDateRange 按入池日期区间游标分页查询记录（按 id 升序）。
	// excludeInitStock=true 时仅返回非上线初始化存量的新增记录。
	GetLowRemainLessonPoolRecordListByEnterDateRange(startDate int, endDate int, excludeInitStock bool, lastID int64, limit int) ([]model.LowRemainLessonPoolRecordModel, error)
}

// LowRemainLessonPoolInterfaceImp 预警池数据访问实现。
type LowRemainLessonPoolInterfaceImp struct{}

// ImpLowRemainLessonPool 预警池 DAO 实例。
var ImpLowRemainLessonPool LowRemainLessonPoolInterface = &LowRemainLessonPoolInterfaceImp{}
