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
			batch_id, partner_id, card_code, face_value, status, print_status, expired_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)`,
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
			card.ExpiredAt,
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
			status, print_status, redeemed_partner_user_id, redeemed_at, expired_at, created_at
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

// GetGiftCardDetailByCode 根据卡码查询礼品卡详情。
func GetGiftCardDetailByCode(ctx context.Context, cardCode string) (*model.GiftCardDetail, error) {
	var card model.GiftCardDetail
	err := global.DB.GetContext(
		ctx,
		&card,
		`SELECT c.card_id, c.batch_id, b.batch_no, c.partner_id, c.card_code, c.face_value,
			c.status, c.print_status, c.redeemed_partner_user_id, c.redeemed_at, c.expired_at, c.created_at
		FROM gift_cards c
		LEFT JOIN gift_card_batches b ON c.batch_id = b.batch_id
		WHERE c.card_code = ?`,
		cardCode,
	)
	if err != nil {
		return nil, err
	}

	return &card, nil
}

// ListGiftCardsForExport 查询指定批次下可导出的礼品卡码。
func ListGiftCardsForExport(ctx context.Context, batchID int64) ([]model.GiftCardExportItem, error) {
	var cards []model.GiftCardExportItem
	err := global.DB.SelectContext(
		ctx,
		&cards,
		`SELECT card_code, face_value, expired_at
		FROM gift_cards
		WHERE batch_id = ? AND status = ?
		ORDER BY card_id ASC`,
		batchID,
		model.GiftCardStatusUnused,
	)
	if err != nil {
		return nil, err
	}

	return cards, nil
}

// MarkGiftCardsExportedByBatchID 标记指定批次礼品卡码已导出待校验。
func MarkGiftCardsExportedByBatchID(ctx context.Context, tx *sqlx.Tx, batchID int64) error {
	_, err := tx.ExecContext(
		ctx,
		`UPDATE gift_cards
		SET print_status = ?
		WHERE batch_id = ? AND status = ? AND print_status = ?`,
		model.PrintStatusExported,
		batchID,
		model.GiftCardStatusUnused,
		model.PrintStatusNotExported,
	)
	return err
}

// ListGiftCardsByCodesForUpdate 根据卡码批量查询礼品卡，并加行锁。
func ListGiftCardsByCodesForUpdate(ctx context.Context, tx *sqlx.Tx, cardCodes []string) ([]model.GiftCard, error) {
	var cards []model.GiftCard

	query, args, err := sqlx.In(
		`SELECT card_id, batch_id, partner_id, card_code, face_value,
			status, print_status, redeemed_partner_user_id, redeemed_at, expired_at, created_at, updated_at
		FROM gift_cards
		WHERE card_code IN (?)
		FOR UPDATE`,
		cardCodes,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.SelectContext(ctx, &cards, tx.Rebind(query), args...); err != nil {
		return nil, err
	}

	return cards, nil
}

// MarkGiftCardsVerifiedByCodes 标记一批礼品卡码已校验完成。
func MarkGiftCardsVerifiedByCodes(ctx context.Context, tx *sqlx.Tx, batchID int64, cardCodes []string) error {
	query, args, err := sqlx.In(
		`UPDATE gift_cards
		SET print_status = ?
		WHERE batch_id = ? AND card_code IN (?) AND status = ? AND print_status = ?`,
		model.PrintStatusVerified,
		batchID,
		cardCodes,
		model.GiftCardStatusUnused,
		model.PrintStatusExported,
	)
	if err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if int(rows) != len(cardCodes) {
		return errors.New("礼品卡校验状态更新数量不一致")
	}

	return nil
}

// GetGiftCardByCodeForUpdate 根据兑换码查询礼品卡，并加行锁。
func GetGiftCardByCodeForUpdate(ctx context.Context, tx *sqlx.Tx, cardCode string) (*model.GiftCard, error) {
	var card model.GiftCard

	// FOR UPDATE 是行锁：事务结束前，其他请求不能同时修改这张卡。
	err := tx.GetContext(
		ctx,
		&card,
		`SELECT card_id, batch_id, partner_id, card_code, face_value,
			status, print_status, redeemed_partner_user_id, redeemed_at, expired_at, created_at, updated_at
		FROM gift_cards
		WHERE card_code = ?
		FOR UPDATE`,
		cardCode,
	)
	if err != nil {
		return nil, err
	}

	return &card, nil
}

// MarkGiftCardRedeemed 标记礼品卡已被合作方用户兑换。
func MarkGiftCardRedeemed(ctx context.Context, tx *sqlx.Tx, cardID int64, partnerUserID int64) error {
	result, err := tx.ExecContext(
		ctx,
		`UPDATE gift_cards
		SET status = ?, redeemed_partner_user_id = ?, redeemed_at = NOW()
		WHERE card_id = ? AND status = ?`,
		model.GiftCardStatusRedeemed,
		partnerUserID,
		cardID,
		model.GiftCardStatusUnused,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("礼品卡不是未兑换状态")
	}

	return nil
}
