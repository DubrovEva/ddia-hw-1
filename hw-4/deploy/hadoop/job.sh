#!/usr/bin/env bash
set -euo pipefail

args=(-mapper /usr/local/bin/mapper -reducer /usr/local/bin/reducer)
case "$1" in
    plain) ;;
    combined) args+=(-combiner /usr/local/bin/reducer) ;;
    *) exit 2 ;;
esac

out="/results/$1-$(date +%s)"
hadoop jar /opt/hadoop/share/hadoop/tools/lib/hadoop-streaming-*.jar \
    -D mapreduce.job.reduces=1 \
    -input /events/events.csv -output "$out" \
    "${args[@]}"
hdfs dfs -cat "$out/part-*"
