package main

import (
	"grpc-task-service/internal/server"
	"grpc-task-service/internal/storage"
	"grpc-task-service/pkg/pb"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Printf("Failed to listen: %v", err)
	}

	log.Println("gRPC server starting on :50051")

	grpcServer := grpc.NewServer()

	memoryStorage := storage.NewMemoryStorage()
	taskServer := server.NewTaskServer(memoryStorage)

	pb.RegisterTaskServiceServer(grpcServer, taskServer)

	log.Println("✅ Server is ready to accept connections")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
