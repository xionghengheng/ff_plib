package dao

import (
	"github.com/xionghengheng/ff_plib/db/model"
)

// UserInterface 用户数据模型接口
type UserInterface interface {
	//根据uid获取用户信息
	GetUser(uid int64) (*model.UserInfoModel, error)

	//根据uid列表批量获取用户信息
	GetUserListByUids(uids []int64) ([]model.UserInfoModel, error)

	//根据openid获取用户信息
	GetUserByOpenId(openid string) (*model.UserInfoModel, error)

	//根据wx安全回调的traceid获取用户信息
	GetUserByTraceId(traceid string) (*model.UserInfoModel, error)

	//根据手机号获取用户信息
	GetUserByPhone(phone string) (*model.UserInfoModel, error)

	//根据昵称获取用户信息
	GetUserByNick(nick string) (*model.UserInfoModel, error)

	//插入用户信息
	UpsertUser(user *model.UserInfoModel) error

	//更新用户信息
	UpdateUserInfo(uid int64, mapUpdates map[string]interface{}) error

	//更新用户电话号码
	UpdateUserPhone(uid int64, phone string) error

	//删除用户信息（慎用，用户后台清空数据）
	RemoveUser(openid string) error

	//根据uid获取用户信息
	GetAllUser() ([]model.UserInfoModel, error)

	//通过教练id获取用户信息
	GetUserByCoachId(coachId int) (*model.UserInfoModel, error)

	// 通过通卡绑定门店id获取用户信息
	GetUserListByBindPassCardGymId(bindPassCardGymId int) (*model.UserInfoModel, error)
}

// UserInterfaceImp 用户数据模型实现
type UserInterfaceImp struct{}

// Imp 实现实例
var ImpUser UserInterface = &UserInterfaceImp{}

// SmsInterface 用户数据模型接口
type SmsInterface interface {
	GetCode(uniqid string) (*model.SmsVerificationCodeModel, error)
	AddCode(code *model.SmsVerificationCodeModel) error
	UpdateCodeUserStatus(uniqid string) error
}

// SmsInterfaceImp 用户数据模型实现
type SmsInterfaceImp struct{}

// Imp 实现实例
var ImpSms SmsInterface = &SmsInterfaceImp{}

// GymInterface 用户数据模型接口
type GymInterface interface {
	GetGymList() ([]model.GymInfoModel, error)
	GetGymInfoByGymId(gymId int) (model.GymInfoModel, error)
	// 添加门店
	CreateGym(gym *model.GymInfoModel) error
	// 更新场馆信息
	UpdateGymInfo(gymId int, mapUpdates map[string]interface{}) error
}

// GymInterfaceImp 用户数据模型实现
type GymInterfaceImp struct{}

// Imp 实现实例
var ImpGym GymInterface = &GymInterfaceImp{}

// CourseInterface 用户数据模型接口
type CourseInterface interface {
	GetCourseList() ([]model.CourseModel, error)
	GetCourseById(id int) (*model.CourseModel, error)
}

// CourseInterfaceImp 用户数据模型实现
type CourseInterfaceImp struct{}

// Imp 实现实例
var ImpCourse CourseInterface = &CourseInterfaceImp{}

// TaskInterface 任务数据模型接口
type TaskInterface interface {
	// 游标分页获取任务列表（按task_id降序，lastTaskId<=0取第一页）
	GetTaskList(lastTaskId int, limit int) ([]model.TaskModel, error)
	// 游标分页获取所有上架任务（按display_order升序、task_id降序，lastTaskId<=0取第一页）
	GetOnlineTaskList(lastTaskId int, limit int) ([]model.TaskModel, error)
	GetTaskById(taskId int) (*model.TaskModel, error)
	// 添加任务
	CreateTask(task *model.TaskModel) error
	// 更新任务信息
	UpdateTaskInfo(taskId int, mapUpdates map[string]interface{}) error
}

// TaskInterfaceImp 任务数据模型实现
type TaskInterfaceImp struct{}

// Imp 实现实例
var ImpTask TaskInterface = &TaskInterfaceImp{}

// CoachTaskRecordInterface 教练任务完成记录接口
type CoachTaskRecordInterface interface {
	// 新增教练任务完成记录
	AddCoachTaskRecord(record *model.CoachTaskRecordModel) error
	// 根据教练id和任务id获取任务完成记录
	GetCoachTaskRecord(coachId int, taskId int) (*model.CoachTaskRecordModel, error)
	// 按教练id游标分页获取任务完成记录（按id降序，lastId<=0取第一页）
	GetCoachTaskRecordListByCoachId(coachId int, lastId int64, limit int) ([]model.CoachTaskRecordModel, error)
	// 游标分页获取全量教练任务完成记录（按id降序，lastId<=0取第一页）
	GetAllCoachTaskRecordList(lastId int64, limit int) ([]model.CoachTaskRecordModel, error)
	// 更新教练任务完成记录
	UpdateCoachTaskRecord(coachId int, taskId int, mapUpdates map[string]interface{}) error
}

// CoachTaskRecordInterfaceImp 教练任务完成记录实现
type CoachTaskRecordInterfaceImp struct{}

// Imp 实现实例
var ImpCoachTaskRecord CoachTaskRecordInterface = &CoachTaskRecordInterfaceImp{}

// CoachInterface 教练数据模型接口
type CoachInterface interface {

	//通过教练id获取教练详细信息
	GetCoachById(id int) (*model.CoachModel, error)

	GetCoachAll() ([]model.CoachModel, error)

	//根据场地id+优先级 获取教练列表
	GetCoachListByGymId(gymId int) ([]model.CoachModel, error)

	//新建教练
	CreateCoach(coach *model.CoachModel) error

	//设置不可约时间是否同步到下周
	SetCoachCloneLessonUnAvaliableSwitch(coach_id int, value int) error

	//更新教练信息
	UpdateCoachInfo(coach_id int, mapUpdates map[string]interface{}) error
}

// CoachInterfaceImp 教练数据模型实现
type CoachInterfaceImp struct{}

// Imp 实现实例
var ImpCoach CoachInterface = &CoachInterfaceImp{}

// CoursePackageInterface 课包数据模型接口
type CoursePackageInterface interface {

	//根据uid获取免费课包
	GetTrailCoursePackage(uid int64) (*model.CoursePackageModel, error)

	//轻量级判断用户是否买过付费课包
	JudgeUserHadBuyPaidPackage(uid int64) (bool, error)

	//根据uid获取付费课包
	GetPayCoursePackageList(uid int64) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个uid的课包列表
	GetCoursePackageListByUid(uid int64) ([]model.CoursePackageModel, error)

	//根据课包id获取课包详情
	GetCoursePackageById(packageId string) (*model.CoursePackageModel, error)

	//根据课包id列表批量获取课包详情
	GetCoursePackageListByIds(packageIds []string) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个教练的所有课课包列表
	GetAllCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个教练的体验课课包列表
	GetTrailCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个教练的付费课课包列表
	GetPayCoursePackageListByCoachId(coachId int, limit int) ([]model.CoursePackageModel, error)

	//按最后一节课上课的升序，拉取某个教练的所有课课包列表
	GetListByCoachIdAndLastFinishLessonTs(coachId int, limit int) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个教练下，用户购买的的所有课包列表
	GetAllPackageListByCoachIdAndUid(coachId int, uid int64) ([]model.CoursePackageModel, error)

	//按时间降序拉取某个教练下，用户购买的的付费课包列表
	GetPayCoursePackageListByCoachIdAndUid(coachId int, uid int64) ([]model.CoursePackageModel, error)

	//预约成功后，扣减一节课时
	SubCourseCnt(packageId string, uniId string) error

	//总数和剩余数都会添加
	AddCourseCnt(packageId string, cnt int) error

	//归还剩余计数（因为取消或旷课 归还剩余次数）
	AddRemainCourseCnt(packageId string, cnt int) error

	//发放课包到用户资产
	AddCoursePackage2Uid(stCoursePackageModel *model.CoursePackageModel) error

	//场地id、教练id和课程id一致，则直接走续费逻辑
	FindSamePackage(uid int64, gymId int, coachId int, courseId int) (*model.CoursePackageModel, error)

	//课包和场地解耦
	FindSamePackageNew(uid int64, coachId int, courseId int) (*model.CoursePackageModel, error)
	//课包和场地解耦
	FindSamePackageNewRule(uid int64, coachId int) (*model.CoursePackageModel, error)

	//新用户可以更新体验课课包里的教练or场地【谨慎使用】
	UpdateCoursePackage(uid int64, packageId string, mapUpdates map[string]interface{}) error

	//跨表事务，添加单次课，并扣减次数
	//预约成功后，扣减一节课时
	AddLessonAndSubCourseCnt(packageId string, uniId string, stCoursePackageSingleLessonModel *model.CoursePackageSingleLessonModel) error

	//获取所有课包，通过创建时间来分页
	GetAllCoursePackageList(ts int64) ([]model.CoursePackageModel, error)

	//获取体验课课包，通过创建时间来分页
	GetAllTrailCoursePackageList(ts int64) ([]model.CoursePackageModel, error)

	//获取付费课课包，通过创建时间来分页
	GetAllPaidCoursePackageList(ts int64) ([]model.CoursePackageModel, error)
}

// CoursePackageInterfaceImp 课包数据模型实现
type CoursePackageInterfaceImp struct{}

// Imp 实现实例
var ImpCoursePackage CoursePackageInterface = &CoursePackageInterfaceImp{}

// GetSingleLessonListByPackageId 课包单次课数据模型接口
type CoursePackageSingleLessonInterface interface {
	GetSingleLessonById(uid int64, lessonId string) (*model.CoursePackageSingleLessonModel, error)
	GetSingleLessonByAppointmentId(uid int64, appointmentID int) ([]model.CoursePackageSingleLessonModel, error)
	GetSingleLessonListByPackageId(uid int64, packageId string) ([]model.CoursePackageSingleLessonModel, error)
	AddSingleLesson2Package(stCoursePackageSingleLessonModel *model.CoursePackageSingleLessonModel) error
	UpdateSingleLesson(uid int64, lessonId string, mapUpdates map[string]interface{}) error
	GetSingleLessonListFinishNotSendMsgWriteComment(nowTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error)
	// 查询在 [writeOffMinTs, writeOffMaxTs] 内核销完成且尚未发送训练总结提醒的次课（不含二维码字段）
	GetCompletedSingleLessonListNotSendTrainSummary(writeOffMinTs, writeOffMaxTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error)
	GetSingleLessonListNotFinish(nowTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error)
	GetSingleLessonListMissed(limit int) ([]model.CoursePackageSingleLessonModel, error)
	GetTodaySingleLessonListNotSendMsgGoLesson(ts int64, limit int) ([]model.CoursePackageSingleLessonModel, error)
	GetCompletedSingleLessonListByCoachId(coachId int, uBegTs int64) ([]model.CoursePackageSingleLessonModel, error)
	// 统计教练在 [beginTs, endTs) 内预约上课、当前状态为已旷课的课程数，包含所有课包类型。
	CountMissedSingleLessonsByCoachID(coachID int, beginTs, endTs int64) (uint32, error)

	//获取所有次课信息，通过创建时间来分页
	GetAllSingleLessonList(createTs int64) ([]model.CoursePackageSingleLessonModel, error)

	// 获取所有次课信息，通过创建时间来分页，不查询二维码图片
	GetAllSingleLessonListWithoutQrCodePic(createTs int64) ([]model.CoursePackageSingleLessonModel, error)

	// 获取已完成且核销时间在 [begin, end) 内的次课，不查询二维码图片，每页最多 500 条。
	// 按 write_off_ts DESC, lesson_id DESC 排序；begin、end 为 Unix 秒，翻页时保持不变。
	// 首页传 lastWriteOffTs=0、lastLessonID=""，后续传上一页末条的 WriteOffTs、LessonID。
	GetCompletedListByWriteOffTsWithoutQr(begin, end, lastWriteOffTs int64, lastLessonID string) ([]model.CoursePackageSingleLessonModel, error)

	//获取所有旷课的课程，通过创建时间来分页
	GetAllMissedSingleLessonList(createTs int64) ([]model.CoursePackageSingleLessonModel, error)

	// 基于教练id分页获取单次课列表，按时间范围获取
	// status>0时按状态过滤，status<=0则获取全部状态
	// 游标翻页：首页传lastScheduleBegTs=0，后续传上一页最后一条的schedule_beg_ts
	GetSingleLessonListByCoachd(coachId int, monthBegTs int64, monthEndTs int64, status int, lastScheduleBegTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error)

	GetSingleLessonListByCreateTsDesc(uid int64, packageId string) ([]model.CoursePackageSingleLessonModel, error)

	//基于门店id分页获取单次课列表，按月（schedule_beg_ts落在[monthBegTs, monthEndTs)区间内）获取
	//status>0时按状态过滤，status<=0则获取全部状态
	//游标翻页：首页传lastScheduleBegTs=0，后续传上一页最后一条的schedule_beg_ts
	GetSingleLessonListByGymId(gymId int, monthBegTs int64, monthEndTs int64, status int, lastScheduleBegTs int64, limit int) ([]model.CoursePackageSingleLessonModel, error)
}

// CoursePackageSingleLessonInterfaceImp 课包单次课数据模型实现
type CoursePackageSingleLessonInterfaceImp struct{}

// Imp 实现实例
var ImpCoursePackageSingleLesson CoursePackageSingleLessonInterface = &CoursePackageSingleLessonInterfaceImp{}

// PaymentOrderInterface 订单相关数据模型接口
type PaymentOrderInterface interface {

	//添加订单
	AddOrder(stPaymentOrderModel model.PaymentOrderModel) error

	//获取订单信息
	GetOrderById(orderId string, uid int64) (*model.PaymentOrderModel, error)

	//获取订单信息
	GetOrder(orderId string) (*model.PaymentOrderModel, error)

	//订单支付成功，更新订单数据
	UpdateOrderSucc(orderId string, uid int64, mapUpdates map[string]interface{}) error

	//获取订单列表，按时间降序排列
	GetOrderList(uid int64) ([]model.PaymentOrderModel, error)

	//从某个时间点开始，通过教练id，获取全量属于该教练的订单列表
	GetOrderListByCoachId(coachId int, begTs int64) ([]model.PaymentOrderModel, error)

	//通过课包id获取退款订单信息
	GetRefundOrderByPackageId(uid int64, packageId string) (*model.PaymentOrderModel, error)

	//通过课包id获取订单信息
	GetOrderByPackageId(uid int64, packageId string) ([]model.PaymentOrderModel, error)

	//获取所有订单，通过下单时间来分页
	GetAllOrderList(ts int64) ([]model.PaymentOrderModel, error)
}

// PaymentOrderInterfaceImp
type PaymentOrderInterfaceImp struct{}

// Imp 实现实例
var ImpPaymentOrder PaymentOrderInterface = &PaymentOrderInterfaceImp{}

// AppointmentInterface 预约课程的数据模型接口
type AppointmentInterface interface {

	//查询教练预约时间表，从某一天的零点时间戳开始
	GetAppointmentScheduleFromBegTs(gymId int, coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)
	// 教练支持多门店（一套时间表）
	GetAppointmentScheduleFromBegTsNew(coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)

	//查询教练预约时间表，从某一天的零点时间戳开始(已经有用户预约的)
	GetAppointmentScheduleHasUidFromBegTs(gymId int, coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)
	// 教练支持多门店（一套时间表）
	GetAppointmentScheduleHasUidFromBegTsNew(coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)

	//查询教练某一天的预约时间表
	GetAppointmentScheduleOneDay(gymId int, coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)
	// 教练支持多门店（一套时间表）
	GetAppointmentScheduleOneDayNew(coachid int, dayBegTs int64) ([]model.CoachAppointmentModel, error)

	//查询用户预约时间记录
	GetUserAppointmentRecordOneDay(uid int64, dayBegTs int64) ([]model.CoachAppointmentModel, error)
	GetUserAppointmentRecordFromBegTs(uid int64, dayBegTs int64, limit int) ([]model.CoachAppointmentModel, error)
	GetUserAppointmentRecord(uid int64, limit int) ([]model.CoachAppointmentModel, error)

	//通过预约id获取预约详情信息
	GetAppointmentById(appointmentID int) (*model.CoachAppointmentModel, error)

	DelAppointmentByCoach(appointmentID int, coachId int) error
	DelAppointmentByTime(coachId int, begTs int64, endTs int64) error

	GetAppointmentByBegTsAndEndTs(gymId int, coachid int, begTs int64, endTs int64) (*model.CoachAppointmentModel, error)
	// 教练支持多门店（一套时间表）
	GetAppointmentByBegTsAndEndTsNew(coachid int, begTs int64, endTs int64) (*model.CoachAppointmentModel, error)

	//用户发起约课
	SetAppointmentBooked(uid int64, appointmentID int, courseId int) (error, model.CoachAppointmentModel)
	// 兼容多门店
	SetAppointmentBookedNew(uid int64, appointmentID int, courseId int, gymId int) (error, model.CoachAppointmentModel)
	SetAppointmentUnAvailable(coachid int, appointmentID int, unavailableReason int) (error, model.CoachAppointmentModel)

	//用户取消约课
	CancelAppointmentBooked(uid int64, lessonID string, appointmentID int) error

	// 半小时槽位方案
	//一节 60min 课 = 2 条相邻 30min slot。
	//在同一事务内 SELECT ... FOR UPDATE 锁住两条 record，校验都为 Available 后一起置 Booked，
	//任一条不满足则整体回滚。两个 ID 必须不同；DAO 不校验时间相邻，调用方需自行保证。
	SetAppointmentBookedTwoNew(uid int64, firstAppointmentID int, secondAppointmentID int, courseId int, gymId int) (error, model.CoachAppointmentModel, model.CoachAppointmentModel)
	// 一次原子取消 2 条 30min record（同事务内全部置回 Available）
	CancelAppointmentBookedTwo(uid int64, lessonID string, firstAppointmentID int, secondAppointmentID int) error

	//教练端，设置可预约时间
	SetAppointmentSchedule(stCoachAppointmentModel model.CoachAppointmentModel) error

	//教练端，设置可预约时间
	SetAppointmentScheduleWithNewAppointment(stCoachAppointmentModel model.CoachAppointmentModel) (model.CoachAppointmentModel, error)
}

// AppointmentInterfaceImp
type AppointmentInterfaceImp struct{}

// Imp 实现实例
var ImpAppointment AppointmentInterface = &AppointmentInterfaceImp{}

// InvitationCodeInterface 预约课程的数据模型接口
type InvitationCodeInterface interface {

	//获取邀请码
	GetCode(code string) (*model.InvitationCodeModel, error)

	//更新邀请码
	UpdateCode(code string, uid int64) error

	//生成邀请码
	AddCode(stInvitationCodeModel *model.InvitationCodeModel) error

	//获取邀请码表的计数
	GetCount() (int64, error)
}

// InvitationCodeInterfaceImp
type InvitationCodeInterfaceImp struct{}

// Imp 实现实例
var ImpInvitationCode InvitationCodeInterface = &InvitationCodeInterfaceImp{}

// CoachPageBannerInterface 私教tab页顶部banner
type CoachPageBannerInterface interface {
	GetBannerList() ([]model.CoachPageBannerModel, error)
}

// CoachPageBannerInterfaceImp
type CoachPageBannerInterfaceImp struct{}

// Imp 实现实例
var ImpCoachPageBanner CoachPageBannerInterface = &CoachPageBannerInterfaceImp{}

// 用户反馈
type UserFeedBackInterface interface {
	CreateFeedback(feedback *model.UserFeedbackModel) error
	GetFeedbackList(userID int64, page, pageSize int) ([]model.UserFeedbackModel, error)
	GetFeedbackByID(id int64) (*model.UserFeedbackModel, error)
	UpdateFeedbackStatus(id int64, status int, reply string) error
	// 更新评价
	UpdateFeedback(id int64, mapUpdates map[string]interface{}) error
}

type UserFeedBackInterfaceInterfaceImp struct{}

// Imp 实现实例
var ImpUserFeedBack UserFeedBackInterface = &UserFeedBackInterfaceInterfaceImp{}

// PreTrailManageInterface 体验课管理数据模型接口
type PreTrailManageInterface interface {
	// 添加体验课记录
	AddTrailManage(trail *model.PreTrailManageModel) error

	// 根据ID获取体验课记录
	GetTrailManageById(id int64) (*model.PreTrailManageModel, error)

	// 根据手机号获取体验课记录
	GetTrailManageByPhone(userPhone string) (*model.PreTrailManageModel, error)

	// 根据H5链接token获取体验课记录
	GetTrailManageByToken(h5LinkToken string) (*model.PreTrailManageModel, error)

	// 更新体验课记录
	UpdateTrailManage(id int64, mapUpdates map[string]interface{}) error

	// 分页获取体验课列表（按创建时间降序）
	GetTrailManageList(page, pageSize int) ([]model.PreTrailManageModel, error)

	// 获取体验课链接总数及各状态数量
	GetTrailManageStatusCount() (*model.PreTrailManageStatusCountModel, error)

	// 根据教练ID获取体验课列表
	GetTrailManageListByCoachId(coachId int, page, pageSize int) ([]model.PreTrailManageModel, error)

	// 根据门店ID获取体验课列表
	GetTrailManageListByGymId(gymId int, page, pageSize int) ([]model.PreTrailManageModel, error)

	// 根据课程日期获取体验课列表
	GetTrailManageListByLessonDate(lessonDate int64, page, pageSize int) ([]model.PreTrailManageModel, error)

	// 按课程开始时间范围获取体验课列表（lesson_time_beg 落在 [lessonTimeBeg, lessonTimeEnd)）
	// 游标翻页：首页传 lastLessonTimeBeg=0，后续传上一页最后一条的 lesson_time_beg
	GetTrailManageListByLessonTime(lessonTimeBeg, lessonTimeEnd, lastLessonTimeBeg int64, limit int) ([]model.PreTrailManageModel, error)

	// 根据手机号获取体验课列表
	GetTrailManageListByPhone(userPhone string) ([]model.PreTrailManageModel, error)
}

// 体验课管理数据模型实现
type PreTrailManageInterfaceImp struct{}

// Imp 实现实例
var ImpPreTrailManage PreTrailManageInterface = &PreTrailManageInterfaceImp{}

// MissedLessonOpRecordInterface 异常课程补核销/补取消操作历史数据模型接口
type MissedLessonOpRecordInterface interface {
	// 新增一条补核销/补取消操作记录
	AddMissedLessonOpRecord(record *model.MissedLessonOpRecordModel) error
	// 游标分页获取操作记录列表（按id降序，lastId<=0取第一页）
	GetMissedLessonOpRecordList(lastId int64, limit int) ([]model.MissedLessonOpRecordModel, error)
	// 按手机号游标分页获取操作记录列表（按id降序，lastId<=0取第一页）
	GetMissedLessonOpRecordListByPhone(phoneNumber string, lastId int64, limit int) ([]model.MissedLessonOpRecordModel, error)
}

// 异常课程操作历史数据模型实现
type MissedLessonOpRecordInterfaceImp struct{}

// Imp 实现实例
var ImpMissedLessonOpRecord MissedLessonOpRecordInterface = &MissedLessonOpRecordInterfaceImp{}

// GiftCourseRecordInterface 赠课记录数据模型接口
type GiftCourseRecordInterface interface {
	// 新增一条赠课记录（写入后 record.ID 会被回填）
	AddGiftCourseRecord(record *model.GiftCourseRecordModel) error
	// 回填赠课生成的课包id
	UpdateGiftCourseRecordPackageId(id int64, packageId string) error
	// 游标分页获取赠课记录列表（按id降序，lastId<=0取第一页）
	GetGiftCourseRecordList(lastId int64, limit int) ([]model.GiftCourseRecordModel, error)
	// 按手机号游标分页获取赠课记录列表（按id降序，lastId<=0取第一页）
	GetGiftCourseRecordListByPhone(phoneNumber string, lastId int64, limit int) ([]model.GiftCourseRecordModel, error)
}

// 赠课记录数据模型实现
type GiftCourseRecordInterfaceImp struct{}

// Imp 实现实例
var ImpGiftCourseRecord GiftCourseRecordInterface = &GiftCourseRecordInterfaceImp{}

// CoachMetricsSnapshotInterface 教练指标快照数据模型接口
type CoachMetricsSnapshotInterface interface {
	// 添加教练指标快照
	AddSnapshot(snapshot *model.CoachMetricsSnapshotModel) error

	// 根据教练ID和数据口径日期获取快照
	GetSnapshotByCoachAndDate(coachId int, metricsAsOfDate int) (*model.CoachMetricsSnapshotModel, error)

	// 获取所有教练指标快照
	GetAllSnapshots() ([]model.CoachMetricsSnapshotModel, error)

	// 根据教练ID获取快照列表
	GetSnapshotsByCoachId(coachId int) ([]model.CoachMetricsSnapshotModel, error)

	// 根据日期获取快照列表
	GetSnapshotsByDate(metricsAsOfDate int) ([]model.CoachMetricsSnapshotModel, error)
}

// CoachMetricsSnapshotInterfaceImp 教练指标快照数据模型实现
type CoachMetricsSnapshotInterfaceImp struct{}

// Imp 实现实例
var ImpCoachMetricsSnapshot CoachMetricsSnapshotInterface = &CoachMetricsSnapshotInterfaceImp{}

// CoreOpDailyStatInterface 核心操作按天统计接口
type CoreOpDailyStatInterface interface {
	// 用户主动约课 +1
	IncrUserBookCount(statDate int) error

	// 教练排课 +1
	IncrCoachScheduleCount(statDate int) error

	// 教练设置不可用时间 +1
	IncrCoachSetUnavailableCount(statDate int) error

	// 课包下单 +1
	IncrCoursePackageOrderCount(statDate int) error

	// 课包支付成功 +1
	IncrCoursePackagePaySuccessCount(statDate int) error

	// 用户主动取消预约 +1
	IncrUserCancelBookCount(statDate int) error

	// 教练取消预约 +1
	IncrCoachCancelBookCount(statDate int) error

	// 课程完成核销 +1
	IncrCourseCompleteWriteOffCount(statDate int) error

	// 获取指定日期统计
	GetByDate(statDate int) (*model.CoreOpDailyStatModel, error)

	// 获取日期区间统计，按日期升序
	GetByDateRange(begDate int, endDate int) ([]model.CoreOpDailyStatModel, error)
}

// CoreOpDailyStatInterfaceImp 核心操作按天统计实现
type CoreOpDailyStatInterfaceImp struct{}

// Imp 实现实例
var ImpCoreOpDailyStat CoreOpDailyStatInterface = &CoreOpDailyStatInterfaceImp{}

// CoursePackageRenewalInterface 课包续费记录接口
type CoursePackageRenewalInterface interface {
	// 添加续费记录
	AddRenewalRecord(renewalRecord *model.CoursePackageRenewalModel) error
	// 根据课包ID获取续费记录列表
	GetRenewalRecordsByPackageID(packageID string) ([]*model.CoursePackageRenewalModel, error)
	// 扫描全表，通过创建时间分页
	ScanAllRenewalRecords(lastId int64, limit int) ([]*model.CoursePackageRenewalModel, error)
}

// CoursePackageRenewalInterfaceImp 教练指标快照数据模型实现
type CoursePackageRenewalInterfaceImp struct{}

// Imp 实现实例
var ImpCoursePackageRenewal CoursePackageRenewalInterface = &CoursePackageRenewalInterfaceImp{}
