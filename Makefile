.PHONY: build install test fmt vet tidy check clean

BIN_DIR := bin
GOPATH_BIN := $(shell go env GOPATH)/bin

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/agent ./cmd/agent
	go build -o $(BIN_DIR)/server ./cmd/server

install:
	GOBIN="$(GOPATH_BIN)" go install ./cmd/agent ./cmd/server

test:
	go test ./... -race -count=1

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

check:
	$(MAKE) fmt
	$(MAKE) tidy
	$(MAKE) vet
	$(MAKE) test

clean:
	rm -rf $(BIN_DIR)
