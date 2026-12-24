package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"ddia/hw3/internal/producer"
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := configFromEnv()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return producer.Run(ctx, cfg)
}

func configFromEnv() (producer.Config, error) {
	var cfg producer.Config
	cfg.PodID = os.Getenv("POD_ID")
	if cfg.PodID == "" {
		return cfg, fmt.Errorf("POD_ID: %w", os.ErrInvalid)
	}
	for broker := range strings.SplitSeq(os.Getenv("KAFKA_BROKERS"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			cfg.Brokers = append(cfg.Brokers, broker)
		}
	}
	if len(cfg.Brokers) == 0 {
		return cfg, fmt.Errorf("KAFKA_BROKERS: %w", os.ErrInvalid)
	}
	rps, err := strconv.Atoi(os.Getenv("TARGET_RPS"))
	if err != nil || rps <= 0 {
		return cfg, fmt.Errorf("TARGET_RPS: %w", os.ErrInvalid)
	}
	cfg.TargetRPS = rps
	cfg.KeyMode = os.Getenv("KEY_MODE")
	if cfg.KeyMode == "" {
		cfg.KeyMode = "user_id"
	}
	if cfg.KeyMode != "user_id" && cfg.KeyMode != "none" {
		return cfg, fmt.Errorf("KEY_MODE: %w", os.ErrInvalid)
	}

	return cfg, nil
}
