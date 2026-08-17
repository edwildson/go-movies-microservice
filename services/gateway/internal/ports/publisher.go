package ports

import "context"

// MovieCommandPublisher publishes async create/delete movie commands.
type MovieCommandPublisher interface {
	PublishCreate(ctx context.Context, title, year string) error
	PublishDelete(ctx context.Context, id int64) error
}
