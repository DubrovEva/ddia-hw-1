.PHONY: up down fsck test vet lint

up:
	docker compose up --build

down:
	docker compose down

fsck:
	docker compose exec -T namenode hdfs fsck /events/events.csv -files -blocks -locations

test:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

.PHONY: plain combined

plain combined:
	docker compose run --rm --no-deps -T hdfs-init bash /scripts/job.sh $@
