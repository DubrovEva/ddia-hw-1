package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"

	"ddia/hw3/internal/models"
)

func Run(ctx context.Context, db *pgxpool.Pool, brokers []string) (Report, error) {
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		return Report{}, err
	}
	defer client.Close()

	admin := kadm.NewClient(client)
	ends, err := endOffsets(ctx, admin, "events")
	if err != nil {
		return Report{}, err
	}
	if err := waitForGroup(ctx, admin, ends); err != nil {
		return Report{}, err
	}

	c := newCheck()
	if err := c.readSink(ctx, db, ends); err != nil {
		return Report{}, err
	}
	dlt, err := endOffsets(ctx, admin, "events.dlt")
	if err != nil {
		return Report{}, err
	}
	err = readTopic(ctx, client, "events.dlt", dlt, func(r *kgo.Record, e models.Event) error {
		partition, offset, err := originalPosition(r)
		if err != nil {
			return err
		}
		if offset < ends[partition] {
			c.rejected(e.EventID, e.UserID, e.Seq)
		}

		return nil
	})
	if err != nil {
		return Report{}, err
	}

	var total int64
	for _, end := range ends {
		total += end
	}
	if c.report.Sink+c.report.DLT < total {
		err = readTopic(ctx, client, "events", ends, func(_ *kgo.Record, e models.Event) error {
			u := c.user(e.UserID)
			u.maxSeq = max(u.maxSeq, e.Seq)

			return nil
		})
		if err != nil {
			return Report{}, err
		}
	}

	return c.result(), nil
}

func (c *check) readSink(ctx context.Context, db *pgxpool.Pool, ends map[int32]int64) error {
	rows, err := db.Query(ctx, `
		SELECT user_id, seq, duplicates, partition_id, kafka_offset
		FROM processed_events WHERE topic = 'events' ORDER BY write_id`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var user string
		var partition int32
		var seq, duplicates, offset int64
		if err := rows.Scan(&user, &seq, &duplicates, &partition, &offset); err != nil {
			return err
		}
		if offset < ends[partition] {
			c.stored(user, seq, duplicates)
		}
	}

	return rows.Err()
}

func endOffsets(ctx context.Context, admin *kadm.Client, topic string) (map[int32]int64, error) {
	listed, err := admin.ListEndOffsets(ctx, topic)
	if err != nil {
		return nil, err
	}
	ends := make(map[int32]int64)
	for partition, end := range listed[topic] {
		ends[partition] = end.Offset
	}

	return ends, listed.Error()
}

func waitForGroup(ctx context.Context, admin *kadm.Client, ends map[int32]int64) error {
	for {
		offsets, err := admin.FetchOffsets(ctx, "events-processor")
		if err != nil {
			return err
		}
		if err := offsets.Error(); err != nil {
			return err
		}
		var lag int64
		for partition, end := range ends {
			lag += max(0, end-offsets["events"][partition].At)
		}
		if lag == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("events-processor lag=%d: %w", lag, ctx.Err())
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func readTopic(ctx context.Context, client *kgo.Client, topic string, ends map[int32]int64, visit func(*kgo.Record, models.Event) error) error {
	starts, err := kadm.NewClient(client).ListStartOffsets(ctx, topic)
	if err != nil {
		return err
	}
	if err := starts.Error(); err != nil {
		return err
	}
	pending := make(map[int32]kgo.Offset)
	for partition, end := range ends {
		if start := starts[topic][partition].Offset; start < end {
			pending[partition] = kgo.NewOffset().At(start)
		}
	}
	client.AddConsumePartitions(map[string]map[int32]kgo.Offset{topic: pending})
	for len(pending) > 0 {
		fetches := client.PollFetches(ctx)
		if err := fetches.Err(); err != nil {
			return err
		}
		for r := range fetches.RecordsAll() {
			if _, ok := pending[r.Partition]; r.Topic != topic || !ok {
				continue
			}
			end := ends[r.Partition]
			if r.Offset+1 >= end {
				delete(pending, r.Partition)
			}
			if r.Offset >= end {
				continue
			}

			var e models.Event
			if err := json.Unmarshal(r.Value, &e); err != nil {
				return fmt.Errorf("%s[%d]@%d: %w", topic, r.Partition, r.Offset, err)
			}
			if e.UserID == "" || e.EventID == "" || e.Seq < 1 {
				return fmt.Errorf("%s[%d]@%d: %w", topic, r.Partition, r.Offset, os.ErrInvalid)
			}
			if err := visit(r, e); err != nil {
				return err
			}
		}
	}

	return nil
}

func originalPosition(r *kgo.Record) (int32, int64, error) {
	var partition, offset string
	for _, h := range r.Headers {
		switch h.Key {
		case "original_partition":
			partition = string(h.Value)
		case "original_offset":
			offset = string(h.Value)
		}
	}
	p, err := strconv.ParseInt(partition, 10, 32)
	if err != nil {
		return 0, 0, err
	}
	o, err := strconv.ParseInt(offset, 10, 64)

	return int32(p), o, err
}
