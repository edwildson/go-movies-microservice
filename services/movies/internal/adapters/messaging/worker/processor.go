package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/edwildson/go-movies-microservice/pkg/messaging"
	"github.com/edwildson/go-movies-microservice/pkg/messaging/events"
	"github.com/edwildson/go-movies-microservice/services/movies/internal/application"
)

// Processor applies movie commands consumed from the message broker.
type Processor struct {
	service *application.MovieService
	logger  *slog.Logger
}

func NewProcessor(service *application.MovieService, logger *slog.Logger) *Processor {
	return &Processor{service: service, logger: logger}
}

func (p *Processor) Handler() messaging.Handler {
	return func(ctx context.Context, body []byte) error {
		env, err := events.UnmarshalEnvelope(body)
		if err != nil {
			return fmt.Errorf("unmarshal envelope: %w", err)
		}

		switch env.Type {
		case events.TypeCreateRequested:
			var payload events.CreatePayload
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				return fmt.Errorf("unmarshal create payload: %w", err)
			}
			movie, err := p.service.CreateMovie(ctx, payload.Title, payload.Year)
			if err != nil {
				return err
			}
			p.logger.Info("movie created from event", "id", movie.ID, "title", movie.Title)
			return nil
		case events.TypeDeleteRequested:
			var payload events.DeletePayload
			if err := json.Unmarshal(env.Payload, &payload); err != nil {
				return fmt.Errorf("unmarshal delete payload: %w", err)
			}
			if err := p.service.DeleteMovie(ctx, payload.ID); err != nil {
				return err
			}
			p.logger.Info("movie soft-deleted from event", "id", payload.ID)
			return nil
		default:
			return fmt.Errorf("unknown event type %q", env.Type)
		}
	}
}
