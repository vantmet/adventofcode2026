.PHONY: help test test-local test-container test-all test-day1 test-day2 test-day3 docker-build docker-test clean

help:
	@echo "Advent of Code 2026 - TestContainers Makefile"
	@echo ""
	@echo "Local Testing (direct on host):"
	@echo "  make test-local          Run all unit tests locally"
	@echo "  make test-day1           Run day1 unit tests locally"
	@echo "  make test-day2           Run day2 unit tests locally"
	@echo "  make test-day3           Run day3 unit tests locally"
	@echo ""
	@echo "Container Testing:"
	@echo "  make test-container      Run all tests in containers"
	@echo "  make test-day1-container Run day1 tests in container"
	@echo "  make test-day2-container Run day2 tests in container"
	@echo "  make test-day3-container Run day3 tests in container"
	@echo ""
	@echo "Combined Testing:"
	@echo "  make test                Run all tests (local + container)"
	@echo "  make test-all            Run all tests with verbose output"
	@echo ""
	@echo "Docker Compose:"
	@echo "  make docker-build        Build Docker images"
	@echo "  make docker-test         Run all services in docker-compose"
	@echo "  make docker-test-day1    Run day1 in docker-compose"
	@echo ""
	@echo "Cleanup:"
	@echo "  make clean               Remove Docker images and containers"
	@echo ""

# Local unit tests
test-local:
	@echo "Running local unit tests..."
	go test -v ./...

test-day1:
	@echo "Running day1 unit tests..."
	cd day1 && go test -v

test-day2:
	@echo "Running day2 unit tests..."
	cd day2 && go test -v

test-day3:
	@echo "Running day3 unit tests..."
	cd day3 && go test -v

# Container-based integration tests
test-container:
	@echo "Running tests in containers..."
	go test -v -run InContainer ./...

test-day1-container:
	@echo "Running day1 tests in container..."
	cd day1 && go test -v -run InContainer

test-day2-container:
	@echo "Running day2 tests in container..."
	cd day2 && go test -v -run InContainer

test-day3-container:
	@echo "Running day3 tests in container..."
	cd day3 && go test -v -run InContainer

# Combined testing
test: test-local test-container
	@echo "✓ All tests passed"

test-all:
	@echo "Running all tests (local + container) with verbose output..."
	go test -v ./...

# Docker operations
docker-build:
	@echo "Building Docker images..."
	docker-compose build

docker-test: docker-build
	@echo "Running tests in docker-compose..."
	docker-compose up --abort-on-container-exit

docker-test-day1: docker-build
	@echo "Running day1 tests in docker-compose..."
	docker-compose run test-day1

docker-test-day2: docker-build
	@echo "Running day2 tests in docker-compose..."
	docker-compose run test-day2

docker-test-day3: docker-build
	@echo "Running day3 tests in docker-compose..."
	docker-compose run test-day3

# Cleanup
clean:
	@echo "Cleaning up..."
	docker-compose down -v
	docker rmi $$(docker images -q 'adventofcode2026*' 2>/dev/null) 2>/dev/null || true
	go clean -testcache

# Verify setup
verify:
	@echo "Verifying setup..."
	@command -v go >/dev/null 2>&1 || { echo "✗ Go not found"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "✗ Docker not found"; exit 1; }
	@echo "✓ Go installed: $$(go version | awk '{print $$3}')"
	@echo "✓ Docker installed: $$(docker --version | awk '{print $$3}')"
	@echo "✓ Docker daemon running: $$(docker ps > /dev/null && echo 'yes' || echo 'no')"

# Display test coverage (requires local tests to pass first)
coverage:
	@echo "Generating coverage reports..."
	go test -cover -v ./... | grep -E "^(github|coverage)" || true
