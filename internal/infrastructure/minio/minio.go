package minio

import (
	"context"
	"fmt"

	minioclient "github.com/ffokildam/S3/internal/adapter/minio"
	"github.com/ffokildam/S3/internal/config"
	"github.com/ffokildam/S3/internal/infrastructure/log"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"
)

func NewMinioClient(ctx context.Context, conf config.S3Config) (*minioclient.Client, error) {
	l := log.FromContext(ctx)

	endpoint := fmt.Sprintf("%s:%s", conf.Host, conf.Port)

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(
			conf.User,
			conf.Password,
			"",
		),
	})
	if err != nil {
		l.Errorf("minio client connection error: %v", zap.Error(err))
		return nil, fmt.Errorf("minio client connection error: %w", err)
	}

	l.Infof("Successfully created minio client.")

	err = minioClient.MakeBucket(ctx, conf.BucketName, minio.MakeBucketOptions{})
	if err != nil {
		exists, errBucketExists := minioClient.BucketExists(ctx, conf.BucketName)
		if errBucketExists == nil && exists {
			l.Infof("Bucket %s already exists, skipping...", conf.BucketName)
		} else {
			l.Errorf("Failed to create bucket %s: %v", conf.BucketName, err)
		}
	} else {
		l.Infof("Successfully created %s\n", conf.BucketName)
	}

	cl := minioclient.NewMinioClient(minioClient, conf.BucketName)

	return cl, nil
}
