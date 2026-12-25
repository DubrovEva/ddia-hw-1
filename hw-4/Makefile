.PHONY: up down secrets fsck plain combined hourly top quantiles load test vet lint

up: secrets
	docker compose up --build

down:
	docker compose down

secrets: secrets/default_password secrets/analyst_password secrets/02_users.sql

secrets/%_password:
	@mkdir -p -m 700 secrets
	@openssl rand -hex 32 > $@
	@chmod 644 $@

secrets/02_users.sql: deploy/clickhouse/02_users.sql secrets/analyst_password
	@hash=$$(tr -d '\n' < secrets/analyst_password | sha256sum | cut -d' ' -f1); \
	sed "s/@ANALYST_HASH@/$$hash/" $< > $@
	@chmod 644 $@

fsck:
	docker compose exec -T namenode hdfs fsck /events/events.csv -files -blocks -locations

plain combined:
	docker compose run --rm --no-deps -T hdfs-init bash /scripts/job.sh $@

hourly top quantiles:
	@docker compose exec -T clickhouse sh -c 'CLICKHOUSE_PASSWORD=$$(cat /run/secrets/analyst_password) \
		clickhouse-client --user analyst_ro --format PrettyCompactMonoBlock' < deploy/clickhouse/$@.sql

load:
	docker compose exec -T redis sh /load.sh

test:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...
