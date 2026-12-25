#!/usr/bin/env bash
set -euo pipefail

for attempt in {1..30}; do
    if hdfs dfsadmin -report -live | grep -q 'Live datanodes (3)'; then
        hdfs dfsadmin -safemode wait
        hdfs dfs -mkdir -p /events
        if ! hdfs dfs -test -e /events/events.csv; then
            generator | hdfs dfs -put -f - /events/events.tmp
            hdfs dfs -mv /events/events.tmp /events/events.csv
        fi
        exit 0
    fi
    sleep 2
done
exit 1
