package main

import "testing"

func TestParse(t *testing.T) {
	kind, amount, ok := parse("1,2,purchase,2026-09-01T00:00:00Z,123")
	if !ok || kind != "purchase" || amount != 123 {
		t.Fatal(kind, amount, ok)
	}
	for _, line := range []string{
		"1000",
		"1,2,,2026-09-01T00:00:00Z,123",
		"1,2,  ,2026-09-01T00:00:00Z,123",
		"1,2,add\tto_cart,2026-09-01T00:00:00Z,123",
		"1,x,view,2026-09-01T00:00:00Z,0",
		"1,2,view,2026-09-01,0",
		"1,2,view,2026-09-01T00:00:00Z,x",
	} {
		if _, _, valid := parse(line); valid {
			t.Fatal(line)
		}
	}
}
