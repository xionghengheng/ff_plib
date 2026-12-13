package model

// 双线交付 11 个标准节点 key（首购展示 1~11，续费仅展示 7~11）
const (
	DeliveryNodeTrial5Q             = "trial_5q"              // 1. 试课群发5问
	DeliveryNodeTrialRemind         = "trial_remind"          // 2. 试课前1小时提醒
	DeliveryNodeTrial5QData         = "trial_5q_data"         // 3. 上传5问基础数据
	DeliveryNodeTrialAssessment     = "trial_assessment"      // 4. 上传试课体测记录
	DeliveryNodeBuyIcebreak         = "buy_icebreak"          // 5. 添加好友并破冰
	DeliveryNodeFirstLessonFeedback = "first_lesson_feedback" // 6. 首节课满意度反馈
	DeliveryNodeMidAssessment       = "mid_assessment"        // 7. 中期体测
	DeliveryNodeMidFeedback         = "mid_feedback"          // 8. 中期反馈跟进
	DeliveryNodeFinalAssessment     = "final_assessment"      // 9. 末期体测
	DeliveryNodeFinalFeedback       = "final_feedback"        // 10. 末期反馈
	DeliveryNodeRenewalTrack        = "renewal_track"         // 11. 续费追踪
)

// 双线交付操作日志动作
const (
	DeliveryActionComplete     = "complete"
	DeliveryActionRevoke       = "revoke"
	DeliveryActionUpdateRemark = "update_remark"
)

// DeliveryProgressNodeModel 双线交付进度节点状态模型。
type DeliveryProgressNodeModel struct {
	ID             int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	UID            int64  `gorm:"column:uid" json:"uid"`
	PackageID      string `gorm:"column:package_id" json:"package_id"`
	NodeKey        string `gorm:"column:node_key" json:"node_key"`
	IsCompleted    bool   `gorm:"column:is_completed" json:"is_completed"`
	ManualOverride bool   `gorm:"column:manual_override" json:"manual_override"`
	Remark         string `gorm:"column:remark" json:"remark"`
	CompletedBy    string `gorm:"column:completed_by" json:"completed_by"`
	CompletedTs    int64  `gorm:"column:completed_ts" json:"completed_ts"`
	UpdatedBy      string `gorm:"column:updated_by" json:"updated_by"`
	UpdatedTs      int64  `gorm:"column:updated_ts" json:"updated_ts"`
}

// DeliveryProgressLogModel 双线交付进度操作日志模型。
type DeliveryProgressLogModel struct {
	ID           int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	UID          int64  `gorm:"column:uid" json:"uid"`
	PackageID    string `gorm:"column:package_id" json:"package_id"`
	NodeKey      string `gorm:"column:node_key" json:"node_key"`
	OperatorName string `gorm:"column:operator_name" json:"operator_name"`
	Action       string `gorm:"column:action" json:"action"`
	Summary      string `gorm:"column:summary" json:"summary"`
	CreatedTs    int64  `gorm:"column:created_ts" json:"created_ts"`
}
