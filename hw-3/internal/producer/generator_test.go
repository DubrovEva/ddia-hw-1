package producer

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestGeneratorSequences(t *testing.T) {
	last := make(map[string]int64)
	ids := make(map[string]bool)
	for _, pod := range []string{"1", "2", "3", "1"} {
		g := NewGenerator(pod, 1)
		for range 500 {
			e := g.Next()
			if !strings.HasPrefix(e.UserID, pod+"-") || e.Seq != last[e.UserID]+1 {
				t.Fatalf("pod=%s user_id=%s seq=%d prev=%d", pod, e.UserID, e.Seq, last[e.UserID])
			}
			last[e.UserID] = e.Seq
			if uuid.Validate(e.EventID) != nil || ids[e.EventID] || e.ProducedAt.IsZero() {
				t.Fatalf("%+v", e)
			}
			ids[e.EventID] = true
		}
	}
}

func TestGeneratorDistribution(t *testing.T) {
	g := NewGenerator("1", 42)
	counts := make(map[string]int)
	poison := 0
	for range 10000 {
		e := g.Next()
		counts[e.Type]++
		if e.Payload.Poison {
			poison++
		}
	}
	if len(counts) != 3 || counts["page_view"] == 0 || counts["add_to_cart"] == 0 || counts["purchase"] == 0 {
		t.Fatal(counts)
	}
	if poison < 150 || poison > 250 {
		t.Fatalf("poison=%d/10000", poison)
	}
}
