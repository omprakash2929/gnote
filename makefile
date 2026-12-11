build:
	@go build -o gnote .
	
run: build
	@./gnote
