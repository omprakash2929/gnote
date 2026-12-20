build:
	@go build -o gnote ./cmd/gnote
	
run: build
	@./gnote
