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

	"github.com/edwildson/go-movies-microservice/pkg/messaging/broker"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/grpcclient"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/httpapi"
	gwmessaging "github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/messaging"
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
	Messaging      broker.Config
}

func loadConfig() config {
	return config{
		HTTPAddr:       envOr("GATEWAY_HTTP_ADDR", ":8080"),
		MoviesGRPCAddr: envOr("MOVIES_GRPC_ADDR", "localhost:50051"),
		Messaging: broker.Config{
			Broker:       envOr("MESSAGING_BROKER", "rabbitmq"),
			QueueName:    envOr("MESSAGING_QUEUE", "movies.commands"),
			RabbitURL:    envOr("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
			SQSEndpoint:  envOr("AWS_ENDPOINT_URL", "http://localhost:4566"),
			SQSRegion:    envOr("AWS_REGION", "us-east-1"),
			SQSAccessKey: envOr("AWS_ACCESS_KEY_ID", "test"),
			SQSSecretKey: envOr("AWS_SECRET_ACCESS_KEY", "test"),
		},
	}
}

func run(ctx context.Context, cfg config, logger *slog.Logger) error {
	conn, err := grpcclient.Dial(cfg.MoviesGRPCAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	brokerPublisher, err := broker.NewPublisher(ctx, cfg.Messaging)
	if err != nil {
		return err
	}
	publisher := gwmessaging.NewPublisher(brokerPublisher)
	defer publisher.Close()

	client := grpcclient.New(conn)
	service := application.NewMovieService(client, publisher)
	handler := httpapi.NewHandler(service)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("gateway HTTP server listening",
			"addr", cfg.HTTPAddr,
			"movies_grpc", cfg.MoviesGRPCAddr,
			"messaging_broker", cfg.Messaging.Broker,
		)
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
