package main

import (
	"context"
	"log"

	"github.com/vilasbtw/gRPC-test/pb"
	"google.golang.org/grpc"
)

func main() {
	connection, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	
	// Close the connection automatically when main function ends
	defer connection.Close()

	client := pb.NewHelloServiceClient(connection)
	
	request := &pb.HelloRequest{ 
		Name: "Vilas",
	}
	
	res, err := client.Hello(context.Background(), request)
	if err != nil {
		log.Fatalf("Error while calling Hello RPC: %v", err)
	}

	log.Printf("Response: %v", res.Msg)
}