package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"card-service/model"
	"card-service/repo"
)

// CreateGiftCardBatch 创建礼品卡批次申请，等待老板审批。
func CreateGiftCardBatch(ctx context.Context, req *model.CreateGiftCardBatchRequest, applicantUserID int64) (*model.CreateGiftCardBatchResponse, error) {
	if req.PartnerID <= 0 {
		return nil, errors.New("合作方ID不能为空")
	}
	if req.FaceValue <= 0 {
		return nil, errors.New("礼品卡面额必须大于0")
	}
	if req.TotalCount <= 0 {
		return nil, errors.New("礼品卡数量必须大于0")
	}
	if applicantUserID <= 0 {
		return nil, errors.New("申请人ID不能为空")
	}

	expireAt, err := parseExpireAt(req.ExpireAt)
	if err != nil {
		return nil, err
	}

	batchNo, err := generateBatchNo() // 生成批次号
	if err != nil {
		return nil, err
	}

	batch := &model.GiftCardBatch{
		BatchNo:         batchNo,                        // 批次号，用于后台查询、审批和后续导出兑换码
		PartnerID:       req.PartnerID,                  // 合作方ID
		FaceValue:       req.FaceValue,                  // 单张礼品卡面额，单位分
		TotalCount:      req.TotalCount,                 // 本批次礼品卡数量
		TotalAmount:     req.FaceValue * req.TotalCount, // 总面额 = 单张面额 * 张数，单位分
		ExpireAt:        &expireAt,                      // 本批次礼品卡统一过期时间
		ApprovalStatus:  model.ApprovalStatusPending,    // 运营申请后先进入待审批状态
		ApplicantUserID: applicantUserID,                // 当前登录的内部账号ID
		Remark:          req.Remark,
	}

	if err := repo.CreateGiftCardBatch(ctx, batch); err != nil {
		return nil, err
	}

	return &model.CreateGiftCardBatchResponse{
		BatchID:        batch.BatchID,
		BatchNo:        batch.BatchNo,
		ApprovalStatus: batch.ApprovalStatus,
		ExpireAt:       expireAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// parseExpireAt 解析前端传来的过期时间。
func parseExpireAt(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("过期时间不能为空")
	}

	expireAt, err := time.ParseInLocation("2006-01-02 15:04:05", value, time.Local)
	if err != nil {
		return time.Time{}, errors.New("过期时间格式错误")
	}
	if !expireAt.After(time.Now()) {
		return time.Time{}, errors.New("过期时间必须大于当前时间")
	}

	return expireAt, nil
}

// generateBatchNo 生成批次号，便于后台查询和后续导出。
func generateBatchNo() (string, error) {
	code, err := randomString(4)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("GCB%s-%s", time.Now().Format("20060102"), code), nil
}

// randomString 使用安全随机数生成大写字母和数字组合。
func randomString(length int) (string, error) {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)
	max := big.NewInt(int64(len(letters))) // 转成*big.Int类型
	for i := range result {
		n, err := rand.Int(rand.Reader, max) // rand.Int 需要的最大值类型是 *big.Int
		if err != nil {
			return "", err
		}
		result[i] = letters[n.Int64()]
	}

	return string(result), nil
}

// ApproveGiftCardBatch 审批礼品卡批次，只修改审批状态。(老板审批)
func ApproveGiftCardBatch(ctx context.Context, batchID int64, req *model.ApproveGiftCardBatchRequest, approverUserID int64) (*model.ApproveGiftCardBatchResponse, error) {
	if batchID <= 0 {
		return nil, errors.New("批次ID不能为空")
	}
	if approverUserID <= 0 {
		return nil, errors.New("审批人ID不能为空")
	}
	if req.ApprovalStatus != model.ApprovalStatusApproved && req.ApprovalStatus != model.ApprovalStatusRejected {
		return nil, errors.New("审批状态错误")
	}

	var rejectReason *string
	if req.ApprovalStatus == model.ApprovalStatusRejected {
		if req.RejectReason == nil || strings.TrimSpace(*req.RejectReason) == "" {
			return nil, errors.New("拒绝原因不能为空")
		}
		reason := strings.TrimSpace(*req.RejectReason)
		rejectReason = &reason
	}

	batch, err := repo.GetGiftCardBatchByID(ctx, batchID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("批次不存在")
		}
		return nil, err
	}
	if batch.ApprovalStatus != model.ApprovalStatusPending {
		return nil, errors.New("只能审批待审批状态的批次")
	}

	if err := repo.ApproveGiftCardBatch(ctx, batchID, approverUserID, req.ApprovalStatus, rejectReason); err != nil {
		return nil, err
	}

	return &model.ApproveGiftCardBatchResponse{
		BatchID:        batchID,
		ApprovalStatus: req.ApprovalStatus,
	}, nil
}

// ListGiftCardBatches 分页查询礼品卡批次列表。
func ListGiftCardBatches(ctx context.Context, page int) ([]model.GiftCardBatchListItem, error) {
	const pageSize = 10

	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * pageSize
	return repo.ListGiftCardBatches(ctx, pageSize, offset)
}
