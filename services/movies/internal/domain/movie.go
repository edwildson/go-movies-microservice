package domain

import (
	"strings"
	"time"
)

// Movie is the core domain entity for a film record.
type Movie struct {
	ID        int64
	Title     string
	Year      string
	DeletedAt *time.Time
}

// NewMovie validates and creates a Movie without an ID (assigned by persistence).
func NewMovie(title, year string) (Movie, error) {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)

	if title == "" {
		return Movie{}, ErrInvalidTitle
	}
	if year == "" {
		return Movie{}, ErrInvalidYear
	}

	return Movie{Title: title, Year: year}, nil
}

// IsDeleted reports whether the movie was soft-deleted.
func (m Movie) IsDeleted() bool {
	return m.DeletedAt != nil
}

// SoftDelete marks the movie as deleted at the given instant.
func (m *Movie) SoftDelete(at time.Time) {
	ts := at.UTC()
	m.DeletedAt = &ts
}
