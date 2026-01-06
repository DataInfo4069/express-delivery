package global

import (
	"api-waterway/proto/coupon_proto"
	"api-waterway/proto/promotion_proto"
	"api-waterway/proto/shipping_order_proto"
	"api-waterway/proto/user_proto"
)

var (
	UserProtoClient     user_proto.UserProtoClient
	PromotionClient     promotion_proto.PromotionProtoClient
	CouponClient        coupon_proto.CouponProtoClient
	ShippingOrderClient shipping_order_proto.ShippingOrderProtoClient
)
