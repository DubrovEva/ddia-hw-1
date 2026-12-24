package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"ddia/hw3/internal/env"
	"ddia/hw3/internal/sink"
	"ddia/hw3/internal/verify"
)

func main() {
	now := time.Now().In(time.FixedZone("MSK", 3*60*60))
	fmt.Printf("%s | %s\n", os.Getenv("GITHUB_LOGIN"), now.Format(time.RFC3339))

	report, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("users=%d sink=%d dlt=%d\n", report.Users, report.Sink, report.DLT)
	fmt.Printf("missing=%d duplicates=%d order_violations=%d\n", report.Missing, report.Duplicates, report.OrderViolations)
	for _, gap := range report.Gaps {
		fmt.Printf("user_id=%s seq=%d", gap.UserID, gap.From)
		if gap.From != gap.To {
			fmt.Printf("-%d", gap.To)
		}
		fmt.Println()
	}
	if report.Missing > 0 {
		os.Exit(1)
	}
}

func run() (verify.Report, error) {
	brokers, err := env.Brokers()
	if err != nil {
		return verify.Report{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, err := sink.Open(ctx)
	if err != nil {
		return verify.Report{}, err
	}
	defer db.Close()

	return verify.Run(ctx, db, brokers)
}
