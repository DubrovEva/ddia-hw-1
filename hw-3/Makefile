.PHONY: up down secrets topics consumers verify test test-sink vet lint

POSTGRES_PASSWORD_FILE := secrets/postgres_password

up: secrets
	docker compose up --build

down:
	docker compose down

secrets: $(POSTGRES_PASSWORD_FILE)

$(POSTGRES_PASSWORD_FILE):
	@mkdir -p -m 700 $(@D)
	@openssl rand -hex 32 > $@
	@chmod 644 $@

topics:
	docker compose exec -T kafka-1 /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka-1:9092 --describe --exclude-internal

consumers:
	docker compose exec -T kafka-1 /opt/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka-1:9092 --describe --group events-processor

verify:
	@./verify

test:
	go test -race ./...

test-sink:
	@set -eu; \
	export PGPASSWORD=$$(openssl rand -hex 32); \
	id=$$(docker run -d --rm -p 127.0.0.1::5432 -e POSTGRES_PASSWORD="$$PGPASSWORD" \
		-v "$(CURDIR)/deploy/postgres/init.sql:/docker-entrypoint-initdb.d/init.sql:ro" postgres:17-alpine); \
	trap 'docker stop "$$id" >/dev/null' EXIT; \
	for attempt in $$(seq 30); do \
		docker exec "$$id" pg_isready -q -h 127.0.0.1 -U postgres && break; \
		if [ "$$attempt" = 30 ]; then docker logs "$$id"; exit 1; fi; \
		sleep 1; \
	done; \
	TEST_DATABASE_URL="postgres://postgres@$$(docker port "$$id" 5432/tcp)/postgres?sslmode=disable" \
		go test -race -count=1 -timeout=30s ./internal/sink

vet:
	go vet ./...

lint:
	golangci-lint run ./...
