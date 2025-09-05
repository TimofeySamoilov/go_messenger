package main

import (
	"bufio"
	"context"
	"log"
	pb "messenger/gen"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Устанавливаем соединение с сервером
	conn, err := grpc.NewClient(
		"localhost:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("(!)Connection failed: %v", err)
	}
	log.Printf("___ Client successfully started ___")

	defer conn.Close()

	// Создаем клиент
	client := pb.NewMessengerServiceClient(conn)

	for {
		scanner := bufio.NewScanner(os.Stdin)
		scanner.Scan()
		content := scanner.Text()
		// Отправляем сообщение
		if content == "" {
			continue
		}
		message := &pb.TextMessage{
			Content: content,
			IdFrom:  1,
			IdTo:    2,
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		response, err := client.SendMessage(ctx, message)
		if err != nil {
			log.Printf("(!)Error with sending message: %v", err)
		}

		log.Printf("Message delivered: %v", response.Delivered)
		cancel()
	}

}
