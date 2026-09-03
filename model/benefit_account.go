package model

import "time"

const (
	// BenefitAccountStatusDisabled 禁用，额度账户不可使用。
	BenefitAccountStatusDisabled int8 = iota
	// BenefitAccountStatusNormal 正常，额度账户可兑换、扣减和退款。
	BenefitAccountStatusNormal
)

// BenefitAccount 用户额度账户表，对应 benefit_accounts。
type BenefitAccount struct {
	AccountID     int64     `db:"account_id"`      // 额度账户ID
	PartnerID     int64     `db:"partner_id"`      // 合作方ID
	PartnerUserID int64     `db:"partner_user_id"` // 合作方用户映射ID
	Balance       int       `db:"balance"`         // 当前可用余额，单位：分
	FrozenBalance int       `db:"frozen_balance"`  // 冻结余额，单位：分
	Status        int8      `db:"status"`          // 状态：1正常，0禁用
	CreatedAt     time.Time `db:"created_at"`      // 创建时间
	UpdatedAt     time.Time `db:"updated_at"`      // 更新时间
}

// BenefitAccountResponse 合作方用户额度账户响应。
type BenefitAccountResponse struct {
	AccountID        int64 `json:"account_id"`        // 额度账户ID，未创建账户时为0
	PartnerID        int64 `json:"partner_id"`        // 合作方ID
	PartnerUserID    int64 `json:"partner_user_id"`   // 合作方用户ID
	Balance          int   `json:"balance"`           // 当前余额，单位：分
	FrozenBalance    int   `json:"frozen_balance"`    // 冻结余额，单位：分
	AvailableBalance int   `json:"available_balance"` // 可用余额，单位：分
	Status           int8  `json:"status"`            // 状态：1正常，0禁用
}
