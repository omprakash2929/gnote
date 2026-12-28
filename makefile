.PHONY: build run test install

build:
	@go build -o gnote ./cmd/gnote

run: build
	@./gnote

test:
	@go test -v ./...

install:
	@go install ./cmd/gnote
