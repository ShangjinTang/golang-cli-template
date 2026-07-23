.PHONY: build test test-race vet lint fmt-check tidy-check clean

VERSION ?= dev
COMMIT ?= none
DATE ?= unknown
LDFLAGS := -X github.com/ShangjinTang/golang-cli-template/internal/version.Version=$(VERSION) -X github.com/ShangjinTang/golang-cli-template/internal/version.Commit=$(COMMIT) -X github.com/ShangjinTang/golang-cli-template/internal/version.Date=$(DATE)

build:
	go build -ldflags "$(LDFLAGS)" ./cmd/golang-cli-template

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

lint:
	golangci-lint run

fmt-check:
	test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*'))"

tidy-check:
	go mod tidy -diff

clean:
	go clean
