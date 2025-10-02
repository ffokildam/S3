package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	S3 S3Config
}

type S3Config struct {
	User       string `env:"MINIO_ROOT_USER" envDefault:""`
	Password   string `env:"MINIO_ROOT_PASSWORD" envDefault:""`
	Host       string `env:"MINIO_HOST" envDefault:""`
	Port       string `env:"MINIO_PORT" envDefault:""`
	BucketName string `env:"MINIO_BUCKET_NAME" envDefault:""`
}

func New() (AppConfig, error) {
	var cfg AppConfig

	_ = godotenv.Load()

	err := env.Parse(&cfg)
	if err != nil {
		return AppConfig{}, fmt.Errorf("error parsing config: %w", err)
	}

	return cfg, nil
}
