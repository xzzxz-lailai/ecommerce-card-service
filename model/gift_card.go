package model

import "time"

const (
	// GiftCardStatusUnused 未兑换，礼品卡可被合作方用户兑换。
	GiftCardStatusUnused int8 = iota
	// GiftCardStatusRedeemed 已兑换，礼品卡已入账到用户额度账户。
	GiftCardStatusRedeemed
	// GiftCardStatusDisabled 已作废，礼品卡不可再兑换。
	GiftCardStatusDisabled
	// GiftCardStatusExpired 已过期，礼品卡超过有效期不可兑换。
	GiftCardStatusExpired
)

const (
	// PrintStatusNotExported 未导出，兑换码还没有导出给运营或印刷。
	PrintStatusNotExported int8 = iota
	// PrintStatusExported 已导出待印刷，兑换码已导出，等待印刷或发放前校验。
	PrintStatusExported
	// PrintStatusVerified 已校验完成，兑换码已通过印刷前或发放前校验。
	PrintStatusVerified
)

// GiftCard 礼品卡码表，对应 gift_cards。
type GiftCard struct {
	CardID                int64      `db:"card_id"`                  // 礼品卡ID
	BatchID               int64      `db:"batch_id"`                 // 批次ID
	PartnerID             int64      `db:"partner_id"`               // 合作方ID
	CardCode              string     `db:"card_code"`                // 礼品卡兑换码
	FaceValue             int        `db:"face_value"`               // 礼品卡面额，单位：分
	Status                int8       `db:"status"`                   // 状态：0未兑换，1已兑换，2已作废，3已过期
	PrintStatus           int8       `db:"print_status"`             // 制卡状态：0未导出，1已导出待印刷，2已校验完成
	RedeemedPartnerUserID *int64     `db:"redeemed_partner_user_id"` // 兑换人ID
	RedeemedAt            *time.Time `db:"redeemed_at"`              // 兑换时间
	ExpiredAt             *time.Time `db:"expired_at"`               // 过期时间
	CreatedAt             time.Time  `db:"created_at"`               // 创建时间
	UpdatedAt             time.Time  `db:"updated_at"`               // 更新时间
}

// GenerateGiftCardsResponse 生成礼品卡码响应。
type GenerateGiftCardsResponse struct {
	BatchID        int64 `json:"batch_id"`        // 批次ID
	GeneratedCount int   `json:"generated_count"` // 本次生成数量
}

// GiftCardListItem 礼品卡码列表项。
type GiftCardListItem struct {
	CardID                int64      `json:"card_id" db:"card_id"`                                   // 礼品卡ID
	BatchID               int64      `json:"batch_id" db:"batch_id"`                                 // 批次ID
	PartnerID             int64      `json:"partner_id" db:"partner_id"`                             // 合作方ID
	CardCode              string     `json:"card_code" db:"card_code"`                               // 礼品卡兑换码
	FaceValue             int        `json:"face_value" db:"face_value"`                             // 礼品卡面额，单位：分
	Status                int8       `json:"status" db:"status"`                                     // 状态：0未兑换，1已兑换，2已作废，3已过期
	PrintStatus           int8       `json:"print_status" db:"print_status"`                         // 制卡状态
	RedeemedPartnerUserID *int64     `json:"redeemed_partner_user_id" db:"redeemed_partner_user_id"` // 兑换人ID
	RedeemedAt            *time.Time `json:"redeemed_at" db:"redeemed_at"`                           // 兑换时间
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`                             // 创建时间
}
