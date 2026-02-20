package server

import (
	"context"
	"receiver/internal/config"
	"receiver/internal/controller"
	"receiver/internal/service"
	"receiver/internal/storage"
	broker "receiver/pkg/broker/sqs"
	bucket "receiver/pkg/storage/s3"

	"go.uber.org/zap"
)

func Start() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	cfg := config.MustLoad()

	sqs, err := broker.New(context.TODO(), cfg.Broker)
	if err != nil {
		logger.Error("Failed to create SQS client", zap.Error(err))
		panic(err)
	}

	s3, err := bucket.New(context.TODO(), cfg.S3)
	if err != nil {
		logger.Error("Failed to create S3 client", zap.Error(err))
		panic(err)
	}

	storag := storage.New(logger, s3, cfg)

	s := service.New(logger, storag, sqs, cfg.S3.BucketName)

	handler := controller.NewHandler(logger, s)

	handler.ListenAndServe()
}
