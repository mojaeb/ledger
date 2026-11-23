.PHONY: migrate seed run

migrate:
	go run ./cmd/db migrate

seed:
	go run ./cmd/db seed

run:
	go run ./api-server.go
