package producer

import (
	"encoding/json"
	"testing"

	"ddia/hw3/internal/models"
)

func TestRecord(t *testing.T) {
	e := NewGenerator("1", 1).Next()
	e.Payload.Poison = true
	for _, mode := range []string{"user_id", "none"} {
		r, err := record(e, mode)
		if err != nil {
			t.Fatal(err)
		}
		if r.Topic != "events" || mode == "user_id" && string(r.Key) != e.UserID || mode == "none" && r.Key != nil {
			t.Fatalf("mode=%s topic=%s key=%q", mode, r.Topic, r.Key)
		}

		var got models.Event
		if err := json.Unmarshal(r.Value, &got); err != nil {
			t.Fatal(err)
		}
		if got != e {
			t.Fatalf("%+v != %+v", got, e)
		}
	}
}
