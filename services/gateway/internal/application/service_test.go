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

type mockPublisher struct {
	createFn func(ctx context.Context, title, year string) error
	deleteFn func(ctx context.Context, id int64) error
}

func (m *mockPublisher) PublishCreate(ctx context.Context, title, year string) error {
	return m.createFn(ctx, title, year)
}
func (m *mockPublisher) PublishDelete(ctx context.Context, id int64) error {
	return m.deleteFn(ctx, id)
}

func TestGatewayCreateMovieAsync(t *testing.T) {
	t.Parallel()

	t.Run("accepted", func(t *testing.T) {
		t.Parallel()
		called := false
		svc := application.NewMovieService(&mockClient{}, &mockPublisher{
			createFn: func(_ context.Context, title, year string) error {
				called = true
				if title != "Inception" || year != "2010" {
					t.Fatalf("unexpected payload %s %s", title, year)
				}
				return nil
			},
		})
		got, err := svc.CreateMovie(context.Background(), "Inception", "2010")
		if err != nil {
			t.Fatalf("CreateMovie() error = %v", err)
		}
		if !called || got.Status != domain.StatusAccepted {
			t.Fatalf("got %#v called=%v", got, called)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		svc := application.NewMovieService(&mockClient{}, &mockPublisher{})
		_, err := svc.CreateMovie(context.Background(), " ", "2024")
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("CreateMovie() error = %v", err)
		}
	})
}

func TestGatewayDeleteMovieAsync(t *testing.T) {
	t.Parallel()

	svc := application.NewMovieService(&mockClient{}, &mockPublisher{
		deleteFn: func(_ context.Context, id int64) error {
			if id != 8 {
				t.Fatalf("id = %d", id)
			}
			return nil
		},
	})
	got, err := svc.DeleteMovie(context.Background(), 8)
	if err != nil {
		t.Fatalf("DeleteMovie() error = %v", err)
	}
	if got.ID != 8 || got.Status != domain.StatusAccepted {
		t.Fatalf("got %#v", got)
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
	}, &mockPublisher{})

	got, err := svc.GetMovie(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetMovie() error = %v", err)
	}
	if got != want {
		t.Fatalf("GetMovie() = %#v, want %#v", got, want)
	}
}
