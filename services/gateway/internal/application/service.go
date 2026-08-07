package application

import (
	"context"
	"strings"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/ports"
)

// MovieService orchestrates gateway use cases against the Movies client port.
type MovieService struct {
	client ports.MovieClient
}

func NewMovieService(client ports.MovieClient) *MovieService {
	return &MovieService{client: client}
}

func (s *MovieService) ListMovies(ctx context.Context) ([]domain.Movie, error) {
	return s.client.ListMovies(ctx)
}

func (s *MovieService) GetMovie(ctx context.Context, id int64) (domain.Movie, error) {
	if id <= 0 {
		return domain.Movie{}, domain.ErrInvalidID
	}
	return s.client.GetMovie(ctx, id)
}

func (s *MovieService) CreateMovie(ctx context.Context, title, year string) (domain.Movie, error) {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)
	if title == "" || year == "" {
		return domain.Movie{}, domain.ErrInvalidInput
	}
	return s.client.CreateMovie(ctx, title, year)
}

func (s *MovieService) DeleteMovie(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrInvalidID
	}
	return s.client.DeleteMovie(ctx, id)
}
