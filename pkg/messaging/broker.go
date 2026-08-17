package messaging

import "context"

// Publisher publishes opaque event payloads to a broker.
type Publisher interface {
	Publish(ctx context.Context, body []byte) error
	Close() error
}

// Handler processes a raw message body.
type Handler func(ctx context.Context, body []byte) error

// Consumer consumes messages until the context is cancelled.
type Consumer interface {
	Run(ctx context.Context, handler Handler) error
	Close() error
}
