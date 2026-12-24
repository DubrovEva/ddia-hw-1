package consumer

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"

	"ddia/hw3/internal/sink"
)

type Config struct {
	PodID   int
	Brokers []string
	Delay   time.Duration
}

func Run(ctx context.Context, db *pgxpool.Pool, cfg Config) error {
	id := "consumer-" + strconv.Itoa(cfg.PodID)
	first := make(map[int32]bool)
	client, err := kgo.NewClient(
		kgo.ClientID(id),
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ConsumerGroup("events-processor"),
		kgo.ConsumeTopics("events"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
		kgo.SessionTimeout(12*time.Second),
		kgo.FetchMinBytes(8192),
		kgo.FetchMaxWait(250*time.Millisecond),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(10*time.Second),
		kgo.AllowIdempotentProduceCancellation(),
		kgo.OnPartitionsAssigned(func(_ context.Context, _ *kgo.Client, parts map[string][]int32) {
			for _, partition := range parts["events"] {
				first[partition] = true
			}
			if len(parts["events"]) > 0 {
				slog.Info(id, "assigned", parts["events"])
			}
		}),
		kgo.OnPartitionsRevoked(func(_ context.Context, _ *kgo.Client, parts map[string][]int32) {
			if len(parts["events"]) > 0 {
				slog.Info(id, "revoked", parts["events"])
			}
		}),
		kgo.OnPartitionsLost(func(_ context.Context, _ *kgo.Client, parts map[string][]int32) {
			slog.Warn(id, "lost", parts["events"])
		}),
	)
	if err != nil {
		return err
	}
	defer client.CloseAllowingRebalance()

	p := processor{
		podID: cfg.PodID,
		delay: cfg.Delay,
		write: func(ctx context.Context, r sink.Record) error {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			return sink.Write(ctx, db, r)
		},
		publish: func(ctx context.Context, r *kgo.Record) error {
			return client.ProduceSync(ctx, r).FirstErr()
		},
	}

	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 32)
		if ctx.Err() != nil {
			return nil
		}
		if err := fetches.Err(); err != nil {
			return err
		}
		records := fetches.Records()
		for _, r := range records {
			if first[r.Partition] {
				slog.Info(id, "partition", r.Partition, "start_offset", r.Offset)
				delete(first, r.Partition)
			}
		}

		done, processErr := p.process(ctx, records)
		commitErr := commit(client, records[:done])
		client.AllowRebalance()
		if errors.Is(processErr, context.Canceled) && ctx.Err() != nil {
			return commitErr
		}
		if processErr != nil || commitErr != nil {
			return errors.Join(processErr, commitErr)
		}
	}

	return nil
}

func commit(client *kgo.Client, records []*kgo.Record) error {
	if len(records) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return client.CommitRecords(ctx, records...)
}
