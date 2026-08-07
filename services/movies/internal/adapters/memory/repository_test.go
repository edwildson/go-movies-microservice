package memory_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/memory"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestRepositoryCRUD(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := memory.NewRepository([]domain.Movie{
		{ID: 8, Title: "Sneeze", Year: "1894"},
	})

	t.Run("list", func(t *testing.T) {
		movies, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(movies) != 1 || movies[0].ID != 8 {
			t.Fatalf("List() = %#v", movies)
		}
	})

	t.Run("get by id", func(t *testing.T) {
		movie, err := repo.GetByID(ctx, 8)
		if err != nil {
			t.Fatalf("GetByID() error = %v", err)
		}
		if movie.Title != "Sneeze" {
			t.Fatalf("GetByID() = %#v", movie)
		}
	})

	t.Run("get missing", func(t *testing.T) {
		_, err := repo.GetByID(ctx, 99)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetByID() error = %v, want %v", err, domain.ErrNotFound)
		}
	})

	t.Run("create assigns id", func(t *testing.T) {
		created, err := repo.Create(ctx, domain.Movie{Title: "Inception", Year: "2010"})
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if created.ID != 9 {
			t.Fatalf("Create() ID = %d, want 9", created.ID)
		}
		got, err := repo.GetByID(ctx, created.ID)
		if err != nil || got.Title != "Inception" {
			t.Fatalf("GetByID() after create = %#v, err=%v", got, err)
		}
	})

	t.Run("delete", func(t *testing.T) {
		if err := repo.Delete(ctx, 8); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		_, err := repo.GetByID(ctx, 8)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetByID() after delete error = %v", err)
		}
	})

	t.Run("delete missing", func(t *testing.T) {
		err := repo.Delete(ctx, 8)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Delete() error = %v, want %v", err, domain.ErrNotFound)
		}
	})
}
