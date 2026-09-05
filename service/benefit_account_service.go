package service

import (
	"context"
	"database/sql"
	"errors"

	"card-service/model"
	"card-service/repo"
)

// GetMyBenefitAccount 查询合作方用户自己的额度账户。
func GetMyBenefitAccount(ctx context.Context, partnerID int64, partnerUserID int64) (*model.BenefitAccountResponse, error) {
	// 身份信息必须来自 JWT，不能由前端传入。
	if partnerID <= 0 || partnerUserID <= 0 {
		return nil, errors.New("用户身份错误")
	}

	account, err := repo.GetBenefitAccountByPartnerUserID(ctx, partnerID, partnerUserID)
	if err != nil {
		// 没有兑换过礼品卡时，额度账户可能还不存在，按0余额返回。
		if errors.Is(err, sql.ErrNoRows) {
			return &model.BenefitAccountResponse{
				AccountID:        0,
				PartnerID:        partnerID,
				PartnerUserID:    partnerUserID,
				Balance:          0,
				FrozenBalance:    0,
				AvailableBalance: 0,
				Status:           model.BenefitAccountStatusNormal,
			}, nil
		}
		return nil, err
	}
	if account.Status != model.BenefitAccountStatusNormal {
		return nil, errors.New("额度账户不可用")
	}

	// 可用余额 = 账户余额 - 冻结余额。
	availableBalance := account.Balance - account.FrozenBalance
	// 防止异常数据导致可用余额显示为负数。
	if availableBalance < 0 {
		availableBalance = 0
	}

	return &model.BenefitAccountResponse{
		AccountID:        account.AccountID,
		PartnerID:        account.PartnerID,
		PartnerUserID:    account.PartnerUserID,
		Balance:          account.Balance,
		FrozenBalance:    account.FrozenBalance,
		AvailableBalance: availableBalance,
		Status:           account.Status,
	}, nil
}
