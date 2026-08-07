package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

type mockRepository struct {
	listFn    func(ctx context.Context, page, pageSize int32) (domain.MoviePage, error)
	getByIDFn func(ctx context.Context, id int64) (domain.Movie, error)
	createFn  func(ctx context.Context, movie domain.Movie) (domain.Movie, error)
	deleteFn  func(ctx context.Context, id int64) error
}

func (m *mockRepository) List(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	return m.listFn(ctx, page, pageSize)
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (domain.Movie, error) {
	return m.getByIDFn(ctx, id)
}

func (m *mockRepository) Create(ctx context.Context, movie domain.Movie) (domain.Movie, error) {
	return m.createFn(ctx, movie)
}

func (m *mockRepository) Delete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func TestListMovies(t *testing.T) {
	t.Parallel()

	wantMovies := []domain.Movie{{ID: 1, Title: "Matrix", Year: "1999"}}
	svc := application.NewMovieService(&mockRepository{
		listFn: func(_ context.Context, page, pageSize int32) (domain.MoviePage, error) {
			if page != 1 || pageSize != 10 {
				t.Fatalf("page=%d pageSize=%d", page, pageSize)
			}
			return domain.MoviePage{
				Movies:   wantMovies,
				Page:     page,
				PageSize: pageSize,
				Total:    1,
			}, nil
		},
	})

	got, err := svc.ListMovies(context.Background(), 0, 0)
	if err != nil {
		t.Fatalf("ListMovies() error = %v", err)
	}
	if got.Total != 1 || len(got.Movies) != 1 || got.Movies[0] != wantMovies[0] {
		t.Fatalf("ListMovies() = %#v", got)
	}
	if got.Page != 1 || got.PageSize != 10 {
		t.Fatalf("pagination = page=%d size=%d", got.Page, got.PageSize)
	}
}

func TestGetMovie(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		want := domain.Movie{ID: 8, Title: "Sneeze", Year: "1894"}
		svc := application.NewMovieService(&mockRepository{
			getByIDFn: func(_ context.Context, id int64) (domain.Movie, error) {
				if id != 8 {
					t.Fatalf("GetByID id = %d, want 8", id)
				}
				return want, nil
			},
		})

		got, err := svc.GetMovie(context.Background(), 8)
		if err != nil {
			t.Fatalf("GetMovie() error = %v", err)
		}
		if got != want {
			t.Fatalf("GetMovie() = %#v, want %#v", got, want)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockRepository{})
		_, err := svc.GetMovie(context.Background(), 0)
		if !errors.Is(err, domain.ErrInvalidID) {
			t.Fatalf("GetMovie() error = %v, want %v", err, domain.ErrInvalidID)
		}
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockRepository{
			getByIDFn: func(context.Context, int64) (domain.Movie, error) {
				return domain.Movie{}, domain.ErrNotFound
			},
		})
		_, err := svc.GetMovie(context.Background(), 99)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetMovie() error = %v, want %v", err, domain.ErrNotFound)
		}
	})
}

func TestCreateMovie(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockRepository{
			createFn: func(_ context.Context, movie domain.Movie) (domain.Movie, error) {
				movie.ID = 42
				return movie, nil
			},
		})

		got, err := svc.CreateMovie(context.Background(), "Inception", "2010")
		if err != nil {
			t.Fatalf("CreateMovie() error = %v", err)
		}
		if got.ID != 42 || got.Title != "Inception" || got.Year != "2010" {
			t.Fatalf("CreateMovie() = %#v", got)
		}
	})

	t.Run("invalid title", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockRepository{})
		_, err := svc.CreateMovie(context.Background(), "  ", "2010")
		if !errors.Is(err, domain.ErrInvalidTitle) {
			t.Fatalf("CreateMovie() error = %v, want %v", err, domain.ErrInvalidTitle)
		}
	})
}

func TestDeleteMovie(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		called := false
		svc := application.NewMovieService(&mockRepository{
			deleteFn: func(_ context.Context, id int64) error {
				called = true
				if id != 7 {
					t.Fatalf("Delete id = %d, want 7", id)
				}
				return nil
			},
		})
		if err := svc.DeleteMovie(context.Background(), 7); err != nil {
			t.Fatalf("DeleteMovie() error = %v", err)
		}
		if !called {
			t.Fatal("expected repository Delete to be called")
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockRepository{})
		err := svc.DeleteMovie(context.Background(), -1)
		if !errors.Is(err, domain.ErrInvalidID) {
			t.Fatalf("DeleteMovie() error = %v, want %v", err, domain.ErrInvalidID)
		}
	})
}
