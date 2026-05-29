.PHONY: test test-go test-python fmt lint build run docker-up docker-down

test: test-go test-python

test-go:
	go test ./...

test-python:
	python -m pytest tests/python

fmt:
	gofmt -w src/go tests/go
	python -m ruff format src tests

lint:
	go test ./...
	python -m ruff check src tests

build:
	go build ./src/go/cmd/collector

run:
	go run ./src/go/cmd/collector

docker-up:
	docker compose up --build

docker-down:
	docker compose down
