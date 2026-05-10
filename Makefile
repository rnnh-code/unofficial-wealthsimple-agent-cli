.PHONY: test vet build check

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -o bin/wealthsimple ./cmd/wealthsimple
	go build -o bin/wealthsimple-mcp ./cmd/wealthsimple-mcp

check: test vet build
