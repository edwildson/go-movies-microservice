package grpcserver_test

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	moviesv1 "github.com/edwildson/go-movies-microservice/gen/go/movies/v1"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/grpcserver"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/adapters/memory"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestServerGetMovieNotFound(t *testing.T) {
	t.Parallel()

	repo := memory.NewRepository(nil)
	svc := application.NewMovieService(repo)
	server := grpcserver.NewServer(svc)

	_, err := server.GetMovie(context.Background(), &moviesv1.GetMovieRequest{Id: 1})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("GetMovie() code = %v, want NotFound; err=%v", status.Code(err), err)
	}
}

func TestServerCreateAndList(t *testing.T) {
	t.Parallel()

	repo := memory.NewRepository([]domain.Movie{{ID: 1, Title: "Old", Year: "1900"}})
	svc := application.NewMovieService(repo)
	server := grpcserver.NewServer(svc)

	created, err := server.CreateMovie(context.Background(), &moviesv1.CreateMovieRequest{
		Title: "New Film",
		Year:  "2024",
	})
	if err != nil {
		t.Fatalf("CreateMovie() error = %v", err)
	}
	if created.GetMovie().GetId() == 0 {
		t.Fatal("expected created movie id")
	}

	list, err := server.ListMovies(context.Background(), &moviesv1.ListMoviesRequest{
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("ListMovies() error = %v", err)
	}
	if len(list.GetMovies()) != 2 || list.GetTotal() != 2 {
		t.Fatalf("ListMovies() movies=%d total=%d", len(list.GetMovies()), list.GetTotal())
	}
}
