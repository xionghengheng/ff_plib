package dao

import (
	"errors"
	"fmt"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/xionghengheng/ff_plib/db"
	"github.com/xionghengheng/ff_plib/db/model"
)

const (
	user_tableName      = "user_info"
	batchQueryChunkSize = 500
)

func (imp *UserInterfaceImp) UpsertUser(user *model.UserInfoModel) error {
	cli := db.Get()
	return cli.Table(user_tableName).Save(user).Error
}

func (imp *UserInterfaceImp) UpdateUserPhone(uid int64, phone string) error {
	cli := db.Get()
	return cli.Table(user_tableName).Model(&model.UserInfoModel{}).Where("user_id = ?", uid).Update("phone_number", phone).Error
}

func (imp *UserInterfaceImp) UpdateUserInfo(uid int64, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(user_tableName).Model(&model.UserInfoModel{}).Where("user_id = ?", uid).Updates(mapUpdates).Error
}

func (imp *UserInterfaceImp) GetUser(uid int64) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)
	cli := db.Get()
	err = cli.Table(user_tableName).Where("user_id = ?", uid).First(user).Error
	return user, err
}

func (imp *UserInterfaceImp) GetUserListByUids(uids []int64) ([]model.UserInfoModel, error) {
	if len(uids) == 0 {
		return []model.UserInfoModel{}, nil
	}
	seen := make(map[int64]struct{}, len(uids))
	uniqueUids := make([]int64, 0, len(uids))
	for _, uid := range uids {
		if uid <= 0 {
			continue
		}
		if _, ok := seen[uid]; ok {
			continue
		}
		seen[uid] = struct{}{}
		uniqueUids = append(uniqueUids, uid)
	}
	if len(uniqueUids) == 0 {
		return []model.UserInfoModel{}, nil
	}

	cli := db.Get()
	result := make([]model.UserInfoModel, 0, len(uniqueUids))
	for start := 0; start < len(uniqueUids); start += batchQueryChunkSize {
		end := start + batchQueryChunkSize
		if end > len(uniqueUids) {
			end = len(uniqueUids)
		}
		var batch []model.UserInfoModel
		if err := cli.Table(user_tableName).Where("user_id IN (?)", uniqueUids[start:end]).Find(&batch).Error; err != nil {
			return nil, err
		}
		result = append(result, batch...)
	}
	return result, nil
}

func (imp *UserInterfaceImp) GetUserByOpenId(openid string) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)

	cli := db.Get()
	err = cli.Table(user_tableName).Where("wechat_id = ?", openid).First(user).Error

	return user, err
}

func (imp *UserInterfaceImp) GetUserByPhone(phone string) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)
	cli := db.Get()
	err = cli.Table(user_tableName).Where("phone_number = ?", phone).First(user).Error
	return user, err
}

// GetUserByNick 根据昵称获取用户信息
func (imp *UserInterfaceImp) GetUserByNick(nick string) (*model.UserInfoModel, error) {
	var user = new(model.UserInfoModel)
	err := db.Get().Table(user_tableName).Where("nick = ?", nick).First(user).Error
	return user, err
}

func (imp *UserInterfaceImp) GetUserByTraceId(traceid string) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)
	cli := db.Get()
	err = cli.Table(user_tableName).Where("head_pic_safe_trace_id = ?", traceid).First(user).Error
	return user, err
}

func (imp *UserInterfaceImp) RemoveUser(openid string) error {
	return db.Get().Table(user_tableName).Where("wechat_id = ?", openid).Delete(&model.UserInfoModel{}).Error
}

func (imp *UserInterfaceImp) GetAllUser() ([]model.UserInfoModel, error) {
	var err error
	var allUser []model.UserInfoModel
	cli := db.Get()
	err = cli.Table(user_tableName).Find(&allUser).Error
	return allUser, err
}

func (imp *UserInterfaceImp) GetUserByCoachId(coachId int) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)
	cli := db.Get()
	err = cli.Table(user_tableName).Where("coach_id = ?", coachId).First(user).Error
	return user, err
}

func (imp *UserInterfaceImp) GetUserListByBindPassCardGymId(bindPassCardGymId int) (*model.UserInfoModel, error) {
	var err error
	var user = new(model.UserInfoModel)
	cli := db.Get()
	err = cli.Table(user_tableName).Where("bind_pass_card_gym_id = ?", bindPassCardGymId).First(user).Error
	return user, err
}

const sms_tableName = "verification_codes"

func (imp *SmsInterfaceImp) AddCode(code *model.SmsVerificationCodeModel) error {
	cli := db.Get()
	return cli.Table(sms_tableName).Save(code).Error
}

func (imp *SmsInterfaceImp) UpdateCodeUserStatus(uniqid string) error {
	cli := db.Get()
	return cli.Table(sms_tableName).Model(&model.SmsVerificationCodeModel{}).Where("unid = ?", uniqid).Update("used", 1).Error
}

func (imp *SmsInterfaceImp) GetCode(uniqid string) (*model.SmsVerificationCodeModel, error) {
	var err error
	var code = new(model.SmsVerificationCodeModel)

	cli := db.Get()
	err = cli.Table(sms_tableName).Where("unid = ? AND used = ?", uniqid, 0).Order("createts DESC").First(code).Error

	return code, err
}

const gym_tableName = "gym_info"

func (imp *GymInterfaceImp) GetGymList() ([]model.GymInfoModel, error) {
	var err error
	var vecGyms []model.GymInfoModel

	cli := db.Get()
	err = cli.Table(gym_tableName).Find(&vecGyms).Order("gym_id ASC").Error
	return vecGyms, err
}

func (imp *GymInterfaceImp) GetGymInfoByGymId(gymId int) (model.GymInfoModel, error) {
	var err error
	var stGym model.GymInfoModel

	cli := db.Get()
	err = cli.Table(gym_tableName).Where("gym_id = ?", gymId).Find(&stGym).Error
	return stGym, err
}

// CreateGym 添加门店
func (imp *GymInterfaceImp) CreateGym(gym *model.GymInfoModel) error {
	cli := db.Get()
	return cli.Table(gym_tableName).Create(gym).Error
}

// UpdateGymInfo 更新场馆信息
func (imp *GymInterfaceImp) UpdateGymInfo(gymId int, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(gym_tableName).Model(&model.GymInfoModel{}).Where("gym_id = ?", gymId).Updates(mapUpdates).Error
}

const course_tableName = "courses"

func (imp *CourseInterfaceImp) GetCourseList() ([]model.CourseModel, error) {
	var err error
	var vecCourseModel []model.CourseModel

	cli := db.Get()
	err = cli.Table(course_tableName).Find(&vecCourseModel).Order("course_id ASC").Error
	return vecCourseModel, err
}

func (imp *CourseInterfaceImp) GetCourseById(id int) (*model.CourseModel, error) {
	var err error
	var couse = new(model.CourseModel)

	cli := db.Get()
	err = cli.Table(course_tableName).Where("course_id = ?", id).First(couse).Error

	return couse, err
}

const task_tableName = "task_info"

func (imp *TaskInterfaceImp) GetTaskList(lastTaskId int, limit int) ([]model.TaskModel, error) {
	var vecTaskModel []model.TaskModel

	cli := db.Get()
	tx := cli.Table(task_tableName)
	if lastTaskId > 0 {
		tx = tx.Where("task_id < ?", lastTaskId)
	}
	err := tx.Order("task_id DESC").Limit(limit).Find(&vecTaskModel).Error
	return vecTaskModel, err
}

func (imp *TaskInterfaceImp) GetOnlineTaskList(lastTaskId int, limit int) ([]model.TaskModel, error) {
	var vecTaskModel []model.TaskModel

	cli := db.Get()
	tx := cli.Table(task_tableName).Where("task_status = ?", model.Enum_Task_Status_Online)
	if lastTaskId > 0 {
		var lastTask model.TaskModel
		err := cli.Table(task_tableName).Select("task_id, display_order").Where("task_id = ?", lastTaskId).First(&lastTask).Error
		if err != nil {
			return vecTaskModel, err
		}
		tx = tx.Where("(display_order > ? OR (display_order = ? AND task_id < ?))", lastTask.DisplayOrder, lastTask.DisplayOrder, lastTaskId)
	}
	err := tx.Order("display_order ASC, task_id DESC").Limit(limit).Find(&vecTaskModel).Error
	return vecTaskModel, err
}

func (imp *TaskInterfaceImp) GetTaskById(taskId int) (*model.TaskModel, error) {
	var err error
	var task = new(model.TaskModel)

	cli := db.Get()
	err = cli.Table(task_tableName).Where("task_id = ?", taskId).First(task).Error
	return task, err
}

func (imp *TaskInterfaceImp) CreateTask(task *model.TaskModel) error {
	cli := db.Get()
	return cli.Table(task_tableName).Create(task).Error
}

func (imp *TaskInterfaceImp) UpdateTaskInfo(taskId int, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(task_tableName).Model(&model.TaskModel{}).Where("task_id = ?", taskId).Updates(mapUpdates).Error
}

const coach_task_record_tableName = "coach_task_record"

// AddCoachTaskRecord 新增教练任务完成记录
func (imp *CoachTaskRecordInterfaceImp) AddCoachTaskRecord(record *model.CoachTaskRecordModel) error {
	cli := db.Get()
	return cli.Table(coach_task_record_tableName).Create(record).Error
}

// GetCoachTaskRecord 根据教练id和任务id获取任务完成记录
func (imp *CoachTaskRecordInterfaceImp) GetCoachTaskRecord(coachId int, taskId int) (*model.CoachTaskRecordModel, error) {
	var err error
	var record = new(model.CoachTaskRecordModel)

	cli := db.Get()
	err = cli.Table(coach_task_record_tableName).Where("coach_id = ? AND task_id = ?", coachId, taskId).First(record).Error
	return record, err
}

// GetCoachTaskRecordListByCoachId 按教练id游标分页获取任务完成记录（按id降序，lastId<=0取第一页）
func (imp *CoachTaskRecordInterfaceImp) GetCoachTaskRecordListByCoachId(coachId int, lastId int64, limit int) ([]model.CoachTaskRecordModel, error) {
	var vec []model.CoachTaskRecordModel
	cli := db.Get()
	tx := cli.Table(coach_task_record_tableName).Where("coach_id = ?", coachId)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}

// GetAllCoachTaskRecordList 游标分页获取全量教练任务完成记录（按id降序，lastId<=0取第一页）
func (imp *CoachTaskRecordInterfaceImp) GetAllCoachTaskRecordList(lastId int64, limit int) ([]model.CoachTaskRecordModel, error) {
	var vec []model.CoachTaskRecordModel
	cli := db.Get()
	tx := cli.Table(coach_task_record_tableName)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}

// UpdateCoachTaskRecord 更新教练任务完成记录
func (imp *CoachTaskRecordInterfaceImp) UpdateCoachTaskRecord(coachId int, taskId int, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(coach_task_record_tableName).Model(&model.CoachTaskRecordModel{}).Where("coach_id = ? AND task_id = ?", coachId, taskId).Updates(mapUpdates).Error
}

const coach_tableName = "coaches"

func (imp *CoachInterfaceImp) GetCoachListByGymId(gymId int) ([]model.CoachModel, error) {
	//var err error
	//var vecCoachModel []model.CoachModel

	//cli := db.Get()
	//err = cli.Table(coach_tableName).Where("gym_id = ?", gymId).Order("priority DESC").Find(&vecCoachModel).Error
	//return vecCoachModel, err
	var vecCoachModel []model.CoachModel
	cli := db.Get()
	return vecCoachModel, cli.Raw("SELECT * FROM coaches WHERE gym_id = ? ORDER BY priority DESC", gymId).Scan(&vecCoachModel).Error
}

func (imp *CoachInterfaceImp) GetCoachById(id int) (*model.CoachModel, error) {
	var err error
	var coach = new(model.CoachModel)
	cli := db.Get()
	err = cli.Table(coach_tableName).Where("coach_id = ?", id).First(coach).Error
	return coach, err
}

func (imp *CoachInterfaceImp) GetCoachAll() ([]model.CoachModel, error) {
	var err error
	var vecCoachModel []model.CoachModel
	cli := db.Get()
	err = cli.Table(coach_tableName).Find(&vecCoachModel).Limit(100).Error
	return vecCoachModel, err
}

func (imp *CoachInterfaceImp) CreateCoach(coach *model.CoachModel) error {
	cli := db.Get()
	return cli.Table(coach_tableName).Create(coach).Error
}

func (imp *CoachInterfaceImp) SetCoachCloneLessonUnAvaliableSwitch(coach_id int, value int) error {
	cli := db.Get()
	mapUpdates := map[string]interface{}{}
	mapUpdates["clone_lesson_unava_switch"] = value
	return cli.Table(coach_tableName).Model(&model.CoachModel{}).Where("coach_id = ?", coach_id).Updates(mapUpdates).Error
}

func (imp *CoachInterfaceImp) UpdateCoachInfo(coach_id int, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(coach_tableName).Model(&model.CoachModel{}).Where("coach_id = ?", coach_id).Updates(mapUpdates).Error
}

const course_package_tableName = "course_packages"

func (imp *CoursePackageInterfaceImp) GetCoursePackageById(packageId string) (*model.CoursePackageModel, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("package_id = ?", packageId).First(coursePackage).Error
	return coursePackage, err
}

func (imp *CoursePackageInterfaceImp) GetCoursePackageListByIds(packageIds []string) ([]model.CoursePackageModel, error) {
	if len(packageIds) == 0 {
		return []model.CoursePackageModel{}, nil
	}
	seen := make(map[string]struct{}, len(packageIds))
	uniqueIDs := make([]string, 0, len(packageIds))
	for _, id := range packageIds {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}
	if len(uniqueIDs) == 0 {
		return []model.CoursePackageModel{}, nil
	}

	cli := db.Get()
	result := make([]model.CoursePackageModel, 0, len(uniqueIDs))
	for start := 0; start < len(uniqueIDs); start += batchQueryChunkSize {
		end := start + batchQueryChunkSize
		if end > len(uniqueIDs) {
			end = len(uniqueIDs)
		}
		var batch []model.CoursePackageModel
		if err := cli.Table(course_package_tableName).Where("package_id IN (?)", uniqueIDs[start:end]).Find(&batch).Error; err != nil {
			return nil, err
		}
		result = append(result, batch...)
	}
	return result, nil
}

func (imp *CoursePackageInterfaceImp) GetPayCoursePackageList(uid int64) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ? AND package_type = ?", uid, model.Enum_PackageType_PaidPackage).Order("ts DESC").Find(&vecCoursePackageModel).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetTrailCoursePackage(uid int64) (*model.CoursePackageModel, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ? AND package_type = ?", uid, model.Enum_PackageType_TrialFree).First(coursePackage).Error
	return coursePackage, err
}

func (imp *CoursePackageInterfaceImp) GetAllCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("coach_id = ?", coachId).Order("ts DESC").Find(&vecCoursePackageModel).Limit(limit).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetPayCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("coach_id = ? AND package_type = ?", coachId, model.Enum_PackageType_PaidPackage).Order("ts DESC").Find(&vecCoursePackageModel).Limit(limit).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetTrailCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("coach_id = ? AND package_type = ?", coachId, model.Enum_PackageType_TrialFree).Order("ts DESC").Find(&vecCoursePackageModel).Limit(limit).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetListByCoachIdAndLastFinishLessonTs(coachId int, limit int) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Select("package_id, uid, last_lesson_ts").Where("coach_id = ?", coachId).Order("last_lesson_ts ASC").Find(&vecCoursePackageModel).Limit(limit).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetPayCoursePackageListByCoachIdAndUid(coachId int, uid int64) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("coach_id = ? AND uid = ? AND package_type = ?", coachId, uid, model.Enum_PackageType_PaidPackage).Order("ts DESC").Find(&vecCoursePackageModel).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetAllPackageListByCoachIdAndUid(coachId int, uid int64) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("coach_id = ? AND uid = ?", coachId, uid).Order("ts DESC").Find(&vecCoursePackageModel).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetCoursePackageListByUid(uid int64) ([]model.CoursePackageModel, error) {
	var err error
	var vecCoursePackageModel []model.CoursePackageModel

	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ?", uid).Order("ts DESC").Find(&vecCoursePackageModel).Error
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) AddCoursePackage2Uid(stCoursePackageModel *model.CoursePackageModel) error {
	cli := db.Get()
	return cli.Table(course_package_tableName).Save(stCoursePackageModel).Error
}

func (imp *CoursePackageInterfaceImp) FindSamePackage(uid int64, gymId int, coachId int, courseId int) (*model.CoursePackageModel, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ? AND gym_id = ? AND coach_id = ? AND course_id = ?",
		uid, gymId, coachId, courseId).First(coursePackage).Error
	return coursePackage, err
}

func (imp *CoursePackageInterfaceImp) FindSamePackageNew(uid int64, coachId int, courseId int) (*model.CoursePackageModel, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ? AND coach_id = ? AND course_id = ?", uid, coachId, courseId).First(coursePackage).Error
	return coursePackage, err
}

func (imp *CoursePackageInterfaceImp) FindSamePackageNewRule(uid int64, coachId int) (*model.CoursePackageModel, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Table(course_package_tableName).Where("uid = ? AND coach_id = ?", uid, coachId).First(coursePackage).Error
	return coursePackage, err
}

func (imp *CoursePackageInterfaceImp) AddLessonAndSubCourseCnt(packageId string, uniId string, stCoursePackageSingleLessonModel *model.CoursePackageSingleLessonModel) error {
	cli := db.Get()
	err := cli.Transaction(func(tx *gorm.DB) error {

		err := cli.Table(course_package_single_lesson_tableName).Save(stCoursePackageSingleLessonModel).Error
		if err != nil {
			fmt.Printf("Save lesson err, err:%+v packageId:%s stCoursePackageSingleLessonModel:%+v\n", err, packageId, stCoursePackageSingleLessonModel)
			tx.Rollback()
			return err
		}

		var coursePackage = new(model.CoursePackageModel)
		err = cli.Table(course_package_tableName).Where("package_id = ?", packageId).First(coursePackage).Error
		if err != nil {
			fmt.Printf("get coursePackage err, err:%+v packageId:%s\n", err, packageId)
			tx.Rollback()
			return err
		}

		var vecUniidList []string
		if len(coursePackage.UniidList) > 0 {
			vecUniidList = strings.Split(coursePackage.UniidList, ",")
			for _, v := range vecUniidList {
				if v == uniId {
					fmt.Printf("dup uniid coursePackage return, packageId:%s uniId:%s\n", packageId, uniId)
					return nil
				}
			}
		}

		newSlice := append([]string{uniId}, vecUniidList...)
		if len(newSlice) > 30 {
			newSlice = newSlice[0:30]
		}
		newUniidList := ""
		for _, v := range newSlice {
			newUniidList += ("," + v)
		}
		newUniidList = strings.TrimLeft(newUniidList, ",")
		newUniidList = strings.TrimRight(newUniidList, ",")
		mapUpdates := map[string]interface{}{}
		mapUpdates["remain_cnt"] = gorm.Expr("remain_cnt - ?", 1)
		mapUpdates["uniid_list"] = newUniidList
		err = cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("package_id = ?", packageId).Updates(mapUpdates).Error
		if err != nil {
			fmt.Printf("update remain_cnt err, err:%+v packageId:%s mapUpdates:%+v\n", err, packageId, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err
}

func (imp *CoursePackageInterfaceImp) SubCourseCnt(packageId string, uniId string) error {
	cli := db.Get()
	err := cli.Transaction(func(tx *gorm.DB) error {

		var coursePackage = new(model.CoursePackageModel)
		err := cli.Table(course_package_tableName).Where("package_id = ?", packageId).First(coursePackage).Error
		if err != nil {
			fmt.Printf("get coursePackage err, err:%+v packageId:%s\n", err, packageId)
			tx.Rollback()
			return err
		}

		var vecUniidList []string
		if len(coursePackage.UniidList) > 0 {
			vecUniidList = strings.Split(coursePackage.UniidList, ",")
			for _, v := range vecUniidList {
				if v == uniId {
					fmt.Printf("dup uniid coursePackage return, packageId:%s uniId:%s\n", packageId, uniId)
					return nil
				}
			}
		}

		newSlice := append([]string{uniId}, vecUniidList...)
		if len(newSlice) > 30 {
			newSlice = newSlice[0:30]
		}
		newUniidList := ""
		for _, v := range newSlice {
			newUniidList += ("," + v)
		}
		newUniidList = strings.TrimLeft(newUniidList, ",")
		newUniidList = strings.TrimRight(newUniidList, ",")
		mapUpdates := map[string]interface{}{}
		mapUpdates["remain_cnt"] = gorm.Expr("remain_cnt - ?", 1)
		mapUpdates["uniid_list"] = newUniidList
		err = cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("package_id = ?", packageId).Updates(mapUpdates).Error
		if err != nil {
			fmt.Printf("update remain_cnt err, err:%+v packageId:%s mapUpdates:%+v\n", err, packageId, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err
}

func (imp *CoursePackageInterfaceImp) AddCourseCnt(packageId string, cnt int) error {
	cli := db.Get()

	err := cli.Transaction(func(tx *gorm.DB) error {
		err := cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("package_id = ?", packageId).UpdateColumn("remain_cnt", gorm.Expr("remain_cnt + ?", cnt)).Error
		if err != nil {
			fmt.Printf("update remain_cnt err, packageId:%s cnt:%d\n", packageId, cnt)
			tx.Rollback()
			return err
		}

		err = cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("package_id = ?", packageId).UpdateColumn("total_cnt", gorm.Expr("total_cnt + ?", cnt)).Error
		if err != nil {
			fmt.Printf("update total_cnt err, packageId:%s cnt:%d\n", packageId, cnt)
			tx.Rollback()
			return err
		}
		return nil
	})
	return err
}

func (imp *CoursePackageInterfaceImp) AddRemainCourseCnt(packageId string, cnt int) error {
	cli := db.Get()
	return cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("package_id = ?", packageId).UpdateColumn("remain_cnt", gorm.Expr("remain_cnt + ?", cnt)).Error
}

func (imp *CoursePackageInterfaceImp) UpdateCoursePackage(uid int64, packageId string, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(course_package_tableName).Model(&model.CoursePackageModel{}).Where("uid = ? AND package_id = ?",
		uid, packageId).Updates(mapUpdates).Error
}

func (imp *CoursePackageInterfaceImp) GetAllCoursePackageList(ts int64) ([]model.CoursePackageModel, error) {
	cli := db.Get()
	var vecCoursePackageModel []model.CoursePackageModel
	var err error
	if ts != 0 {
		err = cli.Raw("SELECT * FROM course_packages WHERE ts < ? ORDER BY ts DESC Limit 500", ts).Scan(&vecCoursePackageModel).Error
	} else {
		err = cli.Raw("SELECT * FROM course_packages ORDER BY ts DESC Limit 500").Scan(&vecCoursePackageModel).Error
	}
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetAllTrailCoursePackageList(ts int64) ([]model.CoursePackageModel, error) {
	cli := db.Get()
	var vecCoursePackageModel []model.CoursePackageModel
	var err error
	if ts != 0 {
		err = cli.Raw("SELECT * FROM course_packages WHERE package_type = 1 AND ts < ? ORDER BY ts DESC Limit 500", ts).Scan(&vecCoursePackageModel).Error
	} else {
		err = cli.Raw("SELECT * FROM course_packages WHERE package_type = 1 ORDER BY ts DESC Limit 500").Scan(&vecCoursePackageModel).Error
	}
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) GetAllPaidCoursePackageList(ts int64) ([]model.CoursePackageModel, error) {
	cli := db.Get()
	var vecCoursePackageModel []model.CoursePackageModel
	var err error
	if ts != 0 {
		err = cli.Raw("SELECT * FROM course_packages WHERE package_type = 2 AND ts < ? ORDER BY ts DESC Limit 500", ts).Scan(&vecCoursePackageModel).Error
	} else {
		err = cli.Raw("SELECT * FROM course_packages WHERE package_type = 2 ORDER BY ts DESC Limit 500").Scan(&vecCoursePackageModel).Error
	}
	return vecCoursePackageModel, err
}

func (imp *CoursePackageInterfaceImp) JudgeUserHadBuyPaidPackage(uid int64) (bool, error) {
	var err error
	var coursePackage = new(model.CoursePackageModel)
	cli := db.Get()
	err = cli.Raw("SELECT package_id FROM course_packages WHERE uid = ? AND package_type = 2 Limit 1", uid).Scan(coursePackage).Error
	//err = cli.Table(course_package_tableName).Where("uid = ? AND package_type = ? Limit 1", uid, model.Enum_PackageType_PaidPackage).First(coursePackage).Error
	if err != nil {
		return false, err
	}
	if len(coursePackage.PackageID) > 0 {
		return true, nil
	} else {
		return false, nil
	}
}

const course_package_single_lesson_tableName = "course_package_single_lessons"

const coursePackageSingleLessonColumnsWithoutQrCodePic = "lesson_id, package_id, create_ts, schedule_beg_ts, schedule_end_ts, status, lesson_name, duration, uid, coach_id, gym_id, course_id, appointment_id, appointment_id2, cancel_by_coach, cancel_by_coach_del_card, write_off_missed_return_cnt, send_msg_go_lesson, train_content, scheduled_by_coach, is_confirm, send_msg_write_comment, send_msg_train_summary, is_gift_lesson, write_off_ts, cancel_ts, is_re_write_off, is_re_cancel_off, mark_missed_tag_ts, manual_op_reason, remark, train_summary_remark, overall, professional, environment, service, continue_attend_lesson, comment_content, anonymous_comment, comment_ts"

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListByPackageId(uid int64, packageId string) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("uid = ? AND package_id = ?", uid, packageId).Order("schedule_beg_ts DESC, create_ts DESC").Find(&vecCoursePackageSingleLessonModel).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListByCreateTsDesc(uid int64, packageId string) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("uid = ? AND package_id = ?", uid, packageId).Order("create_ts DESC").Find(&vecCoursePackageSingleLessonModel).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonByAppointmentId(uid int64, appointmentID int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var lessons []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Select("lesson_id, package_id, appointment_id, appointment_id2, scheduled_by_coach, status, create_ts, is_confirm").
		Where("uid = ? AND appointment_id = ?", uid, appointmentID).Find(&lessons).Error
	return lessons, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) AddSingleLesson2Package(stCoursePackageSingleLessonModel *model.CoursePackageSingleLessonModel) error {
	cli := db.Get()
	return cli.Table(course_package_single_lesson_tableName).Save(stCoursePackageSingleLessonModel).Error
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonById(uid int64, lessonId string) (*model.CoursePackageSingleLessonModel, error) {
	var err error
	var lesson = new(model.CoursePackageSingleLessonModel)
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("uid = ? AND lesson_id = ?", uid, lessonId).First(lesson).Error
	return lesson, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) UpdateSingleLesson(uid int64, lessonId string, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(course_package_single_lesson_tableName).Model(&model.CoursePackageSingleLessonModel{}).
		Where("uid = ? AND lesson_id = ?", uid, lessonId).Updates(mapUpdates).Error
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListNotFinish(nowTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()

	//如果当前时间已经超过了课程终止时间，还没有核销，那么则认为用户旷课，或者是教练忘记核销了
	err = cli.Table(course_package_single_lesson_tableName).Where("status = ? AND schedule_end_ts < ? ", model.En_LessonStatus_Scheduled, nowTs).Find(&vecCoursePackageSingleLessonModel).Limit(limit).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListFinishNotSendMsgWriteComment(nowTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("status = ? AND schedule_end_ts < ?  AND send_msg_write_comment = false", model.En_LessonStatusCompleted, nowTs).Find(&vecCoursePackageSingleLessonModel).Limit(limit).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetCompletedSingleLessonListNotSendTrainSummary(writeOffMinTs, writeOffMaxTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	if limit <= 0 {
		limit = 500
	}
	var records []model.CoursePackageSingleLessonModel
	err := db.Get().Table(course_package_single_lesson_tableName).
		Select(coursePackageSingleLessonColumnsWithoutQrCodePic).
		Where("status = ? AND send_msg_train_summary = false AND write_off_ts >= ? AND write_off_ts <= ?",
			model.En_LessonStatusCompleted, writeOffMinTs, writeOffMaxTs).
		Order("write_off_ts ASC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetTodaySingleLessonListNotSendMsgGoLesson(ts int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()

	// schedule_beg_ts 过滤出距离开课前2小时的课程
	// schedule_beg_ts <= 当天凌晨24点，过滤出今天的课程
	err = cli.Table(course_package_single_lesson_tableName).Where("status = ? AND send_msg_go_lesson = false AND schedule_beg_ts <= ?",
		model.En_LessonStatus_Scheduled, ts).Find(&vecCoursePackageSingleLessonModel).Limit(limit).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListMissed(limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("status = ? AND write_off_missed_return_cnt = false", model.En_LessonStatusMissed).
		Find(&vecCoursePackageSingleLessonModel).Limit(limit).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetCompletedSingleLessonListByCoachId(coachId int, uBegTs int64) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	err = cli.Table(course_package_single_lesson_tableName).Where("coach_id = ? AND schedule_beg_ts > ? AND status = ?",
		coachId, uBegTs, model.En_LessonStatusCompleted).Find(&vecCoursePackageSingleLessonModel).Error
	return vecCoursePackageSingleLessonModel, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) CountMissedSingleLessonsByCoachID(coachID int, beginTs, endTs int64) (uint32, error) {
	var count uint32
	err := db.Get().Table(course_package_single_lesson_tableName).
		Where("coach_id = ? AND schedule_beg_ts >= ? AND schedule_beg_ts < ? AND status = ?",
			coachID, beginTs, endTs, model.En_LessonStatusMissed).
		Count(&count).Error
	return count, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetAllSingleLessonList(createTs int64) ([]model.CoursePackageSingleLessonModel, error) {
	cli := db.Get()
	var vecRes []model.CoursePackageSingleLessonModel
	var err error
	if createTs != 0 {
		err = cli.Raw("SELECT * FROM course_package_single_lessons WHERE create_ts < ? ORDER BY create_ts DESC Limit 500", createTs).Scan(&vecRes).Error
	} else {
		err = cli.Raw("SELECT * FROM course_package_single_lessons ORDER BY create_ts DESC Limit 500").Scan(&vecRes).Error
	}
	return vecRes, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetAllSingleLessonListWithoutQrCodePic(createTs int64) ([]model.CoursePackageSingleLessonModel, error) {
	query := db.Get().Table(course_package_single_lesson_tableName).Select(coursePackageSingleLessonColumnsWithoutQrCodePic)
	if createTs != 0 {
		query = query.Where("create_ts < ?", createTs)
	}

	var vecRes []model.CoursePackageSingleLessonModel
	err := query.Order("create_ts DESC").Limit(5000).Find(&vecRes).Error
	return vecRes, err
}

// 按核销时间范围查询已完成次课，按核销时间、次课 ID 倒序分页，不查询二维码图片。
func (imp *CoursePackageSingleLessonInterfaceImp) GetCompletedListByWriteOffTsWithoutQr(begin, end, lastWriteOffTs int64, lastLessonID string) ([]model.CoursePackageSingleLessonModel, error) {
	query := "SELECT " + coursePackageSingleLessonColumnsWithoutQrCodePic +
		" FROM course_package_single_lessons WHERE status = ? AND write_off_ts >= ? AND write_off_ts < ?"
	args := []interface{}{model.En_LessonStatusCompleted, begin, end}
	if lastLessonID != "" {
		query += " AND (write_off_ts < ? OR (write_off_ts = ? AND lesson_id < ?))"
		args = append(args, lastWriteOffTs, lastWriteOffTs, lastLessonID)
	}
	query += " ORDER BY write_off_ts DESC, lesson_id DESC LIMIT 500"

	var records []model.CoursePackageSingleLessonModel
	err := db.Get().Raw(query, args...).Scan(&records).Error
	return records, err
}

func (imp *CoursePackageSingleLessonInterfaceImp) GetAllMissedSingleLessonList(createTs int64) ([]model.CoursePackageSingleLessonModel, error) {
	cli := db.Get()
	var vecRes []model.CoursePackageSingleLessonModel
	var err error
	if createTs != 0 {
		err = cli.Raw("SELECT * FROM course_package_single_lessons WHERE status = ? AND create_ts < ? ORDER BY create_ts DESC Limit 500", model.En_LessonStatusMissed, createTs).Scan(&vecRes).Error
	} else {
		err = cli.Raw("SELECT * FROM course_package_single_lessons WHERE status = ? ORDER BY create_ts DESC Limit 500", model.En_LessonStatusMissed).Scan(&vecRes).Error
	}
	return vecRes, err
}

// GetSingleLessonListByCoachd 基于教练id分页获取单次课列表，按时间范围获取
// status>0时按状态过滤，status<=0则获取全部状态
// 游标翻页：首页传lastScheduleBegTs=0，后续传上一页最后一条的schedule_beg_ts
func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListByCoachd(coachId int, monthBegTs int64, monthEndTs int64, status int, lastScheduleBegTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	tx := cli.Table(course_package_single_lesson_tableName).
		Where("coach_id = ? AND schedule_beg_ts >= ? AND schedule_beg_ts < ?", coachId, monthBegTs, monthEndTs)
	if status > 0 {
		tx = tx.Where("status = ?", status)
	}
	if lastScheduleBegTs > 0 {
		tx = tx.Where("schedule_beg_ts < ?", lastScheduleBegTs)
	}
	err = tx.Order("schedule_beg_ts DESC, create_ts DESC").Limit(limit).Find(&vecCoursePackageSingleLessonModel).Error
	return vecCoursePackageSingleLessonModel, err
}

// GetSingleLessonListByGymId 基于门店id分页获取单次课列表，按月（schedule_beg_ts落在[monthBegTs, monthEndTs)区间内）获取
// status>0时按状态过滤，status<=0则获取全部状态
// 游标翻页：首页传lastScheduleBegTs=0，后续传上一页最后一条的schedule_beg_ts
func (imp *CoursePackageSingleLessonInterfaceImp) GetSingleLessonListByGymId(gymId int, monthBegTs int64, monthEndTs int64, status int, lastScheduleBegTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error) {
	var err error
	var vecCoursePackageSingleLessonModel []model.CoursePackageSingleLessonModel
	cli := db.Get()
	tx := cli.Table(course_package_single_lesson_tableName).
		Where("gym_id = ? AND schedule_beg_ts >= ? AND schedule_beg_ts < ?", gymId, monthBegTs, monthEndTs)
	if status > 0 {
		tx = tx.Where("status = ?", status)
	}
	if lastScheduleBegTs > 0 {
		tx = tx.Where("schedule_beg_ts < ?", lastScheduleBegTs)
	}
	err = tx.Order("schedule_beg_ts DESC, create_ts DESC").Limit(limit).Find(&vecCoursePackageSingleLessonModel).Error
	return vecCoursePackageSingleLessonModel, err
}

const payment_order_tableName = "payment_orders"

func (imp *PaymentOrderInterfaceImp) UpdateOrderSucc(orderId string, uid int64, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(payment_order_tableName).Model(&model.PaymentOrderModel{}).Where("order_id = ? AND payer_uid = ?",
		orderId, uid).Updates(mapUpdates).Error
}

func (imp *PaymentOrderInterfaceImp) GetOrderById(orderId string, uid int64) (*model.PaymentOrderModel, error) {
	var err error
	var code = new(model.PaymentOrderModel)
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("order_id = ? AND payer_uid = ?", orderId, uid).First(code).Error
	return code, err
}

func (imp *PaymentOrderInterfaceImp) GetOrder(orderId string) (*model.PaymentOrderModel, error) {
	var err error
	var order = new(model.PaymentOrderModel)
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("order_id = ?", orderId).First(order).Error
	return order, err
}

func (imp *PaymentOrderInterfaceImp) AddOrder(stPaymentOrderModel model.PaymentOrderModel) error {
	cli := db.Get()
	return cli.Table(payment_order_tableName).Save(stPaymentOrderModel).Error
}

func (imp *PaymentOrderInterfaceImp) GetOrderList(uid int64) ([]model.PaymentOrderModel, error) {
	var err error
	var vecPaymentOrderModel []model.PaymentOrderModel
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("payer_uid = ?", uid).Order("order_time DESC").Find(&vecPaymentOrderModel).Error
	return vecPaymentOrderModel, err
}

func (imp *PaymentOrderInterfaceImp) GetOrderListByCoachId(coachId int, begTs int64) ([]model.PaymentOrderModel, error) {
	var err error
	var vecPaymentOrderModel []model.PaymentOrderModel
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("coach_id = ? AND payment_time > ?", coachId, begTs).Find(&vecPaymentOrderModel).Error
	return vecPaymentOrderModel, err
}

func (imp *PaymentOrderInterfaceImp) GetRefundOrderByPackageId(uid int64, packageId string) (*model.PaymentOrderModel, error) {
	var err error
	var order = new(model.PaymentOrderModel)
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("payer_uid = ? AND package_id = ? AND order_status = ?",
		uid, packageId, model.Enum_Pay_Status_Refunded).First(order).Error
	return order, err
}

func (imp *PaymentOrderInterfaceImp) GetOrderByPackageId(uid int64, packageId string) ([]model.PaymentOrderModel, error) {
	var err error
	var vecPaymentOrderModel []model.PaymentOrderModel
	cli := db.Get()
	err = cli.Table(payment_order_tableName).Where("payer_uid = ? AND package_id = ?", uid, packageId).Find(&vecPaymentOrderModel).Error
	return vecPaymentOrderModel, err
}

func (imp *PaymentOrderInterfaceImp) GetAllOrderList(ts int64) ([]model.PaymentOrderModel, error) {
	cli := db.Get()
	var vecPaymentOrderModel []model.PaymentOrderModel
	var err error
	if ts != 0 {
		err = cli.Raw("SELECT * FROM "+payment_order_tableName+" WHERE order_time < ? ORDER BY order_time DESC Limit 500", ts).Scan(&vecPaymentOrderModel).Error
	} else {
		err = cli.Raw("SELECT * FROM " + payment_order_tableName + " ORDER BY order_time DESC Limit 500").Scan(&vecPaymentOrderModel).Error
	}
	return vecPaymentOrderModel, err
}

const coach_appointments_tableName = "coach_appointments"

func (imp *AppointmentInterfaceImp) SetAppointmentSchedule(stCoachAppointmentModel model.CoachAppointmentModel) error {
	cli := db.Get()
	return cli.Table(coach_appointments_tableName).Save(stCoachAppointmentModel).Error
}

func (imp *AppointmentInterfaceImp) SetAppointmentScheduleWithNewAppointment(stCoachAppointmentModel model.CoachAppointmentModel) (model.CoachAppointmentModel, error) {
	cli := db.Get()
	var newAppointment model.CoachAppointmentModel
	// 使用Create代替Save，更符合创建语义
	result := cli.Table(coach_appointments_tableName).Create(&stCoachAppointmentModel)
	if result.Error != nil {
		return newAppointment, result.Error
	}

	// 查询刚插入的记录（确保返回最新数据）
	err := cli.Table(coach_appointments_tableName).
		Where("appointment_id = ?", stCoachAppointmentModel.AppointmentID).
		First(&newAppointment).
		Error

	return newAppointment, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleHasUidFromBegTs(gymId int, coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	//err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND gym_id = ? AND appointment_date >= ?", coachId, gymId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	err = cli.Raw("SELECT * FROM coach_appointments WHERE coach_id = ? AND gym_id = ? AND appointment_date >= ? AND (user_id > 0 OR status = 2) ORDER BY start_time ASC Limit 100",
		coachId, gymId, dayBegTs).Scan(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleHasUidFromBegTsNew(coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	//err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND gym_id = ? AND appointment_date >= ?", coachId, gymId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	err = cli.Raw("SELECT * FROM coach_appointments WHERE coach_id = ? AND appointment_date >= ? AND (user_id > 0 OR status = 2) ORDER BY start_time ASC Limit 100",
		coachId, dayBegTs).Scan(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleFromBegTs(gymId int, coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND gym_id = ? AND appointment_date >= ?", coachId, gymId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleFromBegTsNew(coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND appointment_date >= ?", coachId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleOneDay(gymId int, coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND gym_id = ? AND appointment_date = ?", coachId, gymId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentScheduleOneDayNew(coachId int, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND appointment_date = ?", coachId, dayBegTs).Order("start_time ASC").Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) DelAppointmentByCoach(appointmentID int, coachId int) error {
	var err error
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("appointment_id = ? AND coach_id = ?", appointmentID, coachId).Delete(model.CoachAppointmentModel{}).Error
	return err
}

func (imp *AppointmentInterfaceImp) DelAppointmentByTime(coachId int, begTs int64, endTs int64) error {
	var err error
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND start_time = ? AND end_time = ?", coachId, begTs, endTs).Delete(model.CoachAppointmentModel{}).Error
	return err
}

func (imp *AppointmentInterfaceImp) GetUserAppointmentRecordOneDay(uid int64, dayBegTs int64) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("user_id = ? AND appointment_date = ?", uid, dayBegTs).Order("start_time DESC").Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetUserAppointmentRecordFromBegTs(uid int64, dayBegTs int64, limit int) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Raw("SELECT * FROM coach_appointments WHERE user_id = ? AND appointment_date >= ? ORDER BY appointment_date DESC Limit ?",
		uid, dayBegTs, limit).Scan(&vecCoachAppointmentModel).Error
	//err = cli.Table(coach_appointments_tableName).Where("user_id = ? AND appointment_date >= ?", uid, dayBegTs).Order("appointment_date DESC").Limit(limit).Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetUserAppointmentRecord(uid int64, limit int) ([]model.CoachAppointmentModel, error) {
	var err error
	var vecCoachAppointmentModel []model.CoachAppointmentModel
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("user_id = ?", uid).Order("appointment_date DESC").Limit(limit).Find(&vecCoachAppointmentModel).Error
	return vecCoachAppointmentModel, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentById(appointmentID int) (*model.CoachAppointmentModel, error) {
	var err error
	var appointment = new(model.CoachAppointmentModel)
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("appointment_id = ?", appointmentID).First(appointment).Error
	return appointment, err
}

func (imp *AppointmentInterfaceImp) GetAppointmentByBegTsAndEndTs(gymId int, coachid int, begTs int64, endTs int64) (*model.CoachAppointmentModel, error) {
	var err error
	var appointment = new(model.CoachAppointmentModel)
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND gym_id = ? AND start_time = ? AND end_time = ?",
		coachid, gymId, begTs, endTs).First(appointment).Error
	return appointment, err
}
func (imp *AppointmentInterfaceImp) GetAppointmentByBegTsAndEndTsNew(coachid int, begTs int64, endTs int64) (*model.CoachAppointmentModel, error) {
	var err error
	var appointment = new(model.CoachAppointmentModel)
	cli := db.Get()
	err = cli.Table(coach_appointments_tableName).Where("coach_id = ? AND start_time = ? AND end_time = ?",
		coachid, begTs, endTs).First(appointment).Error
	return appointment, err
}

func (imp *AppointmentInterfaceImp) SetAppointmentBooked(uid int64, appointmentID int, courseId int) (error, model.CoachAppointmentModel) {
	var err error
	cli := db.Get().Table(coach_appointments_tableName)

	// 先获取再更新的原子操作
	var stCoachAppointmentModel model.CoachAppointmentModel
	err = cli.Transaction(func(tx *gorm.DB) error {
		// 获取用户记录
		if err := tx.First(&stCoachAppointmentModel, "appointment_id = ?", appointmentID).Error; err != nil {
			fmt.Printf("get err, uid:%d appointmentID:%d\n", uid, appointmentID)
			return err
		}

		if stCoachAppointmentModel.Status != model.Enum_Appointment_Status_Available {
			return errors.New("book status unavailable")
		}

		// 更新用户记录
		mapUpdates := map[string]interface{}{}
		mapUpdates["status"] = model.Enum_Appointment_Status_UnAvailable
		mapUpdates["user_id"] = uid
		mapUpdates["user_course_id"] = courseId
		mapUpdates["update_ts"] = time.Now().Unix()
		stCoachAppointmentModel.Status = model.Enum_Appointment_Status_UnAvailable
		stCoachAppointmentModel.UserID = uid
		stCoachAppointmentModel.UserCourseID = courseId
		stCoachAppointmentModel.UpdateTs = time.Now().Unix()

		// 更新用户数据，使用 Update 方法
		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id = ?", appointmentID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d appointmentID:%d mapUpdates:%+v\n", uid, appointmentID, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err, stCoachAppointmentModel
}

func (imp *AppointmentInterfaceImp) SetAppointmentBookedNew(uid int64, appointmentID int, courseId int, gymId int) (error, model.CoachAppointmentModel) {
	var err error
	cli := db.Get().Table(coach_appointments_tableName)

	// 先获取再更新的原子操作
	var stCoachAppointmentModel model.CoachAppointmentModel
	err = cli.Transaction(func(tx *gorm.DB) error {
		// 获取用户记录
		if err := tx.First(&stCoachAppointmentModel, "appointment_id = ?", appointmentID).Error; err != nil {
			fmt.Printf("get err, uid:%d appointmentID:%d\n", uid, appointmentID)
			return err
		}

		if stCoachAppointmentModel.Status != model.Enum_Appointment_Status_Available {
			return errors.New("book status unavailable")
		}

		// 更新用户记录
		mapUpdates := map[string]interface{}{}
		mapUpdates["status"] = model.Enum_Appointment_Status_UnAvailable
		mapUpdates["user_id"] = uid
		mapUpdates["user_course_id"] = courseId
		mapUpdates["gym_id"] = gymId
		mapUpdates["update_ts"] = time.Now().Unix()
		stCoachAppointmentModel.Status = model.Enum_Appointment_Status_UnAvailable
		stCoachAppointmentModel.UserID = uid
		stCoachAppointmentModel.UserCourseID = courseId
		stCoachAppointmentModel.UpdateTs = time.Now().Unix()
		stCoachAppointmentModel.GymId = gymId

		// 更新用户数据，使用 Update 方法
		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id = ?", appointmentID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d appointmentID:%d mapUpdates:%+v\n", uid, appointmentID, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err, stCoachAppointmentModel
}

// 半小时槽位方案下，原子地把 2 条相邻 30min Available slot 一起占住为 Booked。
// 流程：单事务 + SELECT ... FOR UPDATE 行锁，按 ID 升序加锁防死锁；
// 任一条非 Available 则整体回滚；都满足则一次 UPDATE WHERE IN 写入 2 条。
func (imp *AppointmentInterfaceImp) SetAppointmentBookedTwoNew(uid int64, firstAppointmentID int, secondAppointmentID int, courseId int, gymId int) (error, model.CoachAppointmentModel, model.CoachAppointmentModel) {
	var firstOut, secondOut model.CoachAppointmentModel
	if firstAppointmentID == secondAppointmentID || firstAppointmentID <= 0 || secondAppointmentID <= 0 {
		return errors.New("invalid appointment id pair"), firstOut, secondOut
	}

	// 按 ID 升序加锁防死锁；记录调用方语义上的 first / second 顺序，最终再还原回去
	lockLowID, lockHighID := firstAppointmentID, secondAppointmentID
	swapped := false
	if lockLowID > lockHighID {
		lockLowID, lockHighID = lockHighID, lockLowID
		swapped = true
	}

	cli := db.Get().Table(coach_appointments_tableName)
	var slotLow, slotHigh model.CoachAppointmentModel
	err := cli.Transaction(func(tx *gorm.DB) error {
		// SELECT FOR UPDATE 锁住 ID 较小的一条
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&slotLow, "appointment_id = ?", lockLowID).Error; err != nil {
			fmt.Printf("get low err, uid:%d lockLowID:%d err:%+v\n", uid, lockLowID, err)
			return err
		}
		// 锁住 ID 较大的一条
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&slotHigh, "appointment_id = ?", lockHighID).Error; err != nil {
			fmt.Printf("get high err, uid:%d lockHighID:%d err:%+v\n", uid, lockHighID, err)
			return err
		}

		if slotLow.Status != model.Enum_Appointment_Status_Available {
			return errors.New("book status unavailable")
		}
		if slotHigh.Status != model.Enum_Appointment_Status_Available {
			return errors.New("book status unavailable")
		}

		nowTs := time.Now().Unix()
		mapUpdates := map[string]interface{}{
			"status":         model.Enum_Appointment_Status_UnAvailable,
			"user_id":        uid,
			"user_course_id": courseId,
			"update_ts":      nowTs,
		}
		mapUpdates["gym_id"] = gymId

		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id IN (?, ?)", lockLowID, lockHighID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d firstID:%d secondID:%d mapUpdates:%+v err:%+v\n", uid, lockLowID, lockHighID, mapUpdates, err)
			return err
		}

		// 同步内存模型，让调用方拿到最新字段
		applyBookedFields := func(m *model.CoachAppointmentModel) {
			m.Status = model.Enum_Appointment_Status_UnAvailable
			m.UserID = uid
			m.UserCourseID = courseId
			m.UpdateTs = nowTs
			m.GymId = gymId
		}
		applyBookedFields(&slotLow)
		applyBookedFields(&slotHigh)
		return nil
	})
	if err != nil {
		return err, firstOut, secondOut
	}

	// 还原成调用方传入的 first / second 顺序
	if swapped {
		firstOut, secondOut = slotHigh, slotLow
	} else {
		firstOut, secondOut = slotLow, slotHigh
	}
	return nil, firstOut, secondOut
}

func (imp *AppointmentInterfaceImp) SetAppointmentUnAvailable(coachid int, appointmentID int, unavailableReason int) (error, model.CoachAppointmentModel) {
	var err error
	cli := db.Get().Table(coach_appointments_tableName)

	// 先获取再更新的原子操作
	var stCoachAppointmentModel model.CoachAppointmentModel
	err = cli.Transaction(func(tx *gorm.DB) error {
		// 获取用户记录
		if err := tx.First(&stCoachAppointmentModel, "appointment_id = ?", appointmentID).Error; err != nil {
			fmt.Printf("get err, coachid:%d appointmentID:%d\n", coachid, appointmentID)
			return err
		}

		if stCoachAppointmentModel.Status != model.Enum_Appointment_Status_Available {
			return errors.New("book status unavailable")
		}

		// 更新用户记录
		mapUpdates := map[string]interface{}{}
		mapUpdates["status"] = model.Enum_Appointment_Status_UnAvailable
		mapUpdates["b_set_unavailable_by_coach"] = true
		mapUpdates["unavailable_by_coach_reason"] = unavailableReason
		mapUpdates["update_ts"] = time.Now().Unix()
		stCoachAppointmentModel.Status = model.Enum_Appointment_Status_UnAvailable
		stCoachAppointmentModel.UpdateTs = time.Now().Unix()

		// 更新用户数据，使用 Update 方法
		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id = ?", appointmentID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, coachid:%d appointmentID:%d mapUpdates:%+v\n", coachid, appointmentID, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err, stCoachAppointmentModel
}

// 用户取消约课，将课程变回可用状态，即所有用户都可预约
func (imp *AppointmentInterfaceImp) CancelAppointmentBooked(uid int64, lessonID string, appointmentID int) error {
	var err error
	cli := db.Get().Table(coach_appointments_tableName)

	// 先获取再更新的原子操作
	err = cli.Transaction(func(tx *gorm.DB) error {
		var stCoachAppointmentModel model.CoachAppointmentModel
		// 获取用户记录
		if err := tx.First(&stCoachAppointmentModel, "appointment_id = ?", appointmentID).Error; err != nil {
			fmt.Printf("get err, uid:%d appointmentID:%d\n", uid, appointmentID)
			return err
		}

		if stCoachAppointmentModel.Status == model.Enum_Appointment_Status_Available {
			return errors.New("book already been cancel")
		}

		// 更新用户记录
		mapUpdates := map[string]interface{}{}
		mapUpdates["status"] = model.Enum_Appointment_Status_Available
		mapUpdates["user_id"] = 0
		mapUpdates["user_course_id"] = 0
		mapUpdates["canceled_course"] = lessonID
		mapUpdates["update_ts"] = time.Now().Unix()
		stCoachAppointmentModel.Status = model.Enum_Appointment_Status_Available
		stCoachAppointmentModel.UserID = 0
		stCoachAppointmentModel.UserCourseID = 0
		stCoachAppointmentModel.UpdateTs = time.Now().Unix()

		// 更新用户数据，使用 Update 方法
		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id = ?", appointmentID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d appointmentID:%d mapUpdates:%+v\n", uid, appointmentID, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err
}

// CancelAppointmentBookedTwo 半小时槽位方案下，一次原子取消 2 条 30min record。
// 流程：单事务 + FOR UPDATE 行锁（ID 升序），任一条仍处于 Booked 即重置 2 条为 Available；
// 2 条都已 Available 视为「重复取消」，返回 "book already been cancel"。
func (imp *AppointmentInterfaceImp) CancelAppointmentBookedTwo(uid int64, lessonID string, firstAppointmentID int, secondAppointmentID int) error {
	if firstAppointmentID == secondAppointmentID || firstAppointmentID <= 0 || secondAppointmentID <= 0 {
		return errors.New("invalid appointment id pair")
	}

	lockLowID, lockHighID := firstAppointmentID, secondAppointmentID
	if lockLowID > lockHighID {
		lockLowID, lockHighID = lockHighID, lockLowID
	}

	cli := db.Get().Table(coach_appointments_tableName)
	return cli.Transaction(func(tx *gorm.DB) error {
		var slotLow, slotHigh model.CoachAppointmentModel
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&slotLow, "appointment_id = ?", lockLowID).Error; err != nil {
			fmt.Printf("get low err, uid:%d lockLowID:%d err:%+v\n", uid, lockLowID, err)
			return err
		}
		if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&slotHigh, "appointment_id = ?", lockHighID).Error; err != nil {
			fmt.Printf("get high err, uid:%d lockHighID:%d err:%+v\n", uid, lockHighID, err)
			return err
		}

		// 2 条都已 Available → 已经取消过了
		if slotLow.Status == model.Enum_Appointment_Status_Available &&
			slotHigh.Status == model.Enum_Appointment_Status_Available {
			return errors.New("book already been cancel")
		}

		mapUpdates := map[string]interface{}{
			"status":          model.Enum_Appointment_Status_Available,
			"user_id":         0,
			"user_course_id":  0,
			"canceled_course": lessonID,
			"update_ts":       time.Now().Unix(),
		}
		if err := tx.Model(&model.CoachAppointmentModel{}).Where("appointment_id IN (?, ?)", lockLowID, lockHighID).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d firstID:%d secondID:%d mapUpdates:%+v err:%+v\n", uid, lockLowID, lockHighID, mapUpdates, err)
			return err
		}
		return nil
	})
}

const invitation_code_tableName = "invitation_code"

func (imp *InvitationCodeInterfaceImp) GetCode(code string) (*model.InvitationCodeModel, error) {
	var err error
	var invitationCode = new(model.InvitationCodeModel)
	cli := db.Get()
	err = cli.Table(invitation_code_tableName).Where("invitation_code = ?", code).First(invitationCode).Error
	return invitationCode, err
}

func (imp *InvitationCodeInterfaceImp) AddCode(stInvitationCodeModel *model.InvitationCodeModel) error {
	cli := db.Get()
	return cli.Table(invitation_code_tableName).Save(stInvitationCodeModel).Error
}

func (imp *InvitationCodeInterfaceImp) UpdateCode(code string, uid int64) error {
	var err error
	cli := db.Get().Table(invitation_code_tableName)

	// 先获取再更新的原子操作
	err = cli.Transaction(func(tx *gorm.DB) error {
		var stInvitationCodeModel model.InvitationCodeModel

		// 获取用户记录
		if err := tx.First(&stInvitationCodeModel, "invitation_code = ?", code).Error; err != nil {
			fmt.Printf("get err, uid:%d code:%s\n", uid, code)
			return err
		}

		if stInvitationCodeModel.IsUsed == true {
			return errors.New("code has used")
		}

		// 更新用户记录
		mapUpdates := map[string]interface{}{}
		mapUpdates["is_used"] = true
		mapUpdates["used_uid"] = uid
		mapUpdates["used_ts"] = time.Now().Unix()

		// 更新用户数据，使用 Update 方法
		if err := tx.Model(&model.InvitationCodeModel{}).Where("invitation_code = ?", code).Updates(mapUpdates).Error; err != nil {
			fmt.Printf("update err, uid:%d code:%s mapUpdates:%+v\n", uid, code, mapUpdates)
			tx.Rollback()
			return err
		}

		return nil
	})
	return err
}

func (imp *InvitationCodeInterfaceImp) GetCount() (int64, error) {
	cli := db.Get()
	var count int64
	err := cli.Table(invitation_code_tableName).Model(&model.InvitationCodeModel{}).Count(&count).Error
	return count, err
}

const coach_page_banner_tableName = "coach_page_banner"

func (imp *CoachPageBannerInterfaceImp) GetBannerList() ([]model.CoachPageBannerModel, error) {
	var err error
	var vecCoachPageBannerModel []model.CoachPageBannerModel
	cli := db.Get()
	err = cli.Table(coach_page_banner_tableName).Order("priority DESC").Find(&vecCoachPageBannerModel).Error
	return vecCoachPageBannerModel, err
}

func getTodayEndTs() int64 {
	// 获取当前时间
	now := time.Now()

	// 创建当天零点的时间
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 加一天，得到次日零点的时间
	nextMidnight := midnight.Add(24 * time.Hour)

	// 返回次日零点的时间戳
	return nextMidnight.Unix()
}

// 包装 fmt.Printf，增加文件名和函数名打印
func Printf(format string, args ...interface{}) {
	// 这里传递 2 以获取更上层的调用者信息
	fileName, fullFuncName := getCallerInfo(2)

	var funcName string
	vecFullFuncName := strings.Split(fullFuncName, ".")
	if len(vecFullFuncName) > 0 {
		funcName = vecFullFuncName[len(vecFullFuncName)-1]
	} else {
		funcName = fullFuncName
	}
	format = fmt.Sprintf("[%s:%s] %s\n", fileName, funcName, format)
	fmt.Printf(format, args...)
}

// 获取调用者的文件名和函数名
func getCallerInfo(skip int) (string, string) {
	pc, file, _, ok := runtime.Caller(skip)
	if !ok {
		return "unknown", "unknown"
	}
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return "unknown", "unknown"
	}
	return path.Base(file), fn.Name()
}

const pre_trail_manage_tableName = "pre_trail_manage"

// AddTrailManage 添加体验课记录
func (imp *PreTrailManageInterfaceImp) AddTrailManage(trail *model.PreTrailManageModel) error {
	cli := db.Get()
	return cli.Table(pre_trail_manage_tableName).Save(trail).Error
}

// GetTrailManageById 根据ID获取体验课记录
func (imp *PreTrailManageInterfaceImp) GetTrailManageById(id int64) (*model.PreTrailManageModel, error) {
	var err error
	var trail = new(model.PreTrailManageModel)
	cli := db.Get()
	err = cli.Table(pre_trail_manage_tableName).Where("id = ?", id).First(trail).Error
	return trail, err
}

// GetTrailManageByPhone 根据手机号获取体验课记录
func (imp *PreTrailManageInterfaceImp) GetTrailManageByPhone(userPhone string) (*model.PreTrailManageModel, error) {
	var err error
	var trail = new(model.PreTrailManageModel)
	cli := db.Get()
	err = cli.Table(pre_trail_manage_tableName).Where("user_phone = ?", userPhone).First(trail).Error
	return trail, err
}

// GetTrailManageByToken 根据H5链接token获取体验课记录
func (imp *PreTrailManageInterfaceImp) GetTrailManageByToken(h5LinkToken string) (*model.PreTrailManageModel, error) {
	var err error
	var trail = new(model.PreTrailManageModel)
	cli := db.Get()
	err = cli.Table(pre_trail_manage_tableName).Where("h5_link_token = ?", h5LinkToken).First(trail).Error
	return trail, err
}

// UpdateTrailManage 更新体验课记录
func (imp *PreTrailManageInterfaceImp) UpdateTrailManage(id int64, mapUpdates map[string]interface{}) error {
	cli := db.Get()
	return cli.Table(pre_trail_manage_tableName).Model(&model.PreTrailManageModel{}).Where("id = ?", id).Updates(mapUpdates).Error
}

// GetTrailManageList 分页获取体验课列表（按创建时间降序）
func (imp *PreTrailManageInterfaceImp) GetTrailManageList(offset, pageSize int) ([]model.PreTrailManageModel, error) {
	var err error
	var vecTrailManage []model.PreTrailManageModel
	cli := db.Get()
	err = cli.Table(pre_trail_manage_tableName).Order("created_ts DESC").Offset(offset).Limit(pageSize).Find(&vecTrailManage).Error
	return vecTrailManage, err
}

// GetTrailManageStatusCount 获取体验课链接总数及各状态数量
func (imp *PreTrailManageInterfaceImp) GetTrailManageStatusCount() (*model.PreTrailManageStatusCountModel, error) {
	count := new(model.PreTrailManageStatusCountModel)
	err := db.Get().Raw(`
		SELECT
			COUNT(*) AS total_count,
			COUNT(CASE WHEN link_status = ? THEN 1 END) AS pending_count,
			COUNT(CASE WHEN link_status = ? THEN 1 END) AS used_count,
			COUNT(CASE WHEN link_status = ? THEN 1 END) AS cancel_count,
			COUNT(CASE WHEN link_status = ? THEN 1 END) AS expired_count
		FROM pre_trail_manage`,
		model.Enum_Link_Status_Pending,
		model.Enum_Link_Status_Used,
		model.Enum_Link_Status_Cancel,
		model.Enum_Link_Status_Expired,
	).Scan(count).Error
	return count, err
}

// GetTrailManageListByCoachId 根据教练ID获取体验课列表
func (imp *PreTrailManageInterfaceImp) GetTrailManageListByCoachId(coachId int, page, pageSize int) ([]model.PreTrailManageModel, error) {
	var err error
	var vecTrailManage []model.PreTrailManageModel
	cli := db.Get()
	offset := (page - 1) * pageSize
	err = cli.Table(pre_trail_manage_tableName).Where("coach_id = ?", coachId).Order("created_ts DESC").Offset(offset).Limit(pageSize).Find(&vecTrailManage).Error
	return vecTrailManage, err
}

// GetTrailManageListByGymId 根据门店ID获取体验课列表
func (imp *PreTrailManageInterfaceImp) GetTrailManageListByGymId(gymId int, page, pageSize int) ([]model.PreTrailManageModel, error) {
	var err error
	var vecTrailManage []model.PreTrailManageModel
	cli := db.Get()
	offset := (page - 1) * pageSize
	err = cli.Table(pre_trail_manage_tableName).Where("gym_id = ?", gymId).Order("created_ts DESC").Offset(offset).Limit(pageSize).Find(&vecTrailManage).Error
	return vecTrailManage, err
}

// GetTrailManageListByLessonDate 根据课程日期获取体验课列表
func (imp *PreTrailManageInterfaceImp) GetTrailManageListByLessonDate(lessonDate int64, page, pageSize int) ([]model.PreTrailManageModel, error) {
	var err error
	var vecTrailManage []model.PreTrailManageModel
	cli := db.Get()
	offset := (page - 1) * pageSize
	err = cli.Table(pre_trail_manage_tableName).Where("lesson_date = ?", lessonDate).Order("created_ts DESC").Offset(offset).Limit(pageSize).Find(&vecTrailManage).Error
	return vecTrailManage, err
}

// GetTrailManageListByLessonTime 按课程开始时间范围获取体验课列表
// 游标翻页：首页传 lastLessonTimeBeg=0，后续传上一页最后一条的 lesson_time_beg
func (imp *PreTrailManageInterfaceImp) GetTrailManageListByLessonTime(lessonTimeBeg, lessonTimeEnd, lastLessonTimeBeg int64, limit int) ([]model.PreTrailManageModel, error) {
	var vecTrailManage []model.PreTrailManageModel
	var err error
	if lastLessonTimeBeg > 0 {
		err = db.Get().Raw(`
			SELECT *
			FROM pre_trail_manage
			WHERE lesson_time_beg >= ?
			  AND lesson_time_beg < ?
			  AND lesson_time_beg < ?
			ORDER BY lesson_time_beg DESC, created_ts DESC
			LIMIT ?`, lessonTimeBeg, lessonTimeEnd, lastLessonTimeBeg, limit).
			Scan(&vecTrailManage).Error
	} else {
		err = db.Get().Raw(`
			SELECT *
			FROM pre_trail_manage
			WHERE lesson_time_beg >= ?
			  AND lesson_time_beg < ?
			ORDER BY lesson_time_beg DESC, created_ts DESC
			LIMIT ?`, lessonTimeBeg, lessonTimeEnd, limit).
			Scan(&vecTrailManage).Error
	}
	return vecTrailManage, err
}

// GetTrailManageListByPhone 根据手机号获取体验课列表
func (imp *PreTrailManageInterfaceImp) GetTrailManageListByPhone(userPhone string) ([]model.PreTrailManageModel, error) {
	var err error
	var vecTrailManage []model.PreTrailManageModel
	cli := db.Get()
	err = cli.Table(pre_trail_manage_tableName).Where("user_phone = ?", userPhone).Order("created_ts DESC").Find(&vecTrailManage).Error
	return vecTrailManage, err
}

const coach_metrics_snapshot_tableName = "coach_metrics_snapshot"

// AddSnapshot 添加教练指标快照
func (imp *CoachMetricsSnapshotInterfaceImp) AddSnapshot(snapshot *model.CoachMetricsSnapshotModel) error {
	cli := db.Get()
	return cli.Table(coach_metrics_snapshot_tableName).Save(snapshot).Error
}

// GetSnapshotByCoachAndDate 根据教练ID和数据口径日期获取快照
func (imp *CoachMetricsSnapshotInterfaceImp) GetSnapshotByCoachAndDate(coachId int, metricsAsOfDate int) (*model.CoachMetricsSnapshotModel, error) {
	var err error
	var snapshot = new(model.CoachMetricsSnapshotModel)
	cli := db.Get()
	err = cli.Table(coach_metrics_snapshot_tableName).Where("coach_id = ? AND metrics_as_of_date = ?", coachId, metricsAsOfDate).First(snapshot).Error
	return snapshot, err
}

// GetAllSnapshots 获取所有教练指标快照
func (imp *CoachMetricsSnapshotInterfaceImp) GetAllSnapshots() ([]model.CoachMetricsSnapshotModel, error) {
	var err error
	var snapshots []model.CoachMetricsSnapshotModel
	cli := db.Get()
	err = cli.Table(coach_metrics_snapshot_tableName).Order("metrics_as_of_date DESC").Find(&snapshots).Error
	return snapshots, err
}

// GetSnapshotsByCoachId 根据教练ID获取快照列表
func (imp *CoachMetricsSnapshotInterfaceImp) GetSnapshotsByCoachId(coachId int) ([]model.CoachMetricsSnapshotModel, error) {
	var err error
	var snapshots []model.CoachMetricsSnapshotModel
	cli := db.Get()
	err = cli.Table(coach_metrics_snapshot_tableName).Where("coach_id = ?", coachId).Order("metrics_as_of_date DESC").Find(&snapshots).Error
	return snapshots, err
}

// GetSnapshotsByDate 根据日期获取快照列表
func (imp *CoachMetricsSnapshotInterfaceImp) GetSnapshotsByDate(metricsAsOfDate int) ([]model.CoachMetricsSnapshotModel, error) {
	var err error
	var snapshots []model.CoachMetricsSnapshotModel
	cli := db.Get()
	err = cli.Table(coach_metrics_snapshot_tableName).Where("metrics_as_of_date = ?", metricsAsOfDate).Order("coach_id ASC").Find(&snapshots).Error
	return snapshots, err
}

// CoursePackageRenewalInterfaceImp 课包续费记录接口实现

const course_package_renewal_tableName = "course_package_renewal"

// AddRenewalRecord 添加续费记录
func (imp *CoursePackageRenewalInterfaceImp) AddRenewalRecord(renewalRecord *model.CoursePackageRenewalModel) error {
	cli := db.Get()
	return cli.Table(course_package_renewal_tableName).Create(renewalRecord).Error
}

// GetRenewalRecordsByPackageID 根据课包ID获取续费记录列表
func (imp *CoursePackageRenewalInterfaceImp) GetRenewalRecordsByPackageID(packageID string) ([]*model.CoursePackageRenewalModel, error) {
	var err error
	var records []*model.CoursePackageRenewalModel
	cli := db.Get()
	err = cli.Table(course_package_renewal_tableName).Where("package_id = ?", packageID).Order("renewal_time DESC").Find(&records).Error
	return records, err
}

// ScanAllRenewalRecords 扫描全表，通过主键ID游标分页
func (imp *CoursePackageRenewalInterfaceImp) ScanAllRenewalRecords(lastId int64, limit int) ([]*model.CoursePackageRenewalModel, error) {
	cli := db.Get()
	var records []*model.CoursePackageRenewalModel
	var err error
	if lastId != 0 {
		err = cli.Raw("SELECT * FROM "+course_package_renewal_tableName+" WHERE id > ? ORDER BY id ASC LIMIT ?", lastId, limit).Scan(&records).Error
	} else {
		err = cli.Raw("SELECT * FROM "+course_package_renewal_tableName+" ORDER BY id ASC LIMIT ?", limit).Scan(&records).Error
	}
	return records, err
}

// CoreOpDailyStatInterfaceImp 核心操作按天统计接口实现

const core_op_daily_stat_tableName = "core_op_daily_stat"

// incrCoreOpDailyStatCol 通过 INSERT ... ON DUPLICATE KEY UPDATE 对指定列原子 +1
// 依赖 stat_date 上的 UNIQUE 索引
func incrCoreOpDailyStatCol(statDate int, col string) error {
	cli := db.Get()
	now := time.Now().Unix()
	sql := fmt.Sprintf(
		"INSERT INTO %s (stat_date, %s, created_at, updated_at) VALUES (?, 1, ?, ?) "+
			"ON DUPLICATE KEY UPDATE %s = %s + 1, updated_at = ?",
		core_op_daily_stat_tableName, col, col, col,
	)
	return cli.Exec(sql, statDate, now, now, now).Error
}

// IncrUserBookCount 用户主动约课 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrUserBookCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "user_book_count")
}

// IncrCoachScheduleCount 教练排课 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCoachScheduleCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "coach_schedule_count")
}

// IncrCoachSetUnavailableCount 教练设置不可用时间 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCoachSetUnavailableCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "coach_set_unavailable_count")
}

// IncrCoursePackageOrderCount 课包下单 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCoursePackageOrderCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "course_package_order_count")
}

// IncrCoursePackagePaySuccessCount 课包支付成功 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCoursePackagePaySuccessCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "course_package_pay_success_count")
}

// IncrUserCancelBookCount 用户主动取消预约 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrUserCancelBookCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "user_cancel_book_count")
}

// IncrCoachCancelBookCount 教练取消预约 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCoachCancelBookCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "coach_cancel_book_count")
}

// IncrCourseCompleteWriteOffCount 课程完成核销 +1
func (imp *CoreOpDailyStatInterfaceImp) IncrCourseCompleteWriteOffCount(statDate int) error {
	return incrCoreOpDailyStatCol(statDate, "course_complete_write_off_count")
}

// GetByDate 获取指定日期统计
func (imp *CoreOpDailyStatInterfaceImp) GetByDate(statDate int) (*model.CoreOpDailyStatModel, error) {
	var err error
	var stat = new(model.CoreOpDailyStatModel)
	cli := db.Get()
	err = cli.Table(core_op_daily_stat_tableName).Where("stat_date = ?", statDate).First(stat).Error
	return stat, err
}

// GetByDateRange 获取日期区间统计，按日期升序
func (imp *CoreOpDailyStatInterfaceImp) GetByDateRange(begDate int, endDate int) ([]model.CoreOpDailyStatModel, error) {
	var err error
	var stats []model.CoreOpDailyStatModel
	cli := db.Get()
	err = cli.Table(core_op_daily_stat_tableName).Where("stat_date >= ? AND stat_date <= ?", begDate, endDate).Order("stat_date ASC").Find(&stats).Error
	return stats, err
}

const missed_lesson_op_record_tableName = "missed_lesson_op_record"

// AddMissedLessonOpRecord 新增一条补核销/补取消操作记录
func (imp *MissedLessonOpRecordInterfaceImp) AddMissedLessonOpRecord(record *model.MissedLessonOpRecordModel) error {
	cli := db.Get()
	return cli.Table(missed_lesson_op_record_tableName).Create(record).Error
}

// GetMissedLessonOpRecordList 游标分页获取操作记录列表（按id降序，lastId<=0取第一页）
func (imp *MissedLessonOpRecordInterfaceImp) GetMissedLessonOpRecordList(lastId int64, limit int) ([]model.MissedLessonOpRecordModel, error) {
	var vec []model.MissedLessonOpRecordModel
	cli := db.Get()
	tx := cli.Table(missed_lesson_op_record_tableName)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}

// GetMissedLessonOpRecordListByPhone 按手机号游标分页获取操作记录列表（按id降序，lastId<=0取第一页）
func (imp *MissedLessonOpRecordInterfaceImp) GetMissedLessonOpRecordListByPhone(phoneNumber string, lastId int64, limit int) ([]model.MissedLessonOpRecordModel, error) {
	var vec []model.MissedLessonOpRecordModel
	cli := db.Get()
	tx := cli.Table(missed_lesson_op_record_tableName).Where("phone_number = ?", phoneNumber)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}

const gift_course_record_tableName = "gift_course_record"

// AddGiftCourseRecord 新增一条赠课记录（写入后 record.ID 会被回填）
func (imp *GiftCourseRecordInterfaceImp) AddGiftCourseRecord(record *model.GiftCourseRecordModel) error {
	cli := db.Get()
	return cli.Table(gift_course_record_tableName).Create(record).Error
}

// UpdateGiftCourseRecordPackageId 回填赠课生成的课包id
func (imp *GiftCourseRecordInterfaceImp) UpdateGiftCourseRecordPackageId(id int64, packageId string) error {
	cli := db.Get()
	return cli.Table(gift_course_record_tableName).Where("id = ?", id).Update("package_id", packageId).Error
}

// GetGiftCourseRecordList 游标分页获取赠课记录列表（按id降序，lastId<=0取第一页）
func (imp *GiftCourseRecordInterfaceImp) GetGiftCourseRecordList(lastId int64, limit int) ([]model.GiftCourseRecordModel, error) {
	var vec []model.GiftCourseRecordModel
	cli := db.Get()
	tx := cli.Table(gift_course_record_tableName)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}

// GetGiftCourseRecordListByPhone 按手机号游标分页获取赠课记录列表（按id降序，lastId<=0取第一页）
func (imp *GiftCourseRecordInterfaceImp) GetGiftCourseRecordListByPhone(phoneNumber string, lastId int64, limit int) ([]model.GiftCourseRecordModel, error) {
	var vec []model.GiftCourseRecordModel
	cli := db.Get()
	tx := cli.Table(gift_course_record_tableName).Where("phone_number = ?", phoneNumber)
	if lastId > 0 {
		tx = tx.Where("id < ?", lastId)
	}
	err := tx.Order("id DESC").Limit(limit).Find(&vec).Error
	return vec, err
}
