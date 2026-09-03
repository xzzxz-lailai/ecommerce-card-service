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
	// PrintStatusExported 已导出待校验，兑换码已导出给运营或印刷公司。
	PrintStatusExported
	// PrintStatusVerified 已校验完成，印刷完成后兑换码已通过校验。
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
	PrintStatus           int8       `db:"print_status"`             // 制卡状态：0未导出，1已导出待校验，2已校验完成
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
	ExpiredAt             *time.Time `json:"expired_at" db:"expired_at"`                             // 过期时间
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`                             // 创建时间
}

// GiftCardDetail 礼品卡详情，供后台按卡码查询。
type GiftCardDetail struct {
	CardID                int64      `json:"card_id" db:"card_id"`                                   // 礼品卡ID
	BatchID               int64      `json:"batch_id" db:"batch_id"`                                 // 批次ID
	BatchNo               string     `json:"batch_no" db:"batch_no"`                                 // 批次号
	PartnerID             int64      `json:"partner_id" db:"partner_id"`                             // 合作方ID
	CardCode              string     `json:"card_code" db:"card_code"`                               // 礼品卡兑换码
	FaceValue             int        `json:"face_value" db:"face_value"`                             // 礼品卡面额，单位：分
	Status                int8       `json:"status" db:"status"`                                     // 状态：0未兑换，1已兑换，2已作废，3已过期
	StatusText            string     `json:"status_text" db:"-"`                                     // 状态中文说明
	PrintStatus           int8       `json:"print_status" db:"print_status"`                         // 制卡状态
	PrintStatusText       string     `json:"print_status_text" db:"-"`                               // 制卡状态中文说明
	RedeemedPartnerUserID *int64     `json:"redeemed_partner_user_id" db:"redeemed_partner_user_id"` // 兑换人ID
	RedeemedAt            *time.Time `json:"redeemed_at" db:"redeemed_at"`                           // 兑换时间
	ExpiredAt             *time.Time `json:"expired_at" db:"expired_at"`                             // 过期时间
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`                             // 创建时间
}

// GiftCardExportItem 礼品卡码导出项。
type GiftCardExportItem struct {
	CardCode  string     `db:"card_code"`  // 礼品卡兑换码
	FaceValue int        `db:"face_value"` // 礼品卡面额，单位：分
	ExpiredAt *time.Time `db:"expired_at"` // 过期时间
}

// RedeemGiftCardRequest 合作方用户兑换礼品卡请求。
type RedeemGiftCardRequest struct {
	CardCode string `json:"card_code" binding:"required"` // 礼品卡兑换码
}

// RedeemGiftCardResponse 合作方用户兑换礼品卡响应。
type RedeemGiftCardResponse struct {
	CardID    int64  `json:"card_id"`    // 礼品卡ID
	CardCode  string `json:"card_code"`  // 礼品卡兑换码
	FaceValue int    `json:"face_value"` // 本次兑换金额，单位：分
	Balance   int    `json:"balance"`    // 兑换后可用余额，单位：分
}

// VerifyGiftCardsRequest 印刷完成后批量校验礼品卡码请求。
type VerifyGiftCardsRequest struct {
	CardCodesText string `json:"card_codes_text" binding:"required"` // 运营复制粘贴的一批礼品卡码
}

// InvalidGiftCard 校验失败的礼品卡码。
type InvalidGiftCard struct {
	CardCode string `json:"card_code"` // 礼品卡兑换码
	Reason   string `json:"reason"`    // 失败原因
}

// VerifyGiftCardsResponse 印刷卡码校验响应。
type VerifyGiftCardsResponse struct {
	VerifiedCount int               `json:"verified_count"` // 校验通过并更新状态的数量
	InvalidCards  []InvalidGiftCard `json:"invalid_cards"`  // 校验失败的卡码列表
}
