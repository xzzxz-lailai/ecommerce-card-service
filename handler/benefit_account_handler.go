package handler

import (
	"net/http"

	"card-service/pkg"
	"card-service/service"

	"github.com/gin-gonic/gin"
)

// GetMyBenefitAccount 合作方用户查询自己的当前额度。
func GetMyBenefitAccount(c *gin.Context) {
	// partnerID 和 partnerUserID 由 RequirePartnerUser 中间件从 JWT 写入。
	partnerID := c.GetInt64("partnerID")
	partnerUserID := c.GetInt64("partnerUserID")

	resp, err := service.GetMyBenefitAccount(c.Request.Context(), partnerID, partnerUserID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "查询成功", resp)
}
