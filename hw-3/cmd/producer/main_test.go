package main

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestInvalidConfig(t *testing.T) {
	t.Setenv("POD_ID", "1")
	t.Setenv("KAFKA_BROKERS", "localhost:19092")
	t.Setenv("TARGET_RPS", "50")
	t.Setenv("KEY_MODE", "user_id")

	for _, tc := range []struct{ key, value string }{
		{"POD_ID", ""},
		{"KAFKA_BROKERS", ""},
		{"TARGET_RPS", "0"},
		{"TARGET_RPS", "-1"},
		{"TARGET_RPS", "abc"},
		{"KEY_MODE", "random"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := configFromEnv(); !errors.Is(err, os.ErrInvalid) || !strings.Contains(err.Error(), tc.key) {
				t.Fatal(err)
			}
		})
	}
}
