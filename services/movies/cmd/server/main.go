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
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/grpcserver"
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
}

func loadConfig() config {
	return config{
		GRPCAddr:     envOr("MOVIES_GRPC_ADDR", ":50051"),
		MongoURI:     envOr("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:      envOr("MONGO_DB", "movies"),
		MongoColl:    envOr("MONGO_COLLECTION", "movies"),
		SeedFile:     envOr("MOVIES_SEED_FILE", "/data/movies.json"),
		MongoTimeout: 10 * time.Second,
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

	errCh := make(chan error, 1)
	go func() {
		logger.Info("movies gRPC server listening", "addr", cfg.GRPCAddr)
		errCh <- server.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down movies gRPC server")
		server.GracefulStop()
		return nil
	case err := <-errCh:
		return err
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
