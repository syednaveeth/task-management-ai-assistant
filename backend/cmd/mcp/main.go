package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syed/task-assistant/backend/internal/config"
	"github.com/syed/task-assistant/backend/internal/mcp"
	"github.com/syed/task-assistant/backend/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	if err := pool.Ping(pingCtx); err != nil {
		cancel()
		log.Fatalf("ping database: %v", err)
	}
	cancel()

	repo := repository.NewPostgresTaskRepository(pool)
	server := mcp.NewServer(repo)
	if err := server.ServeStdio(ctx, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp stdio server error: %v", err)
	}
}
