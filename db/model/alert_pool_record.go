package model

// 预警池类型定义。新增监控指标只需新增 pool_type，无需建新表。
const (
	AlertPoolTypeLowRemainLt5 = "low_remain_lt5" // 付费课包剩余课时 < 5 节（0~4 节）
	AlertPoolTypeSilentGt7d   = "silent_gt7d"    // 沉默用户 > 7 天未上课（预留）
)

// 预警池记录状态。
const (
	AlertPoolStatusActive = 1 // 在池中
	AlertPoolStatusExited = 2 // 已出池
)

// 预警池通用出池原因。
const (
	AlertPoolExitReasonNone           = 0 // 未出池
	AlertPoolExitReasonResolved       = 1 // 预警条件解除（如续费回升、复课等）
	AlertPoolExitReasonNoValidPackage = 2 // 无有效付费课包（全部退费/归0）
)

// AlertPoolRecordModel 用户预警池通用进出记录，对应 alert_pool_record 表。
type AlertPoolRecordModel struct {
	ID           int64  `json:"id"`
	PoolType     string `json:"pool_type"`
	Uid          int64  `json:"uid"`
	EnterDate    int    `json:"enter_date"`
	EnterTs      int64  `json:"enter_ts"`
	IsInitStock  bool   `json:"is_init_stock"`
	Status       int    `json:"status"`
	ExitDate     int    `json:"exit_date"`
	ExitTs       int64  `json:"exit_ts"`
	ExitReason   int    `json:"exit_reason"`
	CoachID      int    `json:"coach_id"`
	SnapshotJSON string `json:"snapshot_json"`
	Remark       string `json:"remark"`
	UpdatedBy    string `json:"updated_by"`
	CreatedTs    int64  `json:"created_ts"`
	UpdatedTs    int64  `json:"updated_ts"`
}
