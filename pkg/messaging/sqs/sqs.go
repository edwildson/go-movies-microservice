package sqs

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/edwildson/go-movies-microservice/pkg/messaging"
)

type Config struct {
	Endpoint  string
	Region    string
	QueueName string
	AccessKey string
	SecretKey string
}

type clientBundle struct {
	api      *sqs.Client
	queueURL string
}

func newClient(ctx context.Context, cfg Config) (*clientBundle, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	api := sqs.NewFromConfig(awsCfg, func(o *sqs.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
	})

	out, err := api.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String(cfg.QueueName)})
	if err != nil {
		return nil, fmt.Errorf("create/get sqs queue: %w", err)
	}
	return &clientBundle{api: api, queueURL: aws.ToString(out.QueueUrl)}, nil
}

type Publisher struct {
	client *clientBundle
}

func NewPublisher(ctx context.Context, cfg Config) (*Publisher, error) {
	client, err := newClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Publisher{client: client}, nil
}

func (p *Publisher) Publish(ctx context.Context, body []byte) error {
	_, err := p.client.api.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(p.client.queueURL),
		MessageBody: aws.String(string(body)),
	})
	if err != nil {
		return fmt.Errorf("sqs publish: %w", err)
	}
	return nil
}

func (p *Publisher) Close() error { return nil }

type Consumer struct {
	client *clientBundle
}

func NewConsumer(ctx context.Context, cfg Config) (*Consumer, error) {
	client, err := newClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Consumer{client: client}, nil
}

func (c *Consumer) Run(ctx context.Context, handler messaging.Handler) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		out, err := c.client.api.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            aws.String(c.client.queueURL),
			MaxNumberOfMessages: 5,
			WaitTimeSeconds:     10,
			VisibilityTimeout:   30,
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("sqs receive: %w", err)
		}

		for _, msg := range out.Messages {
			body := []byte(aws.ToString(msg.Body))
			if err := handler(ctx, body); err != nil {
				continue
			}
			_, _ = c.client.api.DeleteMessage(ctx, &sqs.DeleteMessageInput{
				QueueUrl:      aws.String(c.client.queueURL),
				ReceiptHandle: msg.ReceiptHandle,
			})
		}
	}
}

func (c *Consumer) Close() error { return nil }
