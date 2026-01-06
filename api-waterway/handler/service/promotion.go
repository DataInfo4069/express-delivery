package service

import (
	"api-waterway/global"
	"api-waterway/handler/request"
	"api-waterway/proto/promotion_proto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PromotionCreate(c *gin.Context) {
	var json request.PromotionCreateForm

	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "验证失败",
		})
		return
	}

	create, err := global.PromotionClient.PromotionCreate(c, &promotion_proto.PromotionCreateReq{
		Title:         json.Title,
		PromotionType: int32(json.PromotionType),
		SendType:      int32(json.SendType),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "创建失败",
			"data":    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"massage": "创建成功",
		"data":    create,
	})
}

func PromotionListPage(c *gin.Context) {
	var json request.PromotionListPageForm

	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "验证失败",
		})
		return
	}

	page, err := global.PromotionClient.PromotionListPage(c, &promotion_proto.PromotionListPageReq{
		Page:     json.Page,
		PageSize: json.PageSize,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"massage": "获取失败",
			"data":    err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"massage": "获取成功",
		"data":    page,
	})
}
