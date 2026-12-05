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
	GOFLAGS=-vet=off ginkgo -r --randomize-all --randomize-suites --fail-on-pending --cover --trace --race

fullcoverage.html: test
	gover
	go tool cover -html=gover.coverprofile -o $@
	go tool cover -func=gover.coverprofile

.PHONY: bench
bench: test
	@go test $(GOFLAGS) -vet=off -bench=. -benchtime=3s ./...

.PHONY: lint
lint:
	gometalinter.v1 --deadline=60s --vendor \
            --enable=misspell \
            --disable=gotype \
            ./... 2>&1 | tee lint.log

.PHONY: clean
clean:
	go clean $(GOFLAGS) -i ./...
	rm -f *coverage.* *.log
	find . -name vim-go-test-compile -delete

