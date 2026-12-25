package main

import (
	"strings"
	"testing"
)

func TestCombiner(t *testing.T) {
	run := func(s string) string {
		t.Helper()
		var out strings.Builder
		if err := reduce(strings.NewReader(s), &out); err != nil {
			t.Fatal(err)
		}

		return out.String()
	}
	first := "click\t1\t0\npurchase\t1\t3000000000\npurchase\t1\t30\n"
	second := "purchase\t1\t40\n"
	want := "click\t1\t0\npurchase\t3\t3000000070\n"
	if run("") != "" || run(first+second) != want || run(run(first)+run(second)) != want {
		t.Fatal(run(first + second))
	}
}
