package service

import (
	"context"
	"srv-shipping_order/handler/model"
	"srv-shipping_order/pkg/md5"
	"srv-shipping_order/proto/shipping_order_proto"
)

type Server struct {
	shipping_order_proto.UnimplementedShippingOrderProtoServer
}

func (s *Server) CouponCreate(_ context.Context, in *shipping_order_proto.ShippingOrderCreateReq) (*shipping_order_proto.ShippingOrderCreateResp, error) {
	var shippingOrder model.ShippingOrder

	shippingOrder = model.ShippingOrder{
		OrderUid:        md5.Md5(in.OrderUid),
		CreateUserId:    in.CreateUserId,
		SendUserId:      in.SendUserId,
		StartingAddress: in.StartingAddress,
		EndAddress:      in.EndAddress,
	}

	err := shippingOrder.ShippingOrderCreate()
	if err != nil {
		return nil, err
	}

	return &shipping_order_proto.ShippingOrderCreateResp{ShippingOrderId: int32(shippingOrder.Id)}, nil
}
