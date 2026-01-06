package global

import (
	"api-waterway/proto/coupon_proto"
	"api-waterway/proto/promotion_proto"
	"api-waterway/proto/shipping_order_proto"
	"api-waterway/proto/user_proto"
	"flag"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitUserProtoClient() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	UserProtoClient = user_proto.NewUserProtoClient(conn)
}

func InitPromotionClient() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	PromotionClient = promotion_proto.NewPromotionProtoClient(conn)
}

func InitCouponClient() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	CouponClient = coupon_proto.NewCouponProtoClient(conn)
}

func InitShippingOrderClient() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:50054", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	ShippingOrderClient = shipping_order_proto.NewShippingOrderProtoClient(conn)
}
