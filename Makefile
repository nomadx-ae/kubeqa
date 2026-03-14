.PHONY: build test lint clean install

VERSION ?= 0.1.0-dev
BINARY  := kubeqa
LDFLAGS := -ldflags "-X github.com/nomadx-ae/kubeqa/cmd.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY) .

test:
	go test ./... -v -count=1

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

install: build
	cp bin/$(BINARY) $(GOPATH)/bin/$(BINARY)

# Run all checks
check: lint test build
	@echo "All checks passed"
