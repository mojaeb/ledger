.PHONY: run tidy build migrate-legacy

run:
	go run .

tidy:
	go mod tidy

build:
	go build -o darikcloud.exe .

migrate-legacy:
	go run . -migrate-legacy
