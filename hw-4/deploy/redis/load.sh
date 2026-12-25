#!/bin/sh
set -eu

redis-benchmark --csv -n 100000 -r 10000 ZADD leaderboard INCR 1 player:__rand_int__
redis-benchmark --csv -n 100000 ZREVRANGE leaderboard 0 9 WITHSCORES
redis-cli ZCARD leaderboard
redis-cli --raw ZREVRANGE leaderboard 0 9 WITHSCORES | paste - -
