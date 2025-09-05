package main

import (
	"context"
	"log"
	pb "messenger/gen"
	db "messenger/server/database"
	"net"
	"sync"

	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedMessengerServiceServer
	messageStore *db.MessageStore
	mu           sync.Mutex
}

func NewServer(connectionString string) (*Server, error) {
	store, err := db.NewMessageStore(connectionString)
	if err != nil {
		return nil, err
	}

	return &Server{messageStore: store}, nil
}

func (s *Server) SendMessage(ctx context.Context, req *pb.TextMessage) (*pb.SendMessageResponse, error) {
	log.Printf("Receiver message from %d to %d: %s", req.IdFrom, req.IdTo, req.Content)
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.messageStore.AddMessage(ctx, req.Content, req.IdFrom, req.IdTo)
	if err != nil {
		log.Fatalln("Failed to save to database")
	} else {
		log.Printf("Message saved to database")
	}
	return &pb.SendMessageResponse{Delivered: true}, nil
}

func (s *Server) GetHistory(ctx context.Context, req *pb.TextMessage) (*pb.TextMessage, error) {
	return &pb.TextMessage{}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalln("Error with listening on port 9090", err)
	}
	grpcServer := grpc.NewServer()
	server, err := NewServer("postgresql://postgres:0000@localhost:5432/postgres?sslmode=disable") // default postgres connection
	if err != nil {
		log.Fatalln("Failed database connection", err)
	} else {
		log.Printf("___ Successfully connected to postgres ___")
	}
	pb.RegisterMessengerServiceServer(grpcServer, server)
	log.Printf("___ Server is running on port %s ___", lis.Addr().String())

	// Запускаем сервер
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Error: %v", err)
	}
}
