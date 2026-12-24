package verify

import (
	"maps"
	"slices"
)

type Gap struct {
	UserID string
	From   int64
	To     int64
}

type Report struct {
	Users           int
	Sink            int64
	DLT             int64
	Missing         int64
	Duplicates      int64
	OrderViolations int64
	Gaps            []Gap
}

type sequence struct {
	values []int64
	maxSeq int64
}

type check struct {
	report Report
	users  map[string]*sequence
	dlt    map[string]bool
}

func newCheck() *check {
	return &check{users: make(map[string]*sequence), dlt: make(map[string]bool)}
}

func (c *check) user(id string) *sequence {
	if c.users[id] == nil {
		c.users[id] = new(sequence)
	}

	return c.users[id]
}

func (c *check) stored(userID string, seq, duplicates int64) {
	u := c.user(userID)
	if seq < u.maxSeq {
		c.report.OrderViolations++
	}
	u.maxSeq = max(u.maxSeq, seq)
	u.values = append(u.values, seq)
	c.report.Sink++
	c.report.Duplicates += duplicates
}

func (c *check) rejected(eventID, userID string, seq int64) {
	if c.dlt[eventID] {
		return
	}
	c.dlt[eventID] = true
	u := c.user(userID)
	u.values = append(u.values, seq)
	c.report.DLT++
}

func (c *check) result() Report {
	r := c.report
	r.Users = len(c.users)
	for _, id := range slices.Sorted(maps.Keys(c.users)) {
		u := c.users[id]
		slices.Sort(u.values)
		var prev int64
		for _, seq := range u.values {
			if seq-prev > 1 {
				r.Gaps = append(r.Gaps, Gap{id, prev + 1, seq - 1})
				r.Missing += seq - prev - 1
			}
			prev = seq
		}
		if u.maxSeq > prev {
			r.Gaps = append(r.Gaps, Gap{id, prev + 1, u.maxSeq})
			r.Missing += u.maxSeq - prev
		}
	}

	return r
}
