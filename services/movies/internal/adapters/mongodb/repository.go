package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/edwildson/go-movies-microservice/services/movies/internal/domain"
)

type movieDocument struct {
	ID        int64      `bson:"_id"`
	Title     string     `bson:"title"`
	Year      string     `bson:"year"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty"`
}

// Repository persists movies in MongoDB.
type Repository struct {
	collection *mongo.Collection
}

func NewRepository(collection *mongo.Collection) *Repository {
	return &Repository{collection: collection}
}

func activeFilter() bson.M {
	return bson.M{"deleted_at": bson.M{"$exists": false}}
}

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "title", Value: 1}},
			Options: options.Index().SetName("idx_title"),
		},
		{
			Keys:    bson.D{{Key: "deleted_at", Value: 1}},
			Options: options.Index().SetName("idx_deleted_at"),
		},
	}
	_, err := r.collection.Indexes().CreateMany(ctx, models)
	return err
}

func (r *Repository) List(ctx context.Context, page, pageSize int32) (domain.MoviePage, error) {
	filter := activeFilter()
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return domain.MoviePage{}, fmt.Errorf("count movies: %w", err)
	}

	skip := int64((page - 1) * pageSize)
	opts := options.Find().
		SetSort(bson.D{{Key: "_id", Value: 1}}).
		SetSkip(skip).
		SetLimit(int64(pageSize))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return domain.MoviePage{}, fmt.Errorf("list movies: %w", err)
	}
	defer cursor.Close(ctx)

	var docs []movieDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return domain.MoviePage{}, fmt.Errorf("decode movies: %w", err)
	}

	movies := make([]domain.Movie, 0, len(docs))
	for _, doc := range docs {
		movies = append(movies, toDomain(doc))
	}

	return domain.MoviePage{
		Movies:   movies,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (domain.Movie, error) {
	filter := bson.M{"_id": id}
	for k, v := range activeFilter() {
		filter[k] = v
	}

	var doc movieDocument
	err := r.collection.FindOne(ctx, filter).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.Movie{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Movie{}, fmt.Errorf("get movie %d: %w", id, err)
	}
	return toDomain(doc), nil
}

func (r *Repository) Create(ctx context.Context, movie domain.Movie) (domain.Movie, error) {
	if movie.ID == 0 {
		nextID, err := r.nextID(ctx)
		if err != nil {
			return domain.Movie{}, err
		}
		movie.ID = nextID
	}

	_, err := r.collection.InsertOne(ctx, movieDocument{
		ID:    movie.ID,
		Title: movie.Title,
		Year:  movie.Year,
	})
	if mongo.IsDuplicateKeyError(err) {
		return domain.Movie{}, domain.ErrDuplicateID
	}
	if err != nil {
		return domain.Movie{}, fmt.Errorf("create movie: %w", err)
	}
	return movie, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	filter := bson.M{"_id": id}
	for k, v := range activeFilter() {
		filter[k] = v
	}

	res, err := r.collection.UpdateOne(ctx, filter, bson.M{
		"$set": bson.M{"deleted_at": now},
	})
	if err != nil {
		return fmt.Errorf("soft delete movie %d: %w", id, err)
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repository) Count(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.D{})
}

func (r *Repository) InsertMany(ctx context.Context, movies []domain.Movie) error {
	if len(movies) == 0 {
		return nil
	}
	docs := make([]any, 0, len(movies))
	for _, movie := range movies {
		docs = append(docs, movieDocument{
			ID:    movie.ID,
			Title: movie.Title,
			Year:  movie.Year,
		})
	}
	_, err := r.collection.InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("insert many movies: %w", err)
	}
	return nil
}

func (r *Repository) nextID(ctx context.Context) (int64, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "_id", Value: -1}})
	var doc movieDocument
	err := r.collection.FindOne(ctx, bson.D{}, opts).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 1, nil
	}
	if err != nil {
		return 0, fmt.Errorf("resolve next movie id: %w", err)
	}
	return doc.ID + 1, nil
}

func toDomain(doc movieDocument) domain.Movie {
	return domain.Movie{
		ID:        doc.ID,
		Title:     doc.Title,
		Year:      doc.Year,
		DeletedAt: doc.DeletedAt,
	}
}
