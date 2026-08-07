package domain

import "strings"

// Movie is the core domain entity for a film record.
type Movie struct {
	ID    int64
	Title string
	Year  string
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
