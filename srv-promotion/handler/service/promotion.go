package service

import (
	"context"
	"encoding/json"
	"srv-promotion/global"
	"srv-promotion/handler/model"
	"srv-promotion/proto/promotion_proto"
	"time"
)

type Server struct {
	promotion_proto.UnimplementedPromotionProtoServer
}

func (s *Server) PromotionCreate(_ context.Context, in *promotion_proto.PromotionCreateReq) (*promotion_proto.PromotionCreateResp, error) {
	var promotion model.Promotion
	promotion = model.Promotion{
		Title:         in.Title,
		PromotionType: int8(in.PromotionType),
		SendType:      int8(in.SendType),
	}

	err := promotion.PromotionCreate()
	if err != nil {
		return nil, err
	}
	return &promotion_proto.PromotionCreateResp{PromotionId: int32(promotion.Id)}, nil
}

func (s *Server) PromotionListPage(_ context.Context, in *promotion_proto.PromotionListPageReq) (*promotion_proto.PromotionListPageResp, error) {
	var promotion model.Promotion

	page, err := promotion.PromotionListPage(int(in.Page), int(in.PageSize))
	if err != nil {
		return nil, err
	}

	marshal, err := json.Marshal(&page)
	if err != nil {
		return nil, err
	}

	global.RDB.Set(context.Background(), "list", marshal, time.Hour*24)

	return &promotion_proto.PromotionListPageResp{List: page}, nil
}
