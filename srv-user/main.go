package main

import (
	"flag"
	"google.golang.org/grpc"
	"log"
	"net"
	_ "srv-user/global"
	"srv-user/handler/service"
	"srv-user/proto/user_proto"
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", "127.0.0.1:50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	user_proto.RegisterUserProtoServer(s, &service.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
