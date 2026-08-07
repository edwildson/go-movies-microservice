package domain

import "errors"

var (
	ErrNotFound     = errors.New("movie not found")
	ErrInvalidInput = errors.New("invalid movie input")
	ErrInvalidID    = errors.New("movie id must be greater than zero")
)

// Movie is the gateway representation of a film.
type Movie struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  string `json:"year"`
}
