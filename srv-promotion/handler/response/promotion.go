package response

import "time"

type PromotionList struct {
	Title         string    `json:"title"`
	PromotionType int8      `json:"promotion_type"`
	SendType      int8      `json:"send_type"`
	StartTime     time.Time `json:"start_time"`
	EndTime       time.Time `json:"end_time"`
}
