.PHONY: run test test-cover migrate-up migrate-down docker-up lint

run:
	go run ./cmd/api

test:
	go test ./...

test-cover:
	go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

docker-up:
	docker-compose up --build

lint:
	golangci-lint run ./...
