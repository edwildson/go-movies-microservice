package worker_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/edwildson/go-movies-microservice/pkg/messaging/events"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/memory"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/messaging/worker"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestProcessorCreateAndDelete(t *testing.T) {
	t.Parallel()

	repo := memory.NewRepository(nil)
	svc := application.NewMovieService(repo)
	processor := worker.NewProcessor(svc, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	handler := processor.Handler()

	createBody, err := events.MarshalEnvelope(events.TypeCreateRequested, events.CreatePayload{
		Title: "Inception",
		Year:  "2010",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := handler(context.Background(), createBody); err != nil {
		t.Fatalf("create handler: %v", err)
	}

	page, err := repo.List(context.Background(), 1, 10)
	if err != nil || page.Total != 1 {
		t.Fatalf("list after create = %#v err=%v", page, err)
	}
	id := page.Movies[0].ID

	deleteBody, err := events.MarshalEnvelope(events.TypeDeleteRequested, events.DeletePayload{ID: id})
	if err != nil {
		t.Fatal(err)
	}
	if err := handler(context.Background(), deleteBody); err != nil {
		t.Fatalf("delete handler: %v", err)
	}

	_, err = repo.GetByID(context.Background(), id)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected not found after soft delete, got %v", err)
	}
}
