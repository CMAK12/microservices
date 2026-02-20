package queue

import (
	"compressor/pkg/broker"
	"context"

	"go.uber.org/zap"
)

type (
	Service interface {
		CompressImage(ctx context.Context, imageURL string) error
	}
)

type Consumer struct {
	logger  *zap.Logger
	service Service
	sqs     broker.Broker
}

func New(logger *zap.Logger, service Service, brok broker.Broker) *Consumer {
	h := &Consumer{
		logger:  logger,
		service: service,
		sqs:     brok,
	}

	return h
}

func (c *Consumer) StartWorker(ctx context.Context) {
	c.logger.Info("Worker started")
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Worker stopped")
			return
		default:
			//if err := c.sqs.PurgeQueue(ctx); err != nil {
			//	c.logger.Error("Failed to purge SQS queue", zap.Error(err))
			//	return
			//}
			if err := c.sqs.Subscribe(ctx, c.handleMessage); err != nil {
				c.logger.Error("Failed to subscribe to SQS", zap.Error(err))
			}
		}
	}
}

func (c *Consumer) handleMessage(ctx context.Context, msg string) error {
	c.logger.Info("Received message", zap.String("message", msg))

	if err := c.service.CompressImage(ctx, msg); err != nil {
		c.logger.Error("Failed to compress image", zap.Error(err))
		return err
	}

	return nil
}
