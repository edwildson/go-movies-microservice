package ports

import (
	"context"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

// MovieRepository is the outbound port for movie persistence.
type MovieRepository interface {
	List(ctx context.Context, page, pageSize int32) (domain.MoviePage, error)
	GetByID(ctx context.Context, id int64) (domain.Movie, error)
	Create(ctx context.Context, movie domain.Movie) (domain.Movie, error)
	Delete(ctx context.Context, id int64) error
}
