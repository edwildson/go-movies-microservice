package domain_test

import (
	"errors"
	"testing"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

func TestNewMovie(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		title   string
		year    string
		wantErr error
	}{
		{name: "valid", title: "Cabiria", year: "1914"},
		{name: "trims spaces", title: "  Cabiria  ", year: " 1914 "},
		{name: "empty title", title: " ", year: "1914", wantErr: domain.ErrInvalidTitle},
		{name: "empty year", title: "Cabiria", year: "", wantErr: domain.ErrInvalidYear},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := domain.NewMovie(tt.title, tt.year)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewMovie() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewMovie() unexpected error = %v", err)
			}
			if got.Title != "Cabiria" || got.Year != "1914" {
				t.Fatalf("NewMovie() = %#v", got)
			}
			if got.ID != 0 {
				t.Fatalf("NewMovie() ID = %d, want 0", got.ID)
			}
		})
	}
}
