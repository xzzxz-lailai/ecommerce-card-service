package handler

import (
	"net/http"
	"strconv"

	"card-service/pkg"
	"card-service/service"

	"github.com/gin-gonic/gin"
)

// GenerateGiftCards 为已审批通过的批次生成礼品卡码。
func GenerateGiftCards(c *gin.Context) {
	batchID, err := strconv.ParseInt(c.Param("batch_id"), 10, 64)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "批次ID错误")
		return
	}

	userIDValue, exists := c.Get("userID")
	userID, ok := userIDValue.(int64)
	if !exists || !ok {
		pkg.Error(c, http.StatusBadRequest, "用户身份错误")
		return
	}

	resp, err := service.GenerateGiftCards(c.Request.Context(), batchID, userID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "礼品卡生成成功", resp)
}

// ListGiftCardsByBatchID 查询某个批次下的礼品卡码。
func ListGiftCardsByBatchID(c *gin.Context) {
	batchID, err := strconv.ParseInt(c.Param("batch_id"), 10, 64)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "批次ID错误")
		return
	}

	page, err := strconv.Atoi(c.DefaultQuery("page", "1")) // 读取页码，未传时默认第1页。
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "页码错误")
		return
	}

	resp, err := service.ListGiftCardsByBatchID(c.Request.Context(), batchID, page)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "查询成功", resp)
}
