package producer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"ddia/hw3/internal/models"
)

const maxBufferedRecords = 10000

type Config struct {
	PodID     string
	Brokers   []string
	TargetRPS int
	KeyMode   string
}

func Run(ctx context.Context, cfg Config) error {
	clientID := "producer-" + cfg.PodID
	client, err := kgo.NewClient(
		kgo.ClientID(clientID),
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordPartitioner(kgo.StickyKeyPartitioner(nil)),
		kgo.MaxBufferedRecords(maxBufferedRecords),
	)
	if err != nil {
		return err
	}
	defer client.Close()

	deliveryCtx, fail := context.WithCancelCause(context.Background())
	defer fail(nil)
	onDelivery := func(r *kgo.Record, err error) {
		if err != nil {
			slog.Error(err.Error(), "pod_id", cfg.PodID, "topic", r.Topic, "partition", r.Partition)
			fail(err)
		}
	}

	g := NewGenerator(cfg.PodID, rand.Uint64())
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()

	var sent int64
	start := time.Now()
	for ctx.Err() == nil && deliveryCtx.Err() == nil {
		now := <-tick.C
		due := int64(now.Sub(start).Seconds() * float64(cfg.TargetRPS))
		for sent < due && ctx.Err() == nil && deliveryCtx.Err() == nil {
			if client.BufferedProduceRecords() >= maxBufferedRecords {
				break
			}

			r, err := record(g.Next(), cfg.KeyMode)
			if err != nil {
				fail(err)

				break
			}

			client.Produce(context.Background(), r, onDelivery)
			sent++
		}
	}

	flushCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	flushErr := client.Flush(flushCtx)
	slog.Info(clientID, "sent", sent, "buffered", client.BufferedProduceRecords())

	return errors.Join(context.Cause(deliveryCtx), flushErr)
}

func record(e models.Event, keyMode string) (*kgo.Record, error) {
	value, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}

	r := &kgo.Record{Topic: "events", Value: value}
	if keyMode == "user_id" {
		r.Key = []byte(e.UserID)
	}

	return r, nil
}
