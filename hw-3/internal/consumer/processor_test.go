package consumer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"

	"ddia/hw3/internal/models"
	"ddia/hw3/internal/sink"
)

func eventRecord(t *testing.T, poison bool) *kgo.Record {
	t.Helper()

	e := models.Event{
		EventID: uuid.NewString(), UserID: "1", Seq: 2, Type: "purchase",
		ProducedAt: time.Now(), Payload: models.Payload{Poison: poison},
	}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}

	return &kgo.Record{Topic: "events", Partition: 2, Offset: 1 << 33, Key: []byte(e.UserID), Value: data}
}

func TestProcess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		poison, valid := eventRecord(t, true), eventRecord(t, false)
		valid.Offset++
		var saved sink.Record
		var dlt *kgo.Record
		start := time.Now()
		p := processor{
			podID: 3,
			delay: time.Second,
			write: func(_ context.Context, r sink.Record) error {
				saved = r

				return nil
			},
			publish: func(_ context.Context, r *kgo.Record) error {
				if elapsed := time.Since(start); elapsed != 3*time.Second {
					t.Fatal(elapsed)
				}
				dlt = r

				return nil
			},
		}

		done, err := p.process(t.Context(), []*kgo.Record{poison, valid})
		if err != nil || done != 2 || time.Since(start) != 4*time.Second {
			t.Fatal(done, err, time.Since(start))
		}
		var e models.Event
		if err := json.Unmarshal(valid.Value, &e); err != nil {
			t.Fatal(err)
		}
		want := sink.Record{
			EventID: e.EventID, UserID: e.UserID, Seq: e.Seq, PodID: 3,
			Topic: valid.Topic, Partition: valid.Partition, Offset: valid.Offset,
		}
		if saved != want {
			t.Fatalf("%+v != %+v", saved, want)
		}
		if dlt == nil || dlt.Topic != "events.dlt" || !bytes.Equal(dlt.Key, poison.Key) || !bytes.Equal(dlt.Value, poison.Value) {
			t.Fatal(dlt)
		}
		headers := make(map[string]string)
		for _, h := range dlt.Headers {
			headers[h.Key] = string(h.Value)
		}
		if headers["error"] != "payload.poison=true" || headers["original_topic"] != "events" ||
			headers["original_partition"] != "2" || headers["original_offset"] != "8589934592" {
			t.Fatal(headers)
		}
	})
}

func TestProcessStopsAtFailedDelivery(t *testing.T) {
	for _, poison := range []bool{false, true} {
		writes, publishes := 0, 0
		p := processor{
			write: func(context.Context, sink.Record) error {
				writes++
				if writes > 1 {
					return io.ErrClosedPipe
				}

				return nil
			},
			publish: func(context.Context, *kgo.Record) error {
				publishes++

				return io.ErrClosedPipe
			},
		}
		records := []*kgo.Record{eventRecord(t, false), eventRecord(t, poison), eventRecord(t, false)}
		done, err := p.process(t.Context(), records)
		if !errors.Is(err, io.ErrClosedPipe) || done != 1 || writes+publishes != 2 || (publishes == 1) != poison {
			t.Fatal(poison, done, err, writes, publishes)
		}
	}
}

func TestProcessCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
		defer cancel()
		p := processor{delay: time.Second}
		done, err := p.process(ctx, []*kgo.Record{eventRecord(t, true)})
		if done != 0 || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(done, err)
		}
	})
}
