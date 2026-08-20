.PHONY: build run test docker

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -v ./...

docker:
	docker-compose up --build
