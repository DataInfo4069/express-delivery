package main

import (
	"flag"
	"log"
	"net"
	_ "srv-coupon/global"
	"srv-coupon/handler/service"
	"srv-coupon/proto/coupon_proto"

	"google.golang.org/grpc"
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", "127.0.0.1:50053")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	coupon_proto.RegisterCouponProtoServer(s, &service.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
