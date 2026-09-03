package handler

import (
	"net/http"
	"strconv"

	"card-service/model"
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

// GetGiftCardDetail 后台按卡码查询礼品卡状态详情。
func GetGiftCardDetail(c *gin.Context) {
	// card_code 来自后台搜索框，运营或客服可直接输入卡码查询。
	cardCode := c.Query("card_code")

	resp, err := service.GetGiftCardDetail(c.Request.Context(), cardCode)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "查询成功", resp)
}

// ExportGiftCards 导出某个批次下的礼品卡码 Excel 文件。
func ExportGiftCards(c *gin.Context) {
	batchID, err := strconv.ParseInt(c.Param("batch_id"), 10, 64)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "批次ID错误")
		return
	}

	fileName, fileBytes, err := service.ExportGiftCards(c.Request.Context(), batchID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="`+fileName+`"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", fileBytes)
}

// VerifyGiftCards 校验印刷完成后的礼品卡码。
func VerifyGiftCards(c *gin.Context) {
	// batch_id 来自前端点击某个批次后的 URL 参数。
	batchID, err := strconv.ParseInt(c.Param("batch_id"), 10, 64)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, "批次ID错误")
		return
	}

	var req model.VerifyGiftCardsRequest
	// 接收运营复制粘贴的卡码文本
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Error(c, http.StatusBadRequest, "参数错误")
		return
	}

	// 具体校验规则和数据库更新交给 service 层处理。
	resp, err := service.VerifyGiftCards(c.Request.Context(), batchID, &req)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	// 有错误卡码时，也要把错误列表返回给前端展示给运营。
	if len(resp.InvalidCards) > 0 {
		pkg.ErrorWithData(c, http.StatusBadRequest, "礼品卡码校验失败", resp)
		return
	}

	pkg.Success(c, "礼品卡码校验成功", resp)
}

// RedeemGiftCard 合作方用户兑换礼品卡。
func RedeemGiftCard(c *gin.Context) {
	var req model.RedeemGiftCardRequest

	// 接收参数。
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Error(c, http.StatusBadRequest, "参数错误")
		return
	}

	partnerID := c.GetInt64("partnerID")
	partnerUserID := c.GetInt64("partnerUserID")
	resp, err := service.RedeemGiftCard(c.Request.Context(), &req, partnerID, partnerUserID)
	if err != nil {
		pkg.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pkg.Success(c, "礼品卡兑换成功", resp)
}
