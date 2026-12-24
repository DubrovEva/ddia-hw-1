package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"ddia/hw3/internal/consumer"
	"ddia/hw3/internal/env"
	"ddia/hw3/internal/sink"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	brokers, err := env.Brokers()
	if err != nil {
		return err
	}
	podID, err := strconv.Atoi(os.Getenv("POD_ID"))
	if err != nil || podID <= 0 {
		return fmt.Errorf("POD_ID: %w", os.ErrInvalid)
	}
	delay, err := time.ParseDuration(os.Getenv("PROCESSING_DELAY_MS") + "ms")
	if err != nil || delay < 0 {
		return fmt.Errorf("PROCESSING_DELAY_MS: %w", os.ErrInvalid)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sink.Open(ctx)
	if err != nil {
		return err
	}
	defer db.Close()

	return consumer.Run(ctx, db, consumer.Config{PodID: podID, Brokers: brokers, Delay: delay})
}
