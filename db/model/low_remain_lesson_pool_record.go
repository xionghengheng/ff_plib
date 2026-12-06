package model

// 付费课包剩余课时(<5节)预警池记录状态。
const (
	LowRemainLessonPoolStatusActive = 1 // 在池中
	LowRemainLessonPoolStatusExited = 2 // 已出池
)

// 付费课包剩余课时(<5节)预警池出池原因。
const (
	LowRemainLessonPoolExitReasonNone           = 0 // 未出池
	LowRemainLessonPoolExitReasonRenewal        = 1 // 续费/新购回升（>=5节）
	LowRemainLessonPoolExitReasonNoValidPackage = 2 // 无有效付费课包（全部退费/归0）
)

// LowRemainLessonPoolRecordModel 付费课包剩余课时(<5节)预警池进出记录，对应 low_remain_lesson_pool_record 表。
type LowRemainLessonPoolRecordModel struct {
	ID                   int64 `json:"id"`
	Uid                  int64 `json:"uid"`
	EnterDate            int   `json:"enter_date"`
	EnterTs              int64 `json:"enter_ts"`
	EnterTotalCnt        int   `json:"enter_total_cnt"`
	EnterRemainCnt       int   `json:"enter_remain_cnt"`
	EnterLatestPackageTs int64 `json:"enter_latest_package_ts"`
	IsInitStock          bool  `json:"is_init_stock"`
	Status               int   `json:"status"`
	ExitDate             int   `json:"exit_date"`
	ExitTs               int64 `json:"exit_ts"`
	ExitReason           int   `json:"exit_reason"`
	CoachID              int   `json:"coach_id"`
	CreatedTs            int64 `json:"created_ts"`
	UpdatedTs            int64 `json:"updated_ts"`
}
