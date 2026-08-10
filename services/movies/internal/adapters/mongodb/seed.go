package mongodb

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

type seedMovie struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Year  string `json:"year"`
}

// SeedFromFile loads movies.json into MongoDB when the collection is empty.
func SeedFromFile(ctx context.Context, repo *Repository, path string) (int, error) {
	count, err := repo.Count(ctx)
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read seed file: %w", err)
	}

	var raw []seedMovie
	if err := json.Unmarshal(data, &raw); err != nil {
		return 0, fmt.Errorf("parse seed file: %w", err)
	}

	movies := make([]domain.Movie, 0, len(raw))
	for _, item := range raw {
		movies = append(movies, domain.Movie{
			ID:    item.ID,
			Title: item.Title,
			Year:  item.Year,
		})
	}

	if err := repo.InsertMany(ctx, movies); err != nil {
		return 0, err
	}
	return len(movies), nil
}
