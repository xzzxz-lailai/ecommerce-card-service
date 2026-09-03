package model

import "time"

const (
	// ApprovalStatusPending 待审批，运营已提交申请，老板还未处理。
	ApprovalStatusPending int8 = iota
	// ApprovalStatusApproved 已通过，老板已审批，可以生成礼品卡。
	ApprovalStatusApproved
	// ApprovalStatusRejected 已拒绝，老板驳回了本次申请。
	ApprovalStatusRejected
)

// GiftCardBatch 礼品卡批次表，对应 gift_card_batches。
type GiftCardBatch struct {
	BatchID         int64      `db:"batch_id"`          // 批次ID
	BatchNo         string     `db:"batch_no"`          // 批次号
	PartnerID       int64      `db:"partner_id"`        // 合作方ID
	FaceValue       int        `db:"face_value"`        // 单张礼品卡面额，单位：分
	TotalCount      int        `db:"total_count"`       // 本批次礼品卡数量
	TotalAmount     int        `db:"total_amount"`      // 本批次总面额，单位：分
	ExpireAt        *time.Time `db:"expire_at"`         // 本批次礼品卡统一过期时间
	ApprovalStatus  int8       `db:"approval_status"`   // 审批状态：0待审批，1已通过，2已拒绝
	GenerateStatus  int8       `db:"generate_status"`   // 生成状态：0未生成，1已生成
	PrintStatus     int8       `db:"print_status"`      // 制卡状态：0未导出，1已导出待校验，2已校验完成
	GeneratedBy     *int64     `db:"generated_by"`      // 生成人ID
	GeneratedAt     *time.Time `db:"generated_at"`      // 生成时间
	ApplicantUserID int64      `db:"applicant_user_id"` // 申请人ID
	ApproverUserID  *int64     `db:"approver_user_id"`  // 审批人ID
	ApprovedAt      *time.Time `db:"approved_at"`       // 审批通过时间
	RejectReason    *string    `db:"reject_reason"`     // 拒绝原因
	Remark          *string    `db:"remark"`            // 备注
	CreatedAt       time.Time  `db:"created_at"`        // 创建时间
	UpdatedAt       time.Time  `db:"updated_at"`        // 更新时间
}

// CreateGiftCardBatchRequest 创建礼品卡批次请求。
type CreateGiftCardBatchRequest struct {
	PartnerID  int64   `json:"partner_id" binding:"required"`       // 合作方ID
	FaceValue  int     `json:"face_value" binding:"required,gt=0"`  // 单张面额，单位：分
	TotalCount int     `json:"total_count" binding:"required,gt=0"` // 创建数量
	ExpireAt   string  `json:"expire_at" binding:"required"`        // 本批次统一过期时间
	Remark     *string `json:"remark"`                              // 备注
}

// CreateGiftCardBatchResponse 创建礼品卡批次响应。
type CreateGiftCardBatchResponse struct {
	BatchID        int64  `json:"batch_id"`        // 批次ID
	BatchNo        string `json:"batch_no"`        // 批次号
	ApprovalStatus int8   `json:"approval_status"` // 审批状态
	ExpireAt       string `json:"expire_at"`       // 本批次统一过期时间
}

// ApproveGiftCardBatchRequest 审批礼品卡批次请求。
type ApproveGiftCardBatchRequest struct {
	ApprovalStatus int8    `json:"approval_status" binding:"required,oneof=1 2"` // 审批结果：1通过，2拒绝
	RejectReason   *string `json:"reject_reason"`                                // 拒绝原因，拒绝时必填
}

// ApproveGiftCardBatchResponse 审批礼品卡批次响应。
type ApproveGiftCardBatchResponse struct {
	BatchID        int64 `json:"batch_id"`        // 批次ID
	ApprovalStatus int8  `json:"approval_status"` // 审批状态
}

// GiftCardBatchListItem 礼品卡批次列表项。
type GiftCardBatchListItem struct {
	BatchID         int64      `json:"batch_id" db:"batch_id"`                   // 批次ID
	BatchNo         string     `json:"batch_no" db:"batch_no"`                   // 批次号
	PartnerID       int64      `json:"partner_id" db:"partner_id"`               // 合作方ID
	FaceValue       int        `json:"face_value" db:"face_value"`               // 单张面额，单位：分
	TotalCount      int        `json:"total_count" db:"total_count"`             // 创建数量
	TotalAmount     int        `json:"total_amount" db:"total_amount"`           // 总面额，单位：分
	ExpireAt        *time.Time `json:"expire_at" db:"expire_at"`                 // 本批次统一过期时间
	ApprovalStatus  int8       `json:"approval_status" db:"approval_status"`     // 审批状态
	GenerateStatus  int8       `json:"generate_status" db:"generate_status"`     // 生成状态
	PrintStatus     int8       `json:"print_status" db:"print_status"`           // 制卡状态
	GeneratedBy     *int64     `json:"generated_by" db:"generated_by"`           // 生成人ID
	GeneratedAt     *time.Time `json:"generated_at" db:"generated_at"`           // 生成时间
	ApplicantUserID int64      `json:"applicant_user_id" db:"applicant_user_id"` // 申请人ID
	ApproverUserID  *int64     `json:"approver_user_id" db:"approver_user_id"`   // 审批人ID
	ApprovedAt      *time.Time `json:"approved_at" db:"approved_at"`             // 审批时间
	RejectReason    *string    `json:"reject_reason" db:"reject_reason"`         // 拒绝原因
	Remark          *string    `json:"remark" db:"remark"`                       // 备注
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`               // 创建时间
}
