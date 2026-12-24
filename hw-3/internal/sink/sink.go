package sink

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig("")
	if err != nil {
		return nil, err
	}
	password, err := os.ReadFile(os.Getenv("POSTGRES_PASSWORD_FILE"))
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.Password = strings.TrimSpace(string(password))
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second

	return pgxpool.NewWithConfig(ctx, cfg)
}

type Record struct {
	EventID   string
	UserID    string
	Seq       int64
	PodID     int
	Topic     string
	Partition int32
	Offset    int64
}

func Write(ctx context.Context, db *pgxpool.Pool, r Record) error {
	const query = `
		INSERT INTO processed_events (event_id, user_id, seq, pod_id, topic, partition_id, kafka_offset)
		SELECT $1, $2, $3, $4, $5, $6, $7
		FROM pg_advisory_xact_lock(hashtextextended($2, 0))
		ON CONFLICT (event_id) DO UPDATE SET duplicates = processed_events.duplicates + 1`

	_, err := db.Exec(ctx, query, r.EventID, r.UserID, r.Seq, r.PodID, r.Topic, r.Partition, r.Offset)

	return err
}
