package grpcserver

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	moviesv1 "github.com/edwildson/go-movies-microservice/gen/go/movies/v1"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

// Server adapts MovieService use cases to the gRPC MovieService API.
type Server struct {
	moviesv1.UnimplementedMovieServiceServer
	service *application.MovieService
}

func NewServer(service *application.MovieService) *Server {
	return &Server{service: service}
}

func (s *Server) ListMovies(ctx context.Context, req *moviesv1.ListMoviesRequest) (*moviesv1.ListMoviesResponse, error) {
	page, err := s.service.ListMovies(ctx, req.GetPage(), req.GetPageSize())
	if err != nil {
		return nil, mapError(err)
	}

	out := make([]*moviesv1.Movie, 0, len(page.Movies))
	for _, movie := range page.Movies {
		out = append(out, toProto(movie))
	}
	return &moviesv1.ListMoviesResponse{
		Movies:   out,
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    page.Total,
	}, nil
}

func (s *Server) GetMovie(ctx context.Context, req *moviesv1.GetMovieRequest) (*moviesv1.GetMovieResponse, error) {
	movie, err := s.service.GetMovie(ctx, req.GetId())
	if err != nil {
		return nil, mapError(err)
	}
	return &moviesv1.GetMovieResponse{Movie: toProto(movie)}, nil
}

func (s *Server) CreateMovie(ctx context.Context, req *moviesv1.CreateMovieRequest) (*moviesv1.CreateMovieResponse, error) {
	movie, err := s.service.CreateMovie(ctx, req.GetTitle(), req.GetYear())
	if err != nil {
		return nil, mapError(err)
	}
	return &moviesv1.CreateMovieResponse{Movie: toProto(movie)}, nil
}

func (s *Server) DeleteMovie(ctx context.Context, req *moviesv1.DeleteMovieRequest) (*moviesv1.DeleteMovieResponse, error) {
	if err := s.service.DeleteMovie(ctx, req.GetId()); err != nil {
		return nil, mapError(err)
	}
	return &moviesv1.DeleteMovieResponse{}, nil
}

func toProto(movie domain.Movie) *moviesv1.Movie {
	return &moviesv1.Movie{
		Id:    movie.ID,
		Title: movie.Title,
		Year:  movie.Year,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidYear),
		errors.Is(err, domain.ErrInvalidID):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrDuplicateID):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
