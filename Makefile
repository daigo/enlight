GOFLAGS ?= $(GOFLAGS:)

GOBIN := $(shell go env GOBIN)
ifeq ($(GOBIN),)
GOBIN := $(shell go env GOPATH)/bin
endif
export PATH := $(GOBIN):$(PATH)

SRC=$(shell find . -name \*.go)

all: build

.PHONY: get
get:
	go install github.com/onsi/ginkgo/v2/ginkgo@v2.28.1

.PHONY: build
build:
	go install $(GOFLAGS) -ldflags "-X main.buildstamp=$(shell date '+%Y-%m-%d_%H:%M:%S') -X main.githash=$(shell git rev-parse HEAD)" -v ./cmd/enlight

.PHONY: test
test:
	#@go test -i $(GOFLAGS) ./...
	#@go test $(GOFLAGS) -v -short ./...
	GOFLAGS=-vet=off ginkgo -r --randomize-all --randomize-suites --fail-on-pending --coverprofile=coverage.out --trace --race

fullcoverage.html: test
	go tool cover -html=coverage.out -o $@
	go tool cover -func=coverage.out

.PHONY: bench
bench: test
	@go test $(GOFLAGS) -vet=off -bench=. -benchtime=3s ./...

.PHONY: lint
lint:
	@status=0; golangci-lint run ./... >lint.log 2>&1 || status=$$?; \
		cat lint.log; exit $$status

.PHONY: clean
clean:
	go clean $(GOFLAGS) -i ./...
	rm -f *coverage.* *.log
	find . -name vim-go-test-compile -delete

