package dao

import "github.com/xionghengheng/ff_plib/db/model"

// CoursePackageSingleLessonExtInterface 单节课附属扩展表 DAO 接口。
type CoursePackageSingleLessonExtInterface interface {
	GetLessonExtByLessonID(lessonID string) (*model.CoursePackageSingleLessonExtModel, error)
	// 原子抢占“向学员推送训练总结通知”资格：仅首次返回 true，后续重复调用返回 false，确保每节课只发一次。
	TryMarkTrainSummaryNotifiedToUser(uid int64, packageID, lessonID string, nowTs int64) (bool, error)
}

type CoursePackageSingleLessonExtInterfaceImp struct{}

var ImpCoursePackageSingleLessonExt CoursePackageSingleLessonExtInterface = &CoursePackageSingleLessonExtInterfaceImp{}
