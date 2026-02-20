package config

func MustLoad() *Config {
	return &Config{
		Broker: BrokerConfig{
			Endpoint: "https://sqs.eu-north-1.amazonaws.com/035839414857/MicroserviceLearningQueue.fifo",
			Region:   "eu-north-1",
		},

		S3: S3Config{
			BucketName: "microservice-learning-1414125125",
			Region:     "eu-north-1",
		},
	}
}
