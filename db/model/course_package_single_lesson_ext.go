package model

// CoursePackageSingleLessonExtModel 单节课附属扩展模型（存放通知标记等非核心辅助字段）。
type CoursePackageSingleLessonExtModel struct {
	ID                           int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	LessonID                     string `gorm:"column:lesson_id" json:"lesson_id"`
	UID                          int64  `gorm:"column:uid" json:"uid"`
	PackageID                    string `gorm:"column:package_id" json:"package_id"`
	SendMsgTrainSummaryToUser    bool   `gorm:"column:send_msg_train_summary_to_user" json:"send_msg_train_summary_to_user"`
	SendMsgTrainSummaryToUserTs  int64  `gorm:"column:send_msg_train_summary_to_user_ts" json:"send_msg_train_summary_to_user_ts"`
	CreatedTs                    int64  `gorm:"column:created_ts" json:"created_ts"`
	UpdatedTs                    int64  `gorm:"column:updated_ts" json:"updated_ts"`
}
