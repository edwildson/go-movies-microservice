package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/grpcclient"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/httpapi"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/application"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := loadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("gateway stopped with error", "error", err)
		os.Exit(1)
	}
}

type config struct {
	HTTPAddr       string
	MoviesGRPCAddr string
}

func loadConfig() config {
	return config{
		HTTPAddr:       envOr("GATEWAY_HTTP_ADDR", ":8080"),
		MoviesGRPCAddr: envOr("MOVIES_GRPC_ADDR", "localhost:50051"),
	}
}

func run(ctx context.Context, cfg config, logger *slog.Logger) error {
	conn, err := grpcclient.Dial(cfg.MoviesGRPCAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	client := grpcclient.New(conn)
	service := application.NewMovieService(client)
	handler := httpapi.NewHandler(service)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("gateway HTTP server listening", "addr", cfg.HTTPAddr, "movies_grpc", cfg.MoviesGRPCAddr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		logger.Info("shutting down gateway HTTP server")
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
