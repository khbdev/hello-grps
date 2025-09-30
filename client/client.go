package main

import (
	"context"
	"fmt"
	"log"
	"time"

    pb "hell-grps/hell-grps/hello"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatal("Connection error:", err)
	}
	defer conn.Close()

	client := pb.NewHelloServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "Azizbek"})
	if err != nil {
		log.Fatal("Request error:", err)
	}

	fmt.Println("Server javobi:", resp.Message)
}
