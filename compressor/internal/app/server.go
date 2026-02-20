package app

import (
	"compressor/internal/config"
	queue "compressor/internal/controller/sqs"
	"compressor/internal/service"
	storage "compressor/internal/storage"
	"compressor/pkg/broker/sqs"
	"compressor/pkg/storage/s3"
	"context"

	"go.uber.org/zap"
)

func Start() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}

	cfg := config.MustLoad()

	sss, err := s3.New(context.TODO(), cfg.S3)
	if err != nil {
		logger.Fatal("Failed to create S3 client", zap.Error(err))
		panic(err)
	}

	broker, err := sqs.New(context.TODO(), cfg.Broker)
	if err != nil {
		logger.Fatal("Failed to create SQS client", zap.Error(err))
		panic(err)
	}

	storage := storage.New(sss)

	service := service.New(logger, storage, cfg.S3.BucketName)

	consumer := queue.New(logger, service, broker)

	consumer.StartWorker(context.TODO())
}
