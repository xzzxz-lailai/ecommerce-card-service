package service

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"card-service/global"
	"card-service/model"
	"card-service/repo"

	"github.com/xuri/excelize/v2"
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
	if batch.ExpireAt == nil {
		return nil, errors.New("批次过期时间不能为空")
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
			ExpiredAt:   batch.ExpireAt, // 每张礼品卡继承批次的统一过期时间。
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

// GetGiftCardDetail 后台按卡码查询礼品卡状态详情。
func GetGiftCardDetail(ctx context.Context, cardCode string) (*model.GiftCardDetail, error) {
	// 去掉前后空格并转大写，避免客服复制或输入时格式不一致。
	cardCode = strings.ToUpper(strings.TrimSpace(cardCode))
	if cardCode == "" {
		return nil, errors.New("礼品卡兑换码不能为空")
	}

	// 按卡码查询礼品卡详情，并顺便查出所属批次号。
	card, err := repo.GetGiftCardDetailByCode(ctx, cardCode)
	if err != nil {
		// 没有查到数据时，返回明确的业务提示。
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("礼品卡不存在")
		}
		return nil, err
	}

	// 给前端补充中文状态，页面可以直接展示。
	card.StatusText = giftCardStatusText(card.Status)
	card.PrintStatusText = giftCardPrintStatusText(card.PrintStatus)

	return card, nil
}

// ExportGiftCards 导出指定批次下的礼品卡码 Excel 文件。
func ExportGiftCards(ctx context.Context, batchID int64) (string, []byte, error) {
	if batchID <= 0 {
		return "", nil, errors.New("批次ID不能为空")
	}
	// 查询批次，确认批次存在并且已经审批通过。
	batch, err := repo.GetGiftCardBatchByID(ctx, batchID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, errors.New("批次不存在")
		}
		return "", nil, err
	}
	if batch.ApprovalStatus != model.ApprovalStatusApproved {
		return "", nil, errors.New("只有审批通过的批次才能导出礼品卡")
	}
	if batch.GenerateStatus != 1 {
		return "", nil, errors.New("请先生成礼品卡码")
	}

	// 查询这个批次下可以导出的礼品卡码。
	cards, err := repo.ListGiftCardsForExport(ctx, batchID)
	if err != nil {
		return "", nil, err
	}
	if len(cards) == 0 {
		return "", nil, errors.New("当前批次没有可导出的礼品卡")
	}
	// 把礼品卡码生成 Excel 文件内容。
	fileBytes, err := buildGiftCardsExcel(batch.BatchNo, cards)
	if err != nil {
		return "", nil, err
	}

	// 导出成功后，同步更新批次和礼品卡码的制卡状态。(同步更新批次表和礼品卡码表print_status字段)
	tx, err := global.DB.BeginTxx(ctx, nil)
	if err != nil {
		return "", nil, err
	}
	defer tx.Rollback()

	if err := repo.MarkGiftCardBatchExported(ctx, tx, batchID); err != nil {
		return "", nil, err
	}
	if err := repo.MarkGiftCardsExportedByBatchID(ctx, tx, batchID); err != nil {
		return "", nil, err
	}
	if err := tx.Commit(); err != nil {
		return "", nil, err
	}

	return fmt.Sprintf("%s.xlsx", batch.BatchNo), fileBytes, nil
}

// VerifyGiftCards 校验印刷完成后粘贴回来的礼品卡码。
func VerifyGiftCards(ctx context.Context, batchID int64, req *model.VerifyGiftCardsRequest) (*model.VerifyGiftCardsResponse, error) {
	// URL 中必须带有效批次ID，后续用它限定只能校验当前批次的卡码。
	if batchID <= 0 {
		return nil, errors.New("批次ID不能为空")
	}

	// 查询批次，确认当前批次已经进入待校验阶段。
	batch, err := repo.GetGiftCardBatchByID(ctx, batchID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("批次不存在")
		}
		return nil, err
	}
	if batch.ApprovalStatus != model.ApprovalStatusApproved {
		return nil, errors.New("只有审批通过的批次才能校验礼品卡")
	}
	if batch.GenerateStatus != 1 {
		return nil, errors.New("请先生成礼品卡码")
	}
	if batch.PrintStatus == model.PrintStatusNotExported {
		return nil, errors.New("请先导出礼品卡码")
	}
	if batch.PrintStatus == model.PrintStatusVerified {
		return nil, errors.New("当前批次已校验完成")
	}
	if batch.PrintStatus != model.PrintStatusExported {
		return nil, errors.New("批次制卡状态异常")
	}

	// 把运营粘贴的一段文本拆成卡码切片，并提前找出重复卡码。
	cardCodes, invalidCards := parseGiftCardCodes(req.CardCodesText)
	if len(cardCodes) == 0 {
		return nil, errors.New("礼品卡码不能为空")
	}
	// 重复卡码属于可展示的业务校验失败，返回给前端，不直接丢失详情。
	if len(invalidCards) > 0 {
		return &model.VerifyGiftCardsResponse{
			VerifiedCount: 0,
			InvalidCards:  invalidCards,
		}, nil
	}
	// 整批校验要求数量一致，避免印刷公司少印、多印或混入其他批次卡码。
	if len(cardCodes) != batch.TotalCount {
		return nil, fmt.Errorf("粘贴卡码数量和批次数量不一致，批次数量为%d", batch.TotalCount)
	}

	// 校验和更新必须在一个事务里，避免校验后立刻被其他请求兑换。
	tx, err := global.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 批量查询卡码并加行锁，防止校验过程中这些卡码被同时兑换或修改。
	cards, err := repo.ListGiftCardsByCodesForUpdate(ctx, tx, cardCodes)
	if err != nil {
		return nil, err
	}
	// 按运营粘贴的顺序逐个检查卡码状态，收集所有失败原因。
	invalidCards = append(invalidCards, validateGiftCards(batchID, cardCodes, cards)...)
	if len(invalidCards) > 0 {
		return &model.VerifyGiftCardsResponse{
			VerifiedCount: 0,
			InvalidCards:  invalidCards,
		}, nil
	}

	// 全部校验通过后，才把这批卡码标记为已校验完成。
	if err := repo.MarkGiftCardsVerifiedByCodes(ctx, tx, batchID, cardCodes); err != nil {
		return nil, err
	}
	// 卡码全部通过后，同步把批次也标记为已校验完成。
	if err := repo.MarkGiftCardBatchVerified(ctx, tx, batchID); err != nil {
		return nil, err
	}
	// 提交事务，卡码状态和批次状态一起生效。
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.VerifyGiftCardsResponse{
		VerifiedCount: len(cardCodes),
		InvalidCards:  []model.InvalidGiftCard{},
	}, nil
}

// parseGiftCardCodes 把复制粘贴的一段文本拆成去重后的卡码。
func parseGiftCardCodes(text string) ([]string, []model.InvalidGiftCard) {
	seen := make(map[string]struct{})
	cardCodes := make([]string, 0)
	invalidCards := make([]model.InvalidGiftCard, 0)

	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t' || r == ' ' || r == ',' || r == '，'
	})
	for _, part := range parts {
		cardCode := strings.ToUpper(strings.TrimSpace(part))
		if cardCode == "" {
			continue
		}
		if _, exists := seen[cardCode]; exists {
			invalidCards = append(invalidCards, model.InvalidGiftCard{
				CardCode: cardCode,
				Reason:   "礼品卡码重复",
			})
			continue
		}
		seen[cardCode] = struct{}{}
		cardCodes = append(cardCodes, cardCode)
	}

	return cardCodes, invalidCards
}

// validateGiftCards 校验卡码是否存在、属于当前批次、未兑换且处于待校验状态。
func validateGiftCards(batchID int64, cardCodes []string, cards []model.GiftCard) []model.InvalidGiftCard {
	cardMap := make(map[string]model.GiftCard, len(cards))
	for _, card := range cards {
		cardMap[card.CardCode] = card
	}

	invalidCards := make([]model.InvalidGiftCard, 0)
	now := time.Now()
	for _, cardCode := range cardCodes {
		card, exists := cardMap[cardCode]
		if !exists {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡码不存在"})
			continue
		}
		if card.BatchID != batchID {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡不属于当前批次"})
			continue
		}
		if card.Status == model.GiftCardStatusRedeemed {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡码已使用过"})
			continue
		}
		if card.Status == model.GiftCardStatusDisabled {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡已作废"})
			continue
		}
		if card.Status == model.GiftCardStatusExpired || (card.ExpiredAt != nil && !card.ExpiredAt.After(now)) {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡已过期"})
			continue
		}
		if card.Status != model.GiftCardStatusUnused {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡不可校验"})
			continue
		}
		if card.PrintStatus == model.PrintStatusNotExported {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡码未导出"})
			continue
		}
		if card.PrintStatus == model.PrintStatusVerified {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡码已校验"})
			continue
		}
		if card.PrintStatus != model.PrintStatusExported {
			invalidCards = append(invalidCards, model.InvalidGiftCard{CardCode: cardCode, Reason: "礼品卡制卡状态异常"})
		}
	}

	return invalidCards
}

// buildGiftCardsExcel 生成礼品卡码 Excel 内容。
func buildGiftCardsExcel(batchNo string, cards []model.GiftCardExportItem) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := batchNo
	f.SetSheetName("Sheet1", sheet)

	headers := []string{"card_code", "face_value", "expire_at"}
	for i, header := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return nil, err
		}
	}

	for i, card := range cards {
		row := i + 2
		expireAt := ""
		if card.ExpiredAt != nil {
			expireAt = card.ExpiredAt.Format("2006-01-02 15:04:05")
		}

		values := []interface{}{card.CardCode, card.FaceValue, expireAt}
		for col, value := range values {
			cell, err := excelize.CoordinatesToCellName(col+1, row)
			if err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cell, value); err != nil {
				return nil, err
			}
		}
	}

	for col, width := range map[string]float64{"A": 24, "B": 12, "C": 20} {
		if err := f.SetColWidth(sheet, col, col, width); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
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

// giftCardStatusText 返回礼品卡状态中文说明。
func giftCardStatusText(status int8) string {
	switch status {
	case model.GiftCardStatusUnused:
		return "未兑换"
	case model.GiftCardStatusRedeemed:
		return "已兑换"
	case model.GiftCardStatusDisabled:
		return "已作废"
	case model.GiftCardStatusExpired:
		return "已过期"
	default:
		return "未知状态"
	}
}

// giftCardPrintStatusText 返回礼品卡制卡状态中文说明。
func giftCardPrintStatusText(printStatus int8) string {
	switch printStatus {
	case model.PrintStatusNotExported:
		return "未导出"
	case model.PrintStatusExported:
		return "已导出待校验"
	case model.PrintStatusVerified:
		return "已校验完成"
	default:
		return "未知状态"
	}
}

// RedeemGiftCard 合作方用户兑换礼品卡。
func RedeemGiftCard(ctx context.Context, req *model.RedeemGiftCardRequest, partnerID int64, partnerUserID int64) (*model.RedeemGiftCardResponse, error) {
	// 合作方用户身份从 JWT 中间件里取得，不能由前端自己传。
	if partnerID <= 0 || partnerUserID <= 0 {
		return nil, errors.New("用户身份错误")
	}

	// 去掉兑换码前后空格，避免用户复制时带空格导致兑换失败。
	cardCode := strings.TrimSpace(req.CardCode)
	if cardCode == "" {
		return nil, errors.New("礼品卡兑换码不能为空")
	}

	// 兑换涉及卡状态、用户余额和流水，必须放在同一个事务里。
	tx, err := global.DB.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 查询礼品卡并加锁，防止同一张卡被两个请求同时兑换。
	card, err := repo.GetGiftCardByCodeForUpdate(ctx, tx, cardCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("礼品卡不存在")
		}
		return nil, err
	}
	// 礼品卡只能被同一个合作方下的用户兑换。
	if card.PartnerID != partnerID {
		return nil, errors.New("礼品卡不属于当前合作方")
	}
	// 根据礼品卡状态返回更明确的失败原因。
	switch card.Status {
	case model.GiftCardStatusUnused:
	case model.GiftCardStatusRedeemed:
		return nil, errors.New("礼品卡码已使用过")
	case model.GiftCardStatusDisabled:
		return nil, errors.New("礼品卡已作废")
	case model.GiftCardStatusExpired:
		return nil, errors.New("礼品卡已过期")
	default:
		return nil, errors.New("礼品卡不可兑换")
	}
	// 实体卡必须完成印刷校验后，才允许合作方用户兑换。
	if card.PrintStatus != model.PrintStatusVerified {
		return nil, errors.New("礼品卡暂未激活")
	}
	// ExpiredAt 不为空时才校验过期时间；After(now) 表示过期时间还在未来。
	if card.ExpiredAt != nil && !card.ExpiredAt.After(time.Now()) {
		return nil, errors.New("礼品卡已过期")
	}

	// 锁定用户额度账户，防止多个充值/消费请求同时改余额。
	account, err := repo.GetBenefitAccountForUpdate(ctx, tx, partnerID, partnerUserID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		// 第一次兑换时没有额度账户，就自动创建一个正常账户。
		account = &model.BenefitAccount{
			PartnerID:     partnerID,
			PartnerUserID: partnerUserID,
			Balance:       0,
			FrozenBalance: 0,
			Status:        model.BenefitAccountStatusNormal,
		}
		if err := repo.CreateBenefitAccount(ctx, tx, account); err != nil {
			return nil, err
		}
	}
	// 禁用账户不能继续入账。
	if account.Status != model.BenefitAccountStatusNormal {
		return nil, errors.New("额度账户不可用")
	}

	// 计算兑换前后余额，并把礼品卡面额加到账户余额里。
	balanceBefore := account.Balance
	balanceAfter := balanceBefore + card.FaceValue
	if err := repo.AddBenefitAccountBalance(ctx, tx, account.AccountID, card.FaceValue); err != nil {
		return nil, err
	}

	// 写额度流水，后续查账可以知道这笔余额来自哪张礼品卡。
	remark := "礼品卡兑换"
	transactionNo, err := generateTransactionNo()
	if err != nil {
		return nil, err
	}
	transaction := &model.BenefitTransaction{
		TransactionNo: transactionNo,
		AccountID:     account.AccountID,
		PartnerID:     partnerID,
		PartnerUserID: partnerUserID,
		ChangeType:    model.BenefitChangeTypeRedeemCard,
		ChangeAmount:  card.FaceValue,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		RelatedCardID: &card.CardID,
		Remark:        &remark,
	}
	if err := repo.CreateBenefitTransaction(ctx, tx, transaction); err != nil {
		return nil, err
	}

	// 最后标记礼品卡已兑换，记录兑换人。
	if err := repo.MarkGiftCardRedeemed(ctx, tx, card.CardID, partnerUserID); err != nil {
		return nil, err
	}

	// 提交事务后，卡状态、余额、流水才一起生效。
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &model.RedeemGiftCardResponse{
		CardID:    card.CardID,
		CardCode:  card.CardCode,
		FaceValue: card.FaceValue,
		Balance:   balanceAfter,
	}, nil
}

// generateTransactionNo 生成额度流水号。
func generateTransactionNo() (string, error) {
	code, err := randomString(8)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("BT%s-%s", time.Now().Format("20060102"), code), nil
}
