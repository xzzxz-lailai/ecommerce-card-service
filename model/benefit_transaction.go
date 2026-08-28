package model

import "time"

const (
	// BenefitChangeTypeRedeemCard 礼品卡兑换入账，余额增加。
	BenefitChangeTypeRedeemCard int8 = 1
	// BenefitChangeTypeOrderPay 下单支付扣减，余额减少。
	BenefitChangeTypeOrderPay int8 = 2
	// BenefitChangeTypeRefund 订单退款入账，余额增加。
	BenefitChangeTypeRefund int8 = 3
)

// BenefitTransaction 额度流水表，对应 benefit_transactions。
type BenefitTransaction struct {
	TransactionID  int64     `db:"transaction_id"`   // 流水ID
	TransactionNo  string    `db:"transaction_no"`   // 流水号
	AccountID      int64     `db:"account_id"`       // 额度账户ID
	PartnerID      int64     `db:"partner_id"`       // 合作方ID
	PartnerUserID  int64     `db:"partner_user_id"`  // 合作方用户映射ID
	ChangeType     int8      `db:"change_type"`      // 变动类型：1礼品卡兑换增加，2下单扣减，3订单退款增加
	ChangeAmount   int       `db:"change_amount"`    // 变动金额，单位：分
	BalanceBefore  int       `db:"balance_before"`   // 变动前余额，单位：分
	BalanceAfter   int       `db:"balance_after"`    // 变动后余额，单位：分
	RelatedCardID  *int64    `db:"related_card_id"`  // 关联礼品卡ID
	RelatedOrderID *int64    `db:"related_order_id"` // 关联订单ID
	Remark         *string   `db:"remark"`           // 备注
	CreatedAt      time.Time `db:"created_at"`       // 创建时间
}
