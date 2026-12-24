.PHONY: run build test tidy docker-up docker-down format vet migrate-up migrate-down

run:
	go run ./cmd/api

build:
	go build -o bin/restaurant-api ./cmd/api

test:
	go test ./... -v

test-cover:
	go test ./... -cover

tidy:
	go mod tidy

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

format:
	go fmt ./...

vet:
	go vet ./...

migrate-up:
	migrate -path database/migrations -database "postgres://postgres:postgres@localhost:5432/restaurant_management?sslmode=disable" up

migrate-down:
	migrate -path database/migrations -database "postgres://postgres:postgres@localhost:5432/restaurant_management?sslmode=disable" down 1
