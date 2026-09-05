package repo

import (
	"context"

	"card-service/global"
	"card-service/model"

	"github.com/jmoiron/sqlx"
)

// GetBenefitAccountByPartnerUserID 查询合作方用户额度账户。
func GetBenefitAccountByPartnerUserID(ctx context.Context, partnerID int64, partnerUserID int64) (*model.BenefitAccount, error) {
	var account model.BenefitAccount
	err := global.DB.GetContext(
		ctx,
		&account,
		`SELECT account_id, partner_id, partner_user_id, balance, frozen_balance, status, created_at, updated_at
		FROM benefit_accounts
		WHERE partner_id = ? AND partner_user_id = ?`,
		partnerID,
		partnerUserID,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

// GetBenefitAccountForUpdate 查询用户额度账户，并加行锁。
func GetBenefitAccountForUpdate(ctx context.Context, tx *sqlx.Tx, partnerID int64, partnerUserID int64) (*model.BenefitAccount, error) {
	var account model.BenefitAccount
	err := tx.GetContext(
		ctx,
		&account,
		`SELECT account_id, partner_id, partner_user_id, balance, frozen_balance, status, created_at, updated_at
		FROM benefit_accounts
		WHERE partner_id = ? AND partner_user_id = ?
		FOR UPDATE`,
		partnerID,
		partnerUserID,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

// CreateBenefitAccount 创建用户额度账户。
func CreateBenefitAccount(ctx context.Context, tx *sqlx.Tx, account *model.BenefitAccount) error {
	result, err := tx.ExecContext(
		ctx,
		`INSERT INTO benefit_accounts (partner_id, partner_user_id, balance, frozen_balance, status)
		VALUES (?, ?, ?, ?, ?)`,
		account.PartnerID,
		account.PartnerUserID,
		account.Balance,
		account.FrozenBalance,
		account.Status,
	)
	if err != nil {
		return err
	}

	accountID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	account.AccountID = accountID

	return nil
}

// AddBenefitAccountBalance 增加用户额度账户余额。
func AddBenefitAccountBalance(ctx context.Context, tx *sqlx.Tx, accountID int64, amount int) error {
	_, err := tx.ExecContext(
		ctx,
		`UPDATE benefit_accounts
		SET balance = balance + ?
		WHERE account_id = ?`,
		amount,
		accountID,
	)
	return err
}
