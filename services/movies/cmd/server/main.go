package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	moviesv1 "github.com/edwildson/go-movies-microservice/gen/go/movies/v1"
	"github.com/edwildson/go-movies-microservice/pkg/messaging/broker"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/grpcserver"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/messaging/worker"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/mongodb"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg := loadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, cfg, logger); err != nil {
		logger.Error("movies service stopped with error", "error", err)
		os.Exit(1)
	}
}

type config struct {
	GRPCAddr     string
	MongoURI     string
	MongoDB      string
	MongoColl    string
	SeedFile     string
	MongoTimeout time.Duration
	Messaging    broker.Config
}

func loadConfig() config {
	return config{
		GRPCAddr:     envOr("MOVIES_GRPC_ADDR", ":50051"),
		MongoURI:     envOr("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:      envOr("MONGO_DB", "movies"),
		MongoColl:    envOr("MONGO_COLLECTION", "movies"),
		SeedFile:     envOr("MOVIES_SEED_FILE", "/data/movies.json"),
		MongoTimeout: 10 * time.Second,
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
	mongoCtx, cancel := context.WithTimeout(ctx, cfg.MongoTimeout)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return fmt.Errorf("connect mongo: %w", err)
	}
	defer func() {
		disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), cfg.MongoTimeout)
		defer disconnectCancel()
		_ = client.Disconnect(disconnectCtx)
	}()

	if err := client.Ping(mongoCtx, nil); err != nil {
		return fmt.Errorf("ping mongo: %w", err)
	}

	collection := client.Database(cfg.MongoDB).Collection(cfg.MongoColl)
	repo := mongodb.NewRepository(collection)
	if err := repo.EnsureIndexes(mongoCtx); err != nil {
		return fmt.Errorf("ensure indexes: %w", err)
	}

	seeded, err := mongodb.SeedFromFile(mongoCtx, repo, cfg.SeedFile)
	if err != nil {
		return fmt.Errorf("seed movies: %w", err)
	}
	if seeded > 0 {
		logger.Info("seeded movies collection", "count", seeded, "file", cfg.SeedFile)
	}

	service := application.NewMovieService(repo)
	server := grpc.NewServer()
	moviesv1.RegisterMovieServiceServer(server, grpcserver.NewServer(service))
	reflection.Register(server)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.GRPCAddr, err)
	}

	consumer, err := broker.NewConsumer(ctx, cfg.Messaging)
	if err != nil {
		return err
	}
	defer consumer.Close()

	processor := worker.NewProcessor(service, logger)

	errCh := make(chan error, 2)
	go func() {
		logger.Info("movies gRPC server listening", "addr", cfg.GRPCAddr)
		errCh <- server.Serve(lis)
	}()
	go func() {
		logger.Info("movies messaging consumer started", "broker", cfg.Messaging.Broker, "queue", cfg.Messaging.QueueName)
		errCh <- consumer.Run(ctx, processor.Handler())
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down movies service")
		server.GracefulStop()
		return nil
	case err := <-errCh:
		server.GracefulStop()
		return err
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
