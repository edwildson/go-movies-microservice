package application

import (
	"context"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/ports"
)

// MovieService implements movie use cases against the repository port.
type MovieService struct {
	repo ports.MovieRepository
}

func NewMovieService(repo ports.MovieRepository) *MovieService {
	return &MovieService{repo: repo}
}

func (s *MovieService) ListMovies(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	page, pageSize = domain.NormalizePagination(page, pageSize)
	return s.repo.List(ctx, page, pageSize)
}

func (s *MovieService) GetMovie(ctx context.Context, id int64) (domain.Movie, error) {
	if id <= 0 {
		return domain.Movie{}, domain.ErrInvalidID
	}
	return s.repo.GetByID(ctx, id)
}

func (s *MovieService) CreateMovie(ctx context.Context, title, year string) (domain.Movie, error) {
	movie, err := domain.NewMovie(title, year)
	if err != nil {
		return domain.Movie{}, err
	}
	return s.repo.Create(ctx, movie)
}

func (s *MovieService) DeleteMovie(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrInvalidID
	}
	return s.repo.Delete(ctx, id)
}
