package main

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	rpcservice "grpcTest/hello-client/proto/hello_grpc"
)

func main() {
	address := "127.0.0.1:8080"

	// 连接到server
	// grpc.WithTransportCredentials(insecure.NewCredentials()) 无加密传输
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println("grpc client connect fail")
	}
	defer func() {
		err = conn.Close()
		if err != nil {
			fmt.Println("grpc client close fail")
		}
	}()

	// 创建client
	client := rpcservice.NewHelloServiceClient(conn)

	// 调用接口
	resp, err := client.SayHello(context.Background(), &rpcservice.HelloRequest{Name: "mjl"})
	if err != nil {
		log.Fatal(err)
	}

	// 获取具体返回值
	message := resp.GetMessage()
	fmt.Printf("resp: %s\n", message)
}
