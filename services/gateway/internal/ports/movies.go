package ports

import (
	"context"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
)

// MovieClient is the outbound port used by the gateway to reach Movies over gRPC.
type MovieClient interface {
	ListMovies(ctx context.Context, page, pageSize int32) (domain.MoviePage, error)
	GetMovie(ctx context.Context, id int64) (domain.Movie, error)
	CreateMovie(ctx context.Context, title, year string) (domain.Movie, error)
	DeleteMovie(ctx context.Context, id int64) error
}
