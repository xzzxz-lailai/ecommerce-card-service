package repo

import (
	"context"
	"errors"

	"card-service/global"
	"card-service/model"

	"github.com/jmoiron/sqlx"
)

// MarkGiftCardBatchGenerated 标记批次已生成，防止重复生成。
func MarkGiftCardBatchGenerated(ctx context.Context, tx *sqlx.Tx, batchID int64, generatedBy int64) error {
	result, err := tx.ExecContext(
		ctx,
		`UPDATE gift_card_batches
		SET generate_status = 1, generated_by = ?, generated_at = NOW()
		WHERE batch_id = ? AND generate_status = 0`,
		generatedBy,
		batchID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("当前批次已生成礼品卡")
	}

	return nil
}

// BatchCreateGiftCards 批量插入系统生成的礼品卡码。
func BatchCreateGiftCards(ctx context.Context, tx *sqlx.Tx, cards []model.GiftCard) error {
	stmt, err := tx.PreparexContext( // 提前准备一条 INSERT SQL 模板,下面循环里重复使用它
		ctx,
		`INSERT INTO gift_cards (
			batch_id, partner_id, card_code, face_value, status, print_status
		) VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, card := range cards {
		if _, err := stmt.ExecContext(
			ctx,
			card.BatchID,
			card.PartnerID,
			card.CardCode,
			card.FaceValue,
			card.Status,
			card.PrintStatus,
		); err != nil {
			return err
		}
	}

	return nil
}

// ListGiftCardsByBatchID 分页查询指定批次下的礼品卡码。
func ListGiftCardsByBatchID(ctx context.Context, batchID int64, limit int, offset int) ([]model.GiftCardListItem, error) {
	var cards []model.GiftCardListItem
	err := global.DB.SelectContext(
		ctx,
		&cards,
		`SELECT card_id, batch_id, partner_id, card_code, face_value,
			status, print_status, redeemed_partner_user_id, redeemed_at, created_at
		FROM gift_cards
		WHERE batch_id = ?
		ORDER BY card_id ASC
		LIMIT ? OFFSET ?`,
		batchID,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}

	return cards, nil
}
