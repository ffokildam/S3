package run

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ffokildam/S3/internal/config"
	"github.com/ffokildam/S3/internal/infrastructure/log"
	"github.com/ffokildam/S3/internal/infrastructure/minio"
	"github.com/ffokildam/S3/internal/service"
	"go.uber.org/zap"
)

var defaultLevel = zap.NewAtomicLevelAt(zap.InfoLevel)

func Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	l := log.New(defaultLevel, os.Stdout)
	ctx = log.WithLogger(ctx, l)

	conf, err := config.New()
	if err != nil {
		l.Errorf("appRun: error loading config: %v", err)
		return fmt.Errorf("appRun: %w", err)
	}

	cl, err := minio.NewMinioClient(ctx, conf.S3)
	if err != nil {
		l.Errorf("appRun: error creating minio client: %v", err)
		return fmt.Errorf("appRun: %w", err)
	}

	serv := service.NewService(*cl)

	err = serv.PutImage(ctx, "uploads/aaa.png")
	if err != nil {
		l.Errorf("appRun: error uploading image: %v", err)
		return fmt.Errorf("appRun: %w", err)
	}

	err = serv.GetImage(ctx, "aaa.jpg", "downloads/out.jpg")
	if err != nil {
		l.Errorf("appRun: error downloading image: %v", err)
		return fmt.Errorf("appRun: %w", err)
	}

	return nil
}
