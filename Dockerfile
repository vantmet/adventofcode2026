# Dockerfile for running Advent of Code 2026 tests in containers
# This demonstrates a complete test environment with all dependencies

ARG GO_VERSION=1.27.3

FROM golang:${GO_VERSION}-alpine as base
RUN apk add --no-cache git bash curl

WORKDIR /app

# Layer: Dependencies (leverages Docker cache)
COPY go.mod go.sum* ./
RUN go mod download

# Layer: Source code
COPY . .

# Default: Run tests
CMD ["go", "test", "-v", "./..."]
