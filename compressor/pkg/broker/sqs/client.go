package sqs

import (
	"compressor/internal/config"
	"compressor/pkg/broker"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
)

type SQS struct {
	cfg    config.BrokerConfig
	client *sqs.Client
}

func New(ctx context.Context, cfg config.BrokerConfig) (broker.Broker, error) {
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.Region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				cfg.AccessKey,
				cfg.SecretKey,
				"",
			),
		),
	)
	if err != nil {
		return nil, err
	}

	return &SQS{client: sqs.NewFromConfig(awsCfg), cfg: cfg}, nil
}

func (s *SQS) SendMessage(ctx context.Context, topic string, message string) error {
	_, err := s.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:               aws.String(s.cfg.Endpoint),
		MessageBody:            aws.String(message),
		MessageGroupId:         aws.String(topic),
		MessageDeduplicationId: aws.String(uuid.NewString()),
	})

	return err
}

func (s *SQS) Subscribe(ctx context.Context, handler func(context.Context, string) error) error {
	resp, err := s.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(s.cfg.Endpoint),
		MaxNumberOfMessages: 10,
		WaitTimeSeconds:     20,
	})
	if err != nil {
		return err
	}

	for _, msg := range resp.Messages {
		if err := handler(ctx, *msg.Body); err != nil {
			return err
		}

		if _, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
			QueueUrl:      aws.String(s.cfg.Endpoint),
			ReceiptHandle: msg.ReceiptHandle,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (s *SQS) PurgeQueue(ctx context.Context) error {
	_, err := s.client.PurgeQueue(ctx, &sqs.PurgeQueueInput{
		QueueUrl: aws.String(s.cfg.Endpoint),
	})
	return err
}
