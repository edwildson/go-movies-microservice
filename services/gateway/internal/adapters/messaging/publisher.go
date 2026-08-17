package messaging

import (
	"context"
	"fmt"

	pkgmessaging "github.com/edwildson/go-movies-microservice/pkg/messaging"
	"github.com/edwildson/go-movies-microservice/pkg/messaging/events"
)

// Publisher adapts a broker-agnostic publisher to movie commands.
type Publisher struct {
	broker pkgmessaging.Publisher
}

func NewPublisher(broker pkgmessaging.Publisher) *Publisher {
	return &Publisher{broker: broker}
}

func (p *Publisher) PublishCreate(ctx context.Context, title, year string) error {
	body, err := events.MarshalEnvelope(events.TypeCreateRequested, events.CreatePayload{
		Title: title,
		Year:  year,
	})
	if err != nil {
		return fmt.Errorf("marshal create event: %w", err)
	}
	return p.broker.Publish(ctx, body)
}

func (p *Publisher) PublishDelete(ctx context.Context, id int64) error {
	body, err := events.MarshalEnvelope(events.TypeDeleteRequested, events.DeletePayload{ID: id})
	if err != nil {
		return fmt.Errorf("marshal delete event: %w", err)
	}
	return p.broker.Publish(ctx, body)
}

func (p *Publisher) Close() error {
	return p.broker.Close()
}
