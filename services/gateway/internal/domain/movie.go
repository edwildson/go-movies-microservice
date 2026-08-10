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

// MoviePage is a paginated list of movies returned by the gateway.
type MoviePage struct {
	Movies   []Movie `json:"movies"`
	Page     int32   `json:"page"`
	PageSize int32   `json:"page_size"`
	Total    int64   `json:"total"`
}
