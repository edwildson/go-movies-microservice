package grpcclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	moviesv1 "github.com/edwildson/go-movies-microservice/gen/go/movies/v1"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
)

// Client implements ports.MovieClient over gRPC.
type Client struct {
	api moviesv1.MovieServiceClient
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{api: moviesv1.NewMovieServiceClient(conn)}
}

func Dial(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial movies gRPC at %s: %w", addr, err)
	}
	return conn, nil
}

func (c *Client) ListMovies(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	resp, err := c.api.ListMovies(ctx, &moviesv1.ListMoviesRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return domain.MoviePage{}, mapError(err)
	}
	out := make([]domain.Movie, 0, len(resp.GetMovies()))
	for _, movie := range resp.GetMovies() {
		out = append(out, toDomain(movie))
	}
	return domain.MoviePage{
		Movies:   out,
		Page:     resp.GetPage(),
		PageSize: resp.GetPageSize(),
		Total:    resp.GetTotal(),
	}, nil
}

func (c *Client) GetMovie(ctx context.Context, id int64) (domain.Movie, error) {
	resp, err := c.api.GetMovie(ctx, &moviesv1.GetMovieRequest{Id: id})
	if err != nil {
		return domain.Movie{}, mapError(err)
	}
	return toDomain(resp.GetMovie()), nil
}

func (c *Client) CreateMovie(ctx context.Context, title, year string) (domain.Movie, error) {
	resp, err := c.api.CreateMovie(ctx, &moviesv1.CreateMovieRequest{Title: title, Year: year})
	if err != nil {
		return domain.Movie{}, mapError(err)
	}
	return toDomain(resp.GetMovie()), nil
}

func (c *Client) DeleteMovie(ctx context.Context, id int64) error {
	_, err := c.api.DeleteMovie(ctx, &moviesv1.DeleteMovieRequest{Id: id})
	return mapError(err)
}

func toDomain(movie *moviesv1.Movie) domain.Movie {
	if movie == nil {
		return domain.Movie{}
	}
	return domain.Movie{ID: movie.GetId(), Title: movie.GetTitle(), Year: movie.GetYear()}
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.NotFound:
		return domain.ErrNotFound
	case codes.InvalidArgument:
		return domain.ErrInvalidInput
	default:
		return err
	}
}
