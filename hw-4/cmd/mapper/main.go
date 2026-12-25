package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	var bad int
	for in.Scan() {
		kind, amount, ok := parse(in.Text())
		if !ok {
			bad++

			continue
		}
		_, _ = fmt.Fprintf(out, "%s\t1\t%d\n", kind, amount)
	}
	if err := in.Err(); err != nil {
		log.Fatal(err)
	}
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "reporter:counter:Events,BadRows,%d\n", bad)
}

func parse(line string) (string, int64, bool) {
	fields := strings.Split(line, ",")
	if len(fields) != 5 || strings.TrimSpace(fields[2]) == "" || strings.ContainsAny(fields[2], "\t\r") {
		return "", 0, false
	}
	id, idErr := strconv.ParseUint(fields[0], 10, 64)
	user, userErr := strconv.ParseUint(fields[1], 10, 64)
	_, timeErr := time.Parse(time.RFC3339, fields[3])
	amount, amountErr := strconv.ParseInt(fields[4], 10, 64)

	return fields[2], amount, idErr == nil && id > 0 && userErr == nil && user > 0 && timeErr == nil && amountErr == nil
}
