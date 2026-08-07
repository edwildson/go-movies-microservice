package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/application"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
)

type mockClient struct {
	listFn   func(ctx context.Context, page, pageSize int32) (domain.MoviePage, error)
	getFn    func(ctx context.Context, id int64) (domain.Movie, error)
	createFn func(ctx context.Context, title, year string) (domain.Movie, error)
	deleteFn func(ctx context.Context, id int64) error
}

func (m *mockClient) ListMovies(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	return m.listFn(ctx, page, pageSize)
}
func (m *mockClient) GetMovie(ctx context.Context, id int64) (domain.Movie, error) {
	return m.getFn(ctx, id)
}
func (m *mockClient) CreateMovie(ctx context.Context, title, year string) (domain.Movie, error) {
	return m.createFn(ctx, title, year)
}
func (m *mockClient) DeleteMovie(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func TestGatewayCreateMovieValidation(t *testing.T) {
	t.Parallel()

	svc := application.NewMovieService(&mockClient{})
	_, err := svc.CreateMovie(context.Background(), " ", "2024")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("CreateMovie() error = %v, want %v", err, domain.ErrInvalidInput)
	}
}

func TestGatewayGetMovie(t *testing.T) {
	t.Parallel()

	want := domain.Movie{ID: 1, Title: "Cabiria", Year: "1914"}
	svc := application.NewMovieService(&mockClient{
		getFn: func(_ context.Context, id int64) (domain.Movie, error) {
			if id != 1 {
				t.Fatalf("id = %d", id)
			}
			return want, nil
		},
	})

	got, err := svc.GetMovie(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetMovie() error = %v", err)
	}
	if got != want {
		t.Fatalf("GetMovie() = %#v, want %#v", got, want)
	}
}
