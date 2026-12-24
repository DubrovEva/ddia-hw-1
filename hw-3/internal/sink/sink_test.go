package sink

import (
	"context"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.SkipNow()
	}
	db, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	return db
}

func TestWritePreservesFirstDelivery(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	first := Record{
		EventID: uuid.NewString(), UserID: uuid.NewString(), Seq: 2,
		PodID: 1, Topic: "events", Partition: 2, Offset: 1 << 33,
	}
	second := first
	second.EventID, second.Seq, second.Partition = uuid.NewString(), 1, 0
	retry := first
	retry.PodID, retry.Offset = 3, 42

	for _, r := range []Record{first, second, retry} {
		if err := Write(ctx, db, r); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := db.Query(ctx, `
		SELECT event_id, user_id, seq, pod_id, topic, partition_id, kafka_offset, duplicates
		FROM processed_events WHERE user_id = $1 ORDER BY write_id`, first.UserID)
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		Record
		Duplicates int64
	}
	got, err := pgx.CollectRows(rows, pgx.RowToStructByPos[result])
	if err != nil {
		t.Fatal(err)
	}
	want := []result{{first, 1}, {second, 0}}
	if !slices.Equal(got, want) {
		t.Fatalf("%+v != %+v", got, want)
	}
}

func TestConcurrentWrite(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	r := Record{EventID: uuid.NewString(), UserID: uuid.NewString(), Seq: 1, Topic: "events"}

	const deliveries = 30
	var wg sync.WaitGroup
	for i := range deliveries {
		wg.Go(func() {
			delivery := r
			delivery.PodID = i%3 + 1
			if err := Write(ctx, db, delivery); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	var count, duplicates int64
	err := db.QueryRow(ctx, `
		SELECT count(*), sum(duplicates) FROM processed_events WHERE event_id = $1`,
		r.EventID).Scan(&count, &duplicates)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || duplicates != deliveries-1 {
		t.Fatalf("count=%d duplicates=%d", count, duplicates)
	}
}

func TestWriteErrors(t *testing.T) {
	db := testDB(t)
	r := Record{EventID: uuid.NewString(), UserID: uuid.NewString(), PodID: 1, Topic: "events"}
	if err := Write(t.Context(), db, r); err == nil {
		t.Fatal(r)
	}

	r.Seq = 1
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Write(ctx, db, r); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
