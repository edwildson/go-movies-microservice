package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

// Repository is an in-memory MovieRepository used for tests without mocks.
type Repository struct {
	mu     sync.RWMutex
	movies map[int64]domain.Movie
	nextID int64
}

func NewRepository(seed []domain.Movie) *Repository {
	repo := &Repository{
		movies: make(map[int64]domain.Movie, len(seed)),
		nextID: 1,
	}
	for _, movie := range seed {
		repo.movies[movie.ID] = movie
		if movie.ID >= repo.nextID {
			repo.nextID = movie.ID + 1
		}
	}
	return repo
}

func (r *Repository) List(_ context.Context, page, pageSize int32) (domain.MoviePage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.Movie, 0, len(r.movies))
	for _, movie := range r.movies {
		if movie.IsDeleted() {
			continue
		}
		out = append(out, movie)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })

	total := int64(len(out))
	start := int((page - 1) * pageSize)
	if start > len(out) {
		start = len(out)
	}
	end := start + int(pageSize)
	if end > len(out) {
		end = len(out)
	}

	return domain.MoviePage{
		Movies:   out[start:end],
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (r *Repository) GetByID(_ context.Context, id int64) (domain.Movie, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	movie, ok := r.movies[id]
	if !ok || movie.IsDeleted() {
		return domain.Movie{}, domain.ErrNotFound
	}
	return movie, nil
}

func (r *Repository) Create(_ context.Context, movie domain.Movie) (domain.Movie, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if movie.ID == 0 {
		movie.ID = r.nextID
		r.nextID++
	} else if existing, exists := r.movies[movie.ID]; exists && !existing.IsDeleted() {
		return domain.Movie{}, domain.ErrDuplicateID
	} else if movie.ID >= r.nextID {
		r.nextID = movie.ID + 1
	}

	movie.DeletedAt = nil
	r.movies[movie.ID] = movie
	return movie, nil
}

func (r *Repository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	movie, ok := r.movies[id]
	if !ok || movie.IsDeleted() {
		return domain.ErrNotFound
	}
	movie.SoftDelete(time.Now().UTC())
	r.movies[id] = movie
	return nil
}
