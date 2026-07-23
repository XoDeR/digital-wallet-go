.PHONY: run api worker migrate test tidy compose-up compose-down

api:
	go run ./cmd/api

worker:
	go run ./cmd/worker

migrate:
	go run ./cmd/migrate

test:
	go test ./...

tidy:
	go mod tidy

compose-up:
	docker compose up -d

compose-down:
	docker compose down
