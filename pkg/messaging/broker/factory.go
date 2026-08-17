package broker

import (
	"context"
	"fmt"
	"strings"

	pkgmessaging "github.com/edwildson/go-movies-microservice/pkg/messaging"
	"github.com/edwildson/go-movies-microservice/pkg/messaging/rabbitmq"
	"github.com/edwildson/go-movies-microservice/pkg/messaging/sqs"
)

type Config struct {
	Broker    string
	QueueName string

	RabbitURL string

	SQSEndpoint  string
	SQSRegion    string
	SQSAccessKey string
	SQSSecretKey string
}

func NewPublisher(ctx context.Context, cfg Config) (pkgmessaging.Publisher, error) {
	switch strings.ToLower(cfg.Broker) {
	case "rabbit", "rabbitmq":
		return rabbitmq.NewPublisher(rabbitmq.Config{
			URL:       cfg.RabbitURL,
			QueueName: cfg.QueueName,
		})
	case "sqs":
		return sqs.NewPublisher(ctx, sqs.Config{
			Endpoint:  cfg.SQSEndpoint,
			Region:    cfg.SQSRegion,
			QueueName: cfg.QueueName,
			AccessKey: cfg.SQSAccessKey,
			SecretKey: cfg.SQSSecretKey,
		})
	default:
		return nil, fmt.Errorf("unsupported messaging broker %q (use rabbitmq or sqs)", cfg.Broker)
	}
}

func NewConsumer(ctx context.Context, cfg Config) (pkgmessaging.Consumer, error) {
	switch strings.ToLower(cfg.Broker) {
	case "rabbit", "rabbitmq":
		return rabbitmq.NewConsumer(rabbitmq.Config{
			URL:       cfg.RabbitURL,
			QueueName: cfg.QueueName,
		})
	case "sqs":
		return sqs.NewConsumer(ctx, sqs.Config{
			Endpoint:  cfg.SQSEndpoint,
			Region:    cfg.SQSRegion,
			QueueName: cfg.QueueName,
			AccessKey: cfg.SQSAccessKey,
			SecretKey: cfg.SQSSecretKey,
		})
	default:
		return nil, fmt.Errorf("unsupported messaging broker %q (use rabbitmq or sqs)", cfg.Broker)
	}
}
