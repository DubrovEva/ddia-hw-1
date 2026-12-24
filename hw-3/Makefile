.PHONY: up down secrets topics test vet lint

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

test:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...
