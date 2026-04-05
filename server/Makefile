.PHONY: run build deps tidy test clean

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

deps:
	go mod download

tidy:
	go mod tidy

test:
	go test ./...

clean:
	rm -rf bin/

proto:
	protoc --go_out=. --go_opt=paths=source_relative api/proto/*.proto