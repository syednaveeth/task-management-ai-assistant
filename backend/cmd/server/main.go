package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syed/task-assistant/backend/internal/ai"
	"github.com/syed/task-assistant/backend/internal/config"
	"github.com/syed/task-assistant/backend/internal/handler"
	"github.com/syed/task-assistant/backend/internal/repository"
	"github.com/syed/task-assistant/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to create PostgreSQL pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	if err := pool.Ping(pingCtx); err != nil {
		cancel()
		logger.Error("failed to connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	cancel()

	aiHTTPClient := &http.Client{Timeout: cfg.AI.Timeout}
	aiProvider, aiFallbacks, err := ai.NewProviderChain(cfg.AI, aiHTTPClient, logger)
	if err != nil {
		logger.Error("failed to initialize AI provider", "error", err)
		os.Exit(1)
	}
	fallbackNames := make([]string, 0, len(aiFallbacks))
	for _, fb := range aiFallbacks {
		fallbackNames = append(fallbackNames, fb.Name())
	}

	taskRepo := repository.NewPostgresTaskRepository(pool)
	userRepo := repository.NewPostgresUserRepository(pool)
	taskService := service.NewTaskService(taskRepo)
	userService := service.NewUserService(userRepo)
	aiService := service.NewAIServiceWithFallbacks(aiProvider, aiFallbacks, taskRepo, logger, cfg.AI.Timeout)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "ok"
		healthCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(healthCtx); err != nil {
			dbStatus = "unreachable"
		}
		aiStatus := "configured"
		if !ai.IsConfigured(aiProvider) && len(aiFallbacks) == 0 {
			aiStatus = "fallback_only"
		}
		handler.WriteJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"database":     dbStatus,
			"ai_provider":  aiProvider.Name(),
			"ai_fallbacks": fallbackNames,
			"ai_status":    aiStatus,
		})
	})

	taskHandler := handler.NewTaskHandler(taskService, logger)
	taskHandler.RegisterRoutes(mux)

	userHandler := handler.NewUserHandler(userService, logger)
	userHandler.RegisterRoutes(mux)

	aiHandler := handler.NewAIHandler(aiService, logger)
	aiHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           handler.WithMiddleware(mux, cfg.CORSAllowedOrigin, logger),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server listening", "port", cfg.ServerPort, "ai_provider", aiProvider.Name(), "ai_fallbacks", fallbackNames)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down server")
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}
