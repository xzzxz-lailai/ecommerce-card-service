package repo

import (
	"context"

	"card-service/model"

	"github.com/jmoiron/sqlx"
)

// CreateBenefitTransaction 写入额度变动流水。
func CreateBenefitTransaction(ctx context.Context, tx *sqlx.Tx, transaction *model.BenefitTransaction) error {
	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO benefit_transactions (
			transaction_no, account_id, partner_id, partner_user_id, change_type,
			change_amount, balance_before, balance_after, related_card_id, related_order_id, remark
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		transaction.TransactionNo,
		transaction.AccountID,
		transaction.PartnerID,
		transaction.PartnerUserID,
		transaction.ChangeType,
		transaction.ChangeAmount,
		transaction.BalanceBefore,
		transaction.BalanceAfter,
		transaction.RelatedCardID,
		transaction.RelatedOrderID,
		transaction.Remark,
	)
	if err != nil {
		return err
	}

	transactionID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	transaction.TransactionID = transactionID

	return nil
}
