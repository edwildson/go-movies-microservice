package domain_test

import (
	"testing"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestNormalizePagination(t *testing.T) {
	t.Parallel()

	page, size := domain.NormalizePagination(0, 0)
	if page != 1 || size != 10 {
		t.Fatalf("defaults = %d,%d", page, size)
	}

	page, size = domain.NormalizePagination(2, 500)
	if page != 2 || size != domain.MaxPageSize {
		t.Fatalf("clamped = %d,%d", page, size)
	}
}
