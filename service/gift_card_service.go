package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"card-service/global"
	"card-service/model"
	"card-service/repo"
)

// GenerateGiftCards 根据已审批通过的批次生成礼品卡码。
func GenerateGiftCards(ctx context.Context, batchID int64, generatedBy int64) (*model.GenerateGiftCardsResponse, error) {
	if batchID <= 0 {
		return nil, errors.New("批次ID不能为空")
	}
	if generatedBy <= 0 {
		return nil, errors.New("生成人ID不能为空")
	}

	// 查询批次，并校验是否允许生成礼品卡码。
	batch, err := repo.GetGiftCardBatchByID(ctx, batchID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("批次不存在")
		}
		return nil, err
	}
	if batch.ApprovalStatus != model.ApprovalStatusApproved {
		return nil, errors.New("只有审批通过的批次才能生成礼品卡")
	}
	if batch.TotalCount <= 0 || batch.FaceValue <= 0 || batch.PartnerID <= 0 {
		return nil, errors.New("批次数据不合法")
	}
	if batch.GenerateStatus == 1 {
		return nil, errors.New("当前批次已生成礼品卡")
	}

	// 先在内存里生成本批次的所有礼品卡码。
	cards := make([]model.GiftCard, 0, batch.TotalCount)
	cardCodes := make(map[string]struct{}, batch.TotalCount)

	for i := 0; i < batch.TotalCount; i++ {
		cardCode, err := generateGiftCardCode()
		if err != nil {
			return nil, err
		}
		if _, exists := cardCodes[cardCode]; exists {
			i--
			continue
		}
		cardCodes[cardCode] = struct{}{}

		cards = append(cards, model.GiftCard{
			BatchID:     batch.BatchID,
			PartnerID:   batch.PartnerID,
			CardCode:    cardCode,
			FaceValue:   batch.FaceValue,
			Status:      model.GiftCardStatusUnused,
			PrintStatus: model.PrintStatusNotExported,
		})
	}

	// 同一个事务内标记批次已生成，并批量写入礼品卡码。
	tx, err := global.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // 只要这个函数提前 return，就自动执行 Rollback

	// 先抢占生成资格，避免重复点击导致重复生成。
	if err := repo.MarkGiftCardBatchGenerated(ctx, tx, batchID, generatedBy); err != nil {
		return nil, err
	}

	// 批量插入本批次生成的礼品卡码。
	if err := repo.BatchCreateGiftCards(ctx, tx, cards); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.GenerateGiftCardsResponse{
		BatchID:        batchID,
		GeneratedCount: len(cards),
	}, nil
}

// ListGiftCardsByBatchID 分页查询某个批次下的礼品卡码。
func ListGiftCardsByBatchID(ctx context.Context, batchID int64, page int) ([]model.GiftCardListItem, error) {
	const pageSize = 10

	if batchID <= 0 {
		return nil, errors.New("批次ID不能为空")
	}
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * pageSize
	return repo.ListGiftCardsByBatchID(ctx, batchID, pageSize, offset)
}

// generateGiftCardCode 生成礼品卡兑换码，格式如 XX-8K3P-9Q2M-X7A6。
func generateGiftCardCode() (string, error) {
	part1, err := randomString(4)
	if err != nil {
		return "", err
	}
	part2, err := randomString(4)
	if err != nil {
		return "", err
	}
	part3, err := randomString(4)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("XX-%s-%s-%s", part1, part2, part3), nil
}
