.PHONY: fmt lint test race integration coverage build compose-up compose-down

fmt:
	test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*'))"
lint:
	golangci-lint run ./...
test:
	go test ./...
race:
	go test -race ./...
integration:
	go test -tags=integration ./tests/integration
coverage:
	go test ./internal/domain ./internal/service -cover
build:
	go build ./cmd/api ./cmd/worker
compose-up:
	docker compose up --build -d --wait
compose-down:
	docker compose down
