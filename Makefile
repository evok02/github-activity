.DEFAULT_GOAL := run

fmt: 
	@go fmt ./...

vet: fmt
	@go vet ./...

build: vet
	@go build -o ./bin/cli/ . 

run: build
	@go run . evok02

test: vet
	@go test ./...
	
