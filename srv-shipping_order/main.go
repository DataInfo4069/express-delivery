package main

import (
	"flag"
	"log"
	"net"
	_ "srv-shipping_order/global"
	"srv-shipping_order/handler/service"
	"srv-shipping_order/proto/shipping_order_proto"

	"google.golang.org/grpc"
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", "127.0.0.1:50054")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	shipping_order_proto.RegisterShippingOrderProtoServer(s, &service.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
