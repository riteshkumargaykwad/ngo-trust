.PHONY: run build test test-integration vet lint tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

vet:
	go vet ./...

test:
	go test ./...

# needs a running PostgreSQL: DATABASE_URL=postgres://... make test-integration
test-integration:
	go test -tags integration ./tests/integration/...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy
