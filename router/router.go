package router

import (
	"card-service/handler"
	"card-service/middleware"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		admin := api.Group("/admin")
		{
			// 公司运营账号创建礼品卡批次申请。
			admin.POST("/gift-card/batches", middleware.RequireOperator(), handler.CreateGiftCardBatch)
			// 公司内部账号分页查询礼品卡批次列表。
			admin.GET("/gift-card/batches", middleware.RequireUser(), handler.ListGiftCardBatches)
			// 老板审批礼品卡批次。
			admin.PUT("/gift-card/batches/:batch_id/approve", middleware.RequireAdmin(), handler.ApproveGiftCardBatch)
			// 运营为已审批通过的批次生成礼品卡码。
			admin.POST("/gift-card/batches/:batch_id/generate-cards", middleware.RequireOperator(), handler.GenerateGiftCards)
			// 公司内部账号分页查询某个批次下的礼品卡码。
			admin.GET("/gift-card/batches/:batch_id/cards", middleware.RequireUser(), handler.ListGiftCardsByBatchID)
			// 公司内部账号按卡码查询礼品卡状态详情。
			admin.GET("/gift-cards/detail", middleware.RequireUser(), handler.GetGiftCardDetail)
			// 运营导出某个批次下的礼品卡码 Excel 文件。
			admin.GET("/gift-card/batches/:batch_id/cards/export", middleware.RequireOperator(), handler.ExportGiftCards)
			// 运营校验印刷完成后的礼品卡码。
			admin.POST("/gift-card/batches/:batch_id/cards/verify", middleware.RequireOperator(), handler.VerifyGiftCards)
		}

		partner := api.Group("/partner", middleware.RequirePartnerUser())
		{
			// 合作方用户查询自己的当前额度。
			partner.GET("/benefit/account", handler.GetMyBenefitAccount)
			// 合作方用户兑换礼品卡。
			partner.POST("/gift-cards/redeem", handler.RedeemGiftCard)
		}
	}

	return r
}
