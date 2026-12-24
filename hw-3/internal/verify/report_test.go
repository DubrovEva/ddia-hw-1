package verify

import (
	"slices"
	"testing"
)

func TestEmpty(t *testing.T) {
	r := newCheck().result()
	if r.Users != 0 || r.Sink != 0 || r.DLT != 0 || r.Missing != 0 || len(r.Gaps) != 0 {
		t.Fatal(r)
	}
}

func TestDLTFillsGaps(t *testing.T) {
	c := newCheck()
	c.stored("a", 1, 2)
	c.stored("a", 3, 0)
	c.rejected("x", "a", 2)
	c.rejected("x", "a", 2)
	c.rejected("y", "b", 1)

	r := c.result()
	if r.Users != 2 || r.Sink != 2 || r.DLT != 2 || r.Duplicates != 2 ||
		r.Missing != 0 || r.OrderViolations != 0 || len(r.Gaps) != 0 {
		t.Fatal(r)
	}
}

func TestGaps(t *testing.T) {
	c := newCheck()
	c.stored("b", 4, 0)
	c.stored("b", 6, 0)
	c.stored("a", 1, 0)
	c.rejected("x", "b", 2)
	c.user("a").maxSeq = 4
	c.user("c").maxSeq = 2

	r := c.result()
	want := []Gap{{"a", 2, 4}, {"b", 1, 1}, {"b", 3, 3}, {"b", 5, 5}, {"c", 1, 2}}
	if r.Missing != 8 || !slices.Equal(r.Gaps, want) {
		t.Fatal(r)
	}
}

func TestOrderViolations(t *testing.T) {
	c := newCheck()
	c.stored("a", 3, 0)
	c.stored("b", 1, 0)
	c.stored("a", 1, 0)
	c.stored("a", 2, 0)
	c.stored("a", 4, 1)
	c.rejected("x", "b", 3)
	c.stored("b", 2, 0)

	r := c.result()
	if r.OrderViolations != 2 || r.Missing != 0 || r.Duplicates != 1 {
		t.Fatal(r)
	}
}
