package domain_test

import (
	"testing"
	"time"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestSoftDelete(t *testing.T) {
	t.Parallel()

	movie, err := domain.NewMovie("Cabiria", "1914")
	if err != nil {
		t.Fatal(err)
	}
	if movie.IsDeleted() {
		t.Fatal("new movie must not be deleted")
	}

	at := time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)
	movie.SoftDelete(at)
	if !movie.IsDeleted() {
		t.Fatal("expected soft-deleted movie")
	}
	if movie.DeletedAt == nil || !movie.DeletedAt.Equal(at) {
		t.Fatalf("DeletedAt = %v, want %v", movie.DeletedAt, at)
	}
}
