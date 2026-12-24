package env

import (
	"fmt"
	"os"
	"strings"
)

func Brokers() ([]string, error) {
	var brokers []string
	for broker := range strings.SplitSeq(os.Getenv("KAFKA_BROKERS"), ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	if len(brokers) == 0 {
		return nil, fmt.Errorf("KAFKA_BROKERS: %w", os.ErrInvalid)
	}

	return brokers, nil
}
