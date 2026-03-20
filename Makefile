.PHONY: build run test clean docker-build docker-up docker-down lint fmt

BINARY_NAME=logger
BUILD_DIR=bin
MAIN_PATH=./cmd/logger

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

run: build
	./$(BUILD_DIR)/$(BINARY_NAME)

test:
	go test -v -race ./...

test-cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

fmt:
	go fmt ./...

lint:
	go vet ./...

docker-build:
	docker build -t trade-audit-logger .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
