VERSION ?= dev
COMMIT ?= unknown
BUILD_DATE ?= unknown

check:
	go test ./...
	go vet ./...
	go test -race ./...
fmt:
	test -z "$$(gofmt -l .)"
build:
	go build -ldflags="-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(BUILD_DATE)" ./cmd/service
