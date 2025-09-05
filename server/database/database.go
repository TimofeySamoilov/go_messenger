package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Message struct {
	ID        int64
	Content   string
	FromUser  int32
	ToUser    int32
	CreatedAt time.Time
	Delivered bool
}

type MessageStore struct {
	db *pgxpool.Pool
}

func NewMessageStore(connString string) (*MessageStore, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parse config error: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.HealthCheckPeriod = time.Minute
	config.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("connection error: %w", err)
	}

	// Проверяем соединение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping error: %w", err)
	}

	return &MessageStore{db: pool}, nil
}

func (s *MessageStore) Close() {
	s.db.Close()
}

func (s *MessageStore) AddMessage(ctx context.Context, content string, fromUser, toUser uint32) (int64, error) {
	query := `INSERT INTO messages (content, from_user, to_user) 
              VALUES ($1, $2, $3) RETURNING id`

	var id int64
	err := s.db.QueryRow(ctx, query, content, fromUser, toUser).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert message error: %w", err)
	}

	return id, nil
}
