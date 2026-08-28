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
		}
	}

	return r
}
