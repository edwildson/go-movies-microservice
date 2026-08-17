package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/edwildson/go-movies-microservice/services/gateway/internal/adapters/httpapi"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/application"
	"github.com/edwildson/go-movies-microservice/services/gateway/internal/domain"
)

type stubClient struct {
	movie domain.Movie
}

func (s stubClient) ListMovies(_ context.Context, page, pageSize int32) (domain.MoviePage, error) {
	return domain.MoviePage{
		Movies:   []domain.Movie{s.movie},
		Page:     page,
		PageSize: pageSize,
		Total:    1,
	}, nil
}
func (s stubClient) GetMovie(_ context.Context, id int64) (domain.Movie, error) {
	if id != s.movie.ID {
		return domain.Movie{}, domain.ErrNotFound
	}
	return s.movie, nil
}
func (s stubClient) CreateMovie(context.Context, string, string) (domain.Movie, error) {
	return domain.Movie{}, nil
}
func (s stubClient) DeleteMovie(context.Context, int64) error { return nil }

type stubPublisher struct{}

func (stubPublisher) PublishCreate(context.Context, string, string) error { return nil }
func (stubPublisher) PublishDelete(context.Context, int64) error          { return nil }

func TestHTTPRoutes(t *testing.T) {
	t.Parallel()

	movie := domain.Movie{ID: 8, Title: "Sneeze", Year: "1894"}
	handler := httpapi.NewHandler(application.NewMovieService(stubClient{movie: movie}, stubPublisher{}))
	server := handler.Routes()

	t.Run("list", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/movies?page=1&page_size=10", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("get", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/movies/8", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("create accepted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/movies", strings.NewReader(`{"title":"New","year":"2024"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var got domain.AcceptedCreate
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.StatusAccepted {
			t.Fatalf("got %#v", got)
		}
	})

	t.Run("delete accepted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/movies/8", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
		}
		var got domain.AcceptedDelete
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.ID != 8 || got.Status != domain.StatusAccepted {
			t.Fatalf("got %#v", got)
		}
	})
}
