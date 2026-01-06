package main

import (
	"flag"
	"log"
	"net"
	_ "srv-promotion/global"
	"srv-promotion/handler/service"
	"srv-promotion/proto/promotion_proto"

	"google.golang.org/grpc"
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", "127.0.0.1:50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	promotion_proto.RegisterPromotionProtoServer(s, &service.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
