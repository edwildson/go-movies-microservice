package application

import (
	"context"
	"strings"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/ports"
)

// MovieService orchestrates gateway use cases against Movies (sync reads, async writes).
type MovieService struct {
	client    ports.MovieClient
	publisher ports.MovieCommandPublisher
}

func NewMovieService(client ports.MovieClient, publisher ports.MovieCommandPublisher) *MovieService {
	return &MovieService{client: client, publisher: publisher}
}

func (s *MovieService) ListMovies(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	if page < 0 || pageSize < 0 {
		return domain.MoviePage{}, domain.ErrInvalidInput
	}
	return s.client.ListMovies(ctx, page, pageSize)
}

func (s *MovieService) GetMovie(ctx context.Context, id int64) (domain.Movie, error) {
	if id <= 0 {
		return domain.Movie{}, domain.ErrInvalidID
	}
	return s.client.GetMovie(ctx, id)
}

func (s *MovieService) CreateMovie(ctx context.Context, title, year string) (domain.AcceptedCreate, error) {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)
	if title == "" || year == "" {
		return domain.AcceptedCreate{}, domain.ErrInvalidInput
	}
	if err := s.publisher.PublishCreate(ctx, title, year); err != nil {
		return domain.AcceptedCreate{}, err
	}
	return domain.AcceptedCreate{
		Title:  title,
		Year:   year,
		Status: domain.StatusAccepted,
	}, nil
}

func (s *MovieService) DeleteMovie(ctx context.Context, id int64) (domain.AcceptedDelete, error) {
	if id <= 0 {
		return domain.AcceptedDelete{}, domain.ErrInvalidID
	}
	if err := s.publisher.PublishDelete(ctx, id); err != nil {
		return domain.AcceptedDelete{}, err
	}
	return domain.AcceptedDelete{
		ID:     id,
		Status: domain.StatusAccepted,
	}, nil
}
