CREATE TABLE IF NOT EXISTS processed_events (
    event_id uuid PRIMARY KEY,
    user_id text NOT NULL,
    seq bigint NOT NULL CHECK (seq > 0),
    pod_id integer NOT NULL,
    topic text NOT NULL,
    partition_id integer NOT NULL,
    kafka_offset bigint NOT NULL,
    write_id bigint GENERATED ALWAYS AS IDENTITY,
    duplicates bigint NOT NULL DEFAULT 0
);
