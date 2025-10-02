package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"

	"github.com/ffokildam/S3/internal/adapter/minio"
	"github.com/ffokildam/S3/internal/infrastructure/log"
)

type Service struct {
	client minioclient.Client
}

func NewService(client minioclient.Client) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) PutImage(ctx context.Context, path string) error {
	l := log.FromContext(ctx)

	file, err := os.Open(path)
	if err != nil {
		l.Errorf("failed to open file: %v", err)
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	src, _, err := image.Decode(file)
	if err != nil {
		l.Errorf("failed to decode image: %v", err)
		return fmt.Errorf("failed to decode image: %w", err)
	}

	var buf bytes.Buffer

	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 75}); err != nil {
		l.Errorf("failed to encode image: %v", err)
		return fmt.Errorf("failed to encode image: %w", err)
	}

	filename := filepath.Base(path)
	filename = filename[:len(filename)-len(filepath.Ext(filename))] + ".jpg"

	err = s.client.PutObject(ctx, filename, bytes.NewReader(buf.Bytes()))
	if err != nil {
		l.Errorf("failed to put object into minio: %v", err)
		return fmt.Errorf("failed to put object into minio: %w", err)
	}

	return nil
}

func (s *Service) GetImage(ctx context.Context, filename, filepath string) error {
	l := log.FromContext(ctx)

	err := s.client.FGetObject(ctx, filename, filepath)
	if err != nil {
		l.Errorf("failed to get object from minio: %v", err)
		return fmt.Errorf("failed to get object from minio: %w", err)
	}

	return nil
}
