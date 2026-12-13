package model

const (
	OfficialArchiveTargetCoach = 1 // 教练档案
	OfficialArchiveTargetGym   = 2 // 门店档案
)

// 教练附件类别（共 5 类）
const (
	ArchiveCatCoachIDCardFront     = "id_card_front"      // 身份证人像面（单份）
	ArchiveCatCoachIDCardBack      = "id_card_back"       // 身份证国徽面（单份）
	ArchiveCatCoachQualification   = "qualification_cert" // 教练资格证书（多份）
	ArchiveCatCoachPersonalPhoto   = "personal_photo"     // 个人照片（多份）
	ArchiveCatCoachContract        = "coach_contract"     // 教练签约协议（多份）
)

// 门店附件类别（共 4 类）
const (
	ArchiveCatGymContract          = "gym_contract"        // 门店合作协议（多份）
	ArchiveCatGymBusinessLicense   = "business_license"    // 营业执照（单份）
	ArchiveCatGymLegalIDCardFront  = "legal_id_card_front" // 法人身份证人像面（单份）
	ArchiveCatGymLegalIDCardBack   = "legal_id_card_back"  // 法人身份证国徽面（单份）
)

// 官方档案操作日志动作
const (
	ArchiveActionUpdateProfile = "update_profile"
	ArchiveActionUploadFile    = "upload_file"
	ArchiveActionReplaceFile   = "replace_file"
	ArchiveActionDeleteFile    = "delete_file"
	ArchiveActionPreviewFile   = "preview_file"
	ArchiveActionDownloadFile  = "download_file"
)

// OfficialArchiveProfileModel 官方档案主表模型（教练/门店内部补录资料）。
type OfficialArchiveProfileModel struct {
	ID                int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	TargetType        int    `gorm:"column:target_type" json:"target_type"`
	TargetID          int    `gorm:"column:target_id" json:"target_id"`
	RealName          string `gorm:"column:real_name" json:"real_name"`
	IntroRemark       string `gorm:"column:intro_remark" json:"intro_remark"`
	LegalPersonName   string `gorm:"column:legal_person_name" json:"legal_person_name"`
	ContactName       string `gorm:"column:contact_name" json:"contact_name"`
	ContactPhone      string `gorm:"column:contact_phone" json:"contact_phone"`
	GymAddress        string `gorm:"column:gym_address" json:"gym_address"`
	ContractStartDate string `gorm:"column:contract_start_date" json:"contract_start_date"`
	ContractEndDate   string `gorm:"column:contract_end_date" json:"contract_end_date"`
	CreatedBy         string `gorm:"column:created_by" json:"created_by"`
	UpdatedBy         string `gorm:"column:updated_by" json:"updated_by"`
	CreatedTs         int64  `gorm:"column:created_ts" json:"created_ts"`
	UpdatedTs         int64  `gorm:"column:updated_ts" json:"updated_ts"`
}

// OfficialArchiveAttachmentModel 官方档案附件表模型。
type OfficialArchiveAttachmentModel struct {
	ID           int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	TargetType   int    `gorm:"column:target_type" json:"target_type"`
	TargetID     int    `gorm:"column:target_id" json:"target_id"`
	Category     string `gorm:"column:category" json:"category"`
	FileName     string `gorm:"column:file_name" json:"file_name"`
	ObjectKey    string `gorm:"column:object_key" json:"object_key"`
	CloudFileURL string `gorm:"column:cloud_file_url" json:"cloud_file_url"`
	ContentType  string `gorm:"column:content_type" json:"content_type"`
	FileSize     int64  `gorm:"column:file_size" json:"file_size"`
	Version      int    `gorm:"column:version" json:"version"`
	IsActive     bool   `gorm:"column:is_active" json:"is_active"`
	UploadedBy   string `gorm:"column:uploaded_by" json:"uploaded_by"`
	UploadedTs   int64  `gorm:"column:uploaded_ts" json:"uploaded_ts"`
}

// OfficialArchiveLogModel 官方档案操作日志表模型。
type OfficialArchiveLogModel struct {
	ID           int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	TargetType   int    `gorm:"column:target_type" json:"target_type"`
	TargetID     int    `gorm:"column:target_id" json:"target_id"`
	OperatorName string `gorm:"column:operator_name" json:"operator_name"`
	Action       string `gorm:"column:action" json:"action"`
	Summary      string `gorm:"column:summary" json:"summary"`
	Result       string `gorm:"column:result" json:"result"`
	CreatedTs    int64  `gorm:"column:created_ts" json:"created_ts"`
}
