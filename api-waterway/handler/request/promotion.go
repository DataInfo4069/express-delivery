package request

import "time"

type PromotionCreateForm struct {
	Title         string    `json:"title" binding:"required"`
	PromotionType int8      `json:"promotion_type" binding:"required"`
	SendType      int8      `json:"send_type" binding:"required"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
}
type PromotionListPageForm struct {
	Page     int32 `json:"page" binding:"required"`
	PageSize int32 `json:"page_size" binding:"required"`
}
