package service

import (
	"context"
	"srv-coupon/handler/model"
	"srv-coupon/proto/coupon_proto"
)

type Server struct {
	coupon_proto.UnimplementedCouponProtoServer
}

func (s *Server) CouponCreate(_ context.Context, in *coupon_proto.CouponCreateReq) (*coupon_proto.CouponCreateResp, error) {
	var coupon model.Coupon

	coupon = model.Coupon{
		Title:      in.Title,
		Info:       in.Info,
		CouponType: int8(in.CouponType),
	}

	err := coupon.CouponCreate()
	if err != nil {
		return nil, err
	}
	return &coupon_proto.CouponCreateResp{CouponId: int32(coupon.Id)}, nil
}
