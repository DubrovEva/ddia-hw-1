package models

import "time"

type Event struct {
	EventID    string    `json:"event_id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"`
	Seq        int64     `json:"seq"`
	ProducedAt time.Time `json:"produced_at"`
	Payload    Payload   `json:"payload"`
}

type Payload struct {
	ProductID int  `json:"product_id"`
	Poison    bool `json:"poison,omitempty"`
}
