package router

import (
	"api-waterway/handler/service"

	"github.com/gin-gonic/gin"
)

func Router(r *gin.Engine) {
	user := r.Group("/user")
	{
		user.POST("create", service.UserCreate)
	}
	promotion := r.Group("/promotion")
	{
		promotion.POST("create", service.PromotionCreate)
		promotion.GET("list/page", service.PromotionListPage)
	}
	coupon := r.Group("/coupon")
	{
		coupon.POST("create", service.CouponCreate)
	}
}
