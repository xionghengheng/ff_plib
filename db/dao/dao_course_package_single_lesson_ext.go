package dao

import (
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const coursePackageSingleLessonExtTableName = "course_package_single_lesson_ext"

func (imp *CoursePackageSingleLessonExtInterfaceImp) GetLessonExtByLessonID(lessonID string) (*model.CoursePackageSingleLessonExtModel, error) {
	record := new(model.CoursePackageSingleLessonExtModel)
	err := db.Get().Table(coursePackageSingleLessonExtTableName).
		Where("lesson_id = ?", lessonID).
		First(record).Error
	if err != nil {
		return nil, err
	}
	return record, nil
}

// TryMarkTrainSummaryNotifiedToUser 通过 INSERT IGNORE + 条件 UPDATE 保证并发下每节课最多只有一次返回 true。
func (imp *CoursePackageSingleLessonExtInterfaceImp) TryMarkTrainSummaryNotifiedToUser(uid int64, packageID, lessonID string, nowTs int64) (bool, error) {
	cli := db.Get()
	if err := cli.Exec(
		"INSERT IGNORE INTO "+coursePackageSingleLessonExtTableName+
			" (lesson_id, uid, package_id, send_msg_train_summary_to_user, send_msg_train_summary_to_user_ts, created_ts, updated_ts)"+
			" VALUES (?, ?, ?, 0, 0, ?, ?)",
		lessonID, uid, packageID, nowTs, nowTs,
	).Error; err != nil {
		return false, err
	}

	res := cli.Table(coursePackageSingleLessonExtTableName).
		Where("lesson_id = ? AND send_msg_train_summary_to_user = ?", lessonID, false).
		Updates(map[string]interface{}{
			"send_msg_train_summary_to_user":    true,
			"send_msg_train_summary_to_user_ts": nowTs,
			"updated_ts":                        nowTs,
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
