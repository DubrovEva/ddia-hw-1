package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"time"
)

func main() {
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	rnd := rand.New(rand.NewPCG(1, 2))
	types := [...]string{"view", "click", "add_to_cart", "purchase", "refund"}
	start := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	for id := 1; id <= 5_000_000; id++ {
		if id%1000 == 0 {
			_, _ = fmt.Fprintln(out, id)

			continue
		}

		kind := types[rnd.IntN(len(types))]
		amount := 0
		if kind != "view" && kind != "click" {
			amount = 1 + rnd.IntN(10_000)
		}
		ts := start.Add(time.Duration(id) * time.Second)
		_, _ = fmt.Fprintf(out, "%d,%d,%s,%s,%d\n", id, 1+rnd.IntN(100_000), kind, ts.Format(time.RFC3339), amount)
	}
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}
}
