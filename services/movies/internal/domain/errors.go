package domain

import "errors"

var (
	ErrNotFound     = errors.New("movie not found")
	ErrInvalidTitle = errors.New("movie title is required")
	ErrInvalidYear  = errors.New("movie year is required")
	ErrInvalidID    = errors.New("movie id must be greater than zero")
	ErrDuplicateID  = errors.New("movie id already exists")
)
