package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"

	"ddia/hw3/internal/models"
	"ddia/hw3/internal/sink"
)

const attempts = 3

type processor struct {
	podID   int
	delay   time.Duration
	write   func(context.Context, sink.Record) error
	publish func(context.Context, *kgo.Record) error
}

func (p processor) process(ctx context.Context, records []*kgo.Record) (int, error) {
	for i, r := range records {
		if err := p.handle(ctx, r); err != nil {
			return i, err
		}
	}

	return len(records), nil
}

func (p processor) handle(ctx context.Context, r *kgo.Record) error {
	var err error
	for range attempts {
		if p.delay > 0 {
			select {
			case <-time.After(p.delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		var e models.Event
		err = decode(r.Value, &e)
		if err == nil {
			return p.write(ctx, sink.Record{
				EventID: e.EventID, UserID: e.UserID, Seq: e.Seq, PodID: p.podID,
				Topic: r.Topic, Partition: r.Partition, Offset: r.Offset,
			})
		}
	}

	return p.publish(ctx, &kgo.Record{
		Topic: "events.dlt",
		Key:   r.Key,
		Value: r.Value,
		Headers: []kgo.RecordHeader{
			{Key: "error", Value: []byte(err.Error())},
			{Key: "original_topic", Value: []byte(r.Topic)},
			{Key: "original_partition", Value: []byte(strconv.Itoa(int(r.Partition)))},
			{Key: "original_offset", Value: []byte(strconv.FormatInt(r.Offset, 10))},
		},
	})
}

func decode(data []byte, e *models.Event) error {
	if err := json.Unmarshal(data, e); err != nil {
		return err
	}
	if err := uuid.Validate(e.EventID); err != nil {
		return err
	}
	if e.UserID == "" || e.Seq <= 0 {
		return errors.New(`user_id="" || seq<=0`)
	}
	if e.Payload.Poison {
		return errors.New("payload.poison=true")
	}

	return nil
}
