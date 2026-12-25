package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	if err := reduce(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func reduce(input io.Reader, output io.Writer) error {
	type total struct{ count, sum int64 }
	totals := make(map[string]total)
	in := bufio.NewScanner(input)
	for in.Scan() {
		fields := strings.Split(in.Text(), "\t")
		if len(fields) != 3 || fields[0] == "" {
			return strconv.ErrSyntax
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return err
		}
		amount, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return err
		}
		t := totals[fields[0]]
		totals[fields[0]] = total{t.count + n, t.sum + amount}
	}
	if err := in.Err(); err != nil {
		return err
	}
	for _, kind := range slices.Sorted(maps.Keys(totals)) {
		t := totals[kind]
		if _, err := fmt.Fprintf(output, "%s\t%d\t%d\n", kind, t.count, t.sum); err != nil {
			return err
		}
	}

	return nil
}
