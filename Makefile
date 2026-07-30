.PHONY: tidy fmt vet test build run docker-up docker-down

tidy:
	go mod tidy

fmt:
	gofmt -w ./cmd ./internal

vet:
	go vet ./...

test:
	go test -race ./...

build:
	mkdir -p bin
	go build -o bin/queueflow ./cmd/queueflow

run:
	docker compose up --build

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

reset:
	docker compose down -v
