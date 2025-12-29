package main

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"

	rpcservice "grpcTest/hello-server/proto/hello_grpc"
)

type Server struct {
	rpcservice.UnimplementedHelloServiceServer
}

func (s *Server) SayHello(ctx context.Context, req *rpcservice.HelloRequest) (*rpcservice.HelloResponse, error) {
	return &rpcservice.HelloResponse{Message: "Hello " + req.Name}, nil
}

func main() {
	listen, _ := net.Listen("tcp", "127.0.0.1:8080")

	grpcServer := grpc.NewServer()
	rpcservice.RegisterHelloServiceServer(grpcServer, &Server{})

	err := grpcServer.Serve(listen)
	if err != nil {
		fmt.Println("grpc server start fail")
	}
}
