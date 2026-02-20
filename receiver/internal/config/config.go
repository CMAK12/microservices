package config

type Config struct {
	Broker BrokerConfig `env:"BROKER_"`
	S3     S3Config     `env:"S3_"`
}

type BrokerConfig struct {
	Endpoint  string `env:"ENDPOINT"`
	AccessKey string `env:"ACCESS_KEY"`
	SecretKey string `env:"SECRET_KEY"`
	Region    string `env:"REGION"`
}

type S3Config struct {
	AccessKey  string `env:"ACCESS_KEY"`
	SecretKey  string `env:"SECRET_KEY"`
	BucketName string `env:"BUCKET_NAME"`
	Region     string `env:"REGION"`
}
