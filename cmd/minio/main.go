package main

import (
	"context"
	"log"

	"github.com/ffokildam/S3/internal/run"
)

func main() {
	ctx := context.Background()

	if err := run.Run(ctx); err != nil {
		log.Fatalf("appRun error: %v", err)
	}
}
