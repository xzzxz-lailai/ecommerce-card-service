package repo

import (
	"context"
	"errors"

	"card-service/global"
	"card-service/model"

	"github.com/jmoiron/sqlx"
)

// CreateGiftCardBatch 插入一条待审批的礼品卡批次。
func CreateGiftCardBatch(ctx context.Context, batch *model.GiftCardBatch) error {
	result, err := global.DB.ExecContext(
		ctx,
		`INSERT INTO gift_card_batches (
			batch_no, partner_id, face_value, total_count, total_amount,
			expire_at, approval_status, applicant_user_id, remark
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		batch.BatchNo,
		batch.PartnerID,
		batch.FaceValue,
		batch.TotalCount,
		batch.TotalAmount,
		batch.ExpireAt,
		batch.ApprovalStatus,
		batch.ApplicantUserID,
		batch.Remark,
	)
	if err != nil {
		return err
	}

	batchID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	batch.BatchID = batchID

	return nil
}

// GetGiftCardBatchByID 根据批次ID查询批次。
func GetGiftCardBatchByID(ctx context.Context, batchID int64) (*model.GiftCardBatch, error) {
	var batch model.GiftCardBatch
	err := global.DB.GetContext(
		ctx,
		&batch,
		`SELECT batch_id, batch_no, partner_id, face_value, total_count, total_amount,
			expire_at, approval_status, generate_status, print_status, generated_by, generated_at,
			applicant_user_id, approver_user_id, approved_at,
			reject_reason, remark, created_at, updated_at
		FROM gift_card_batches
		WHERE batch_id = ?`,
		batchID,
	)
	if err != nil {
		return nil, err
	}

	return &batch, nil
}

// ApproveGiftCardBatch 更新批次审批状态。
func ApproveGiftCardBatch(ctx context.Context, batchID int64, approverUserID int64, approvalStatus int8, rejectReason *string) error {
	result, err := global.DB.ExecContext(
		ctx,
		`UPDATE gift_card_batches
		SET approval_status = ?, approver_user_id = ?, approved_at = NOW(), reject_reason = ?
		WHERE batch_id = ? AND approval_status = ?`,
		approvalStatus,
		approverUserID,
		rejectReason,
		batchID,
		model.ApprovalStatusPending,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("批次不是待审批状态")
	}

	return nil
}

// ListGiftCardBatches 分页查询礼品卡批次列表。
func ListGiftCardBatches(ctx context.Context, limit int, offset int) ([]model.GiftCardBatchListItem, error) {
	var batches []model.GiftCardBatchListItem
	err := global.DB.SelectContext(
		ctx,
		&batches,
		`SELECT batch_id, batch_no, partner_id, face_value, total_count, total_amount,
			expire_at, approval_status, generate_status, print_status, generated_by, generated_at,
			applicant_user_id, approver_user_id, approved_at,
			reject_reason, remark, created_at
		FROM gift_card_batches
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}

	return batches, nil
}

// MarkGiftCardBatchExported 标记批次已导出待校验。
func MarkGiftCardBatchExported(ctx context.Context, tx *sqlx.Tx, batchID int64) error {
	_, err := tx.ExecContext(
		ctx,
		`UPDATE gift_card_batches
		SET print_status = ?
		WHERE batch_id = ? AND print_status = ?`,
		model.PrintStatusExported,
		batchID,
		model.PrintStatusNotExported,
	)
	return err
}

// MarkGiftCardBatchVerified 标记批次制卡校验完成。
func MarkGiftCardBatchVerified(ctx context.Context, tx *sqlx.Tx, batchID int64) error {
	_, err := tx.ExecContext(
		ctx,
		`UPDATE gift_card_batches
		SET print_status = ?
		WHERE batch_id = ? AND print_status = ?`,
		model.PrintStatusVerified,
		batchID,
		model.PrintStatusExported,
	)
	return err
}
