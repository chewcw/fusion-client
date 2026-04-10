.PHONY: build build-windows build-linux test run clean

BINARY_NAME=fusion-client
APP_DIR=cmd/app

build:
	go build -o bin/$(BINARY_NAME) $(APP_DIR)

build-windows:
	GOOS=windows GOARCH=amd64 go build -o bin/$(BINARY_NAME).exe $(APP_DIR)

build-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY_NAME) $(APP_DIR)

test:
	go test -v ./...

run:
	go run $(APP_DIR)/main.go

clean:
	rm -rf bin/

deps:
	go mod download
	go mod tidy

lint:
	go vet ./...

all: clean deps build
