# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod
BINARY_NAME=linux-host-api

.PHONY: all build clean test fmt lint vet tidy run help

all: fmt vet build

build:
	$(GOBUILD) -o $(BINARY_NAME) -v

clean:
	rm -f $(BINARY_NAME)

test:
	$(GOTEST) -v ./...

fmt:
	$(GOFMT) ./...

vet:
	$(GOVET) ./...

tidy:
	$(GOMOD) tidy

run: build
	./$(BINARY_NAME)

help:
	@echo "Available make commands:"
	@echo "  make build - Build the application"
	@echo "  make clean - Remove build artifacts"
	@echo "  make test  - Run tests"
	@echo "  make fmt   - Format code"
	@echo "  make vet   - Vet code"
	@echo "  make tidy  - Tidy go modules"
	@echo "  make run   - Build and run the application"
