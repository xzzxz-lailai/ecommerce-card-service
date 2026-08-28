package handler

import (
	"net/http"
	"strconv"

	"card-service/model"
	"card-service/pkg"
	"card-service/service"

	"github.com/gin-gonic/gin"
)

// CreateGiftCardBatch 创建礼品卡批次申请。
func CreateGiftCardBatch(c *gin.Context) {
	var req model.CreateGiftCardBatchRequest

	// 接收参数。
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Error(c, http.StatusBadRequest, "参数错误")
		return
	}

	userID := c.GetInt64("userID")
	resp, err := service.CreateGiftCardBatch(c.Request.Context(), &req, userID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "礼品卡批次创建成功，等待审批", resp)
}

// ApproveGiftCardBatch 审批礼品卡批次。
func ApproveGiftCardBatch(c *gin.Context) {
	batchID, err := strconv.ParseInt(c.Param("batch_id"), 10, 64)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "批次ID错误")
		return
	}

	var req model.ApproveGiftCardBatchRequest
	// 接收参数。
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Error(c, http.StatusBadRequest, "参数错误")
		return
	}

	userID := c.GetInt64("userID")
	resp, err := service.ApproveGiftCardBatch(c.Request.Context(), batchID, &req, userID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "礼品卡批次审批成功", resp)
}

// ListGiftCardBatches 查询礼品卡批次列表。
func ListGiftCardBatches(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1")) // 读取页码，未传时默认第1页。
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "页码错误")
		return
	}

	resp, err := service.ListGiftCardBatches(c.Request.Context(), page)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "查询成功", resp)
}
