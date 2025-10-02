package minioclient

import (
	"context"
	"fmt"
	"io"

	"github.com/ffokildam/S3/internal/infrastructure/log"
	"github.com/minio/minio-go/v7"
)

type Client struct {
	client *minio.Client
	bucket string
}

func NewMinioClient(cl *minio.Client, bucket string) *Client {
	return &Client{cl, bucket}
}

func (c *Client) PutObject(ctx context.Context, objectName string, reader io.Reader) error {
	l := log.FromContext(ctx)

	info, err := c.client.PutObject(ctx, c.bucket, objectName, reader, -1, minio.PutObjectOptions{
		ContentType: "image/png",
	})
	if err != nil {
		l.Infof("failed to put object into s3: %v", err)
		return fmt.Errorf("put object into s3 error: %w", err)
	}

	l.Infof("successfully put object into s3: %v", info)

	return nil
}

func (c *Client) FGetObject(ctx context.Context, objectName string, filepath string) error {
	l := log.FromContext(ctx)

	err := c.client.FGetObject(ctx, c.bucket, objectName, filepath, minio.GetObjectOptions{})
	if err != nil {
		l.Infof("failed to get object from s3: object: %s, err: %v", objectName, err)
		return fmt.Errorf("failed to get object from s3: object: %s, err: %v", objectName, err)
	}

	l.Infof("successfully got object from s3: %v", filepath)

	return nil
}
