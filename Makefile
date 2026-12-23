.PHONY: all build test lint fmt tidy release-check docker xcaddy

all: tidy lint test build

build:
	go build ./...

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run

fmt:
	golangci-lint fmt

tidy:
	go mod tidy

release-check:
	goreleaser check

docker:
	docker build -t caddy-joker .

xcaddy:
	xcaddy build --with github.com/kad/caddy-dns-joker=.
