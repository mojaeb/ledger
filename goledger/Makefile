.PHONY: migrate seed run image dev

migrate:
	go run ./cmd/db migrate

seed:
	go run ./cmd/db seed

run:
	go run ./api-server.go

image:
	docker build -t goledger:local .

dev:
	docker compose -f docker-compose.dev.yml up --build
