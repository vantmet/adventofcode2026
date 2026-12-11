# TestContainers Migration Guide

This document explains how your Advent of Code 2026 repository has been migrated to use testcontainers for isolated, containerized testing.

## What is TestContainers?

TestContainers is a library that provides lightweight, throwaway instances of common databases, message brokers, web browsers, or any other container that can be dockerized. For this project, we're using it to run tests in isolated Go containers, ensuring:

- **Isolation**: Each test runs in its own container
- **Consistency**: Same environment across local development and CI/CD
- **Reproducibility**: Tests are version-locked to specific container images
- **Parallelization**: Multiple containers can run tests in parallel

## Repository Structure

```
adventofcode2026/
├── go.mod                    # Root workspace go.mod
├── testhelpers/              # Shared testcontainers helpers
│   ├── testhelpers.go        # Core container wrapper
│   ├── docker_helpers.go     # File/command helpers
│   └── go_runner.go          # Go-specific container helpers
├── day1/
│   ├── go.mod
│   ├── main.go
│   ├── main_test.go          # Original unit tests (still work locally)
│   └── main_integration_test.go  # NEW: Container-based tests
├── day2/
│   ├── go.mod
│   ├── main.go
│   ├── main_test.go
│   └── main_integration_test.go  # NEW: Container-based tests
└── ...
```

## Key Components

### 1. Root go.mod (Workspace Mode)
The root `go.mod` declares this as a Go workspace, allowing:
- Shared dependency management
- Local development without publishing
- Version-locked testcontainers

### 2. testhelpers Package
Provides reusable utilities:

#### Core: `Container`
Wraps a testcontainers container with automatic cleanup:
```go
// Create a container
container, err := testhelpers.NewContainer(ctx, t, req)
defer container.Terminate(ctx)

// Container automatically cleaned up after test
t.Cleanup(func() { container.Terminate(ctx) })
```

#### Go-Specific: `GoTestContainer`
Abstracts Go container setup:
```go
goContainer, err := testhelpers.NewGoTestContainer(ctx, t, "1.27.3-alpine")
// goContainer.RunGoTests(), goContainer.RunGoCommand()
```

#### Helpers
- `RunCommandInContainer()` - Execute any command
- `CopyFileToContainer()` - Transfer files
- `CopyDirToContainer()` - Transfer directories

### 3. Integration Tests
New `*_integration_test.go` files run tests inside containers:

```go
func TestDayXInContainer(t *testing.T) {
	ctx := context.Background()
	
	container, err := testhelpers.NewGoTestContainer(ctx, t, "1.27.3-alpine")
	if err != nil {
		t.Fatalf("Failed to create container: %v", err)
	}
	
	// Copy source to container
	testhelpers.CopyDirToContainer(ctx, t, container.Underlying(), 
		"/home/.../dayX", "/app/dayX")
	
	// Run tests in container
	output, err := testhelpers.RunCommandInContainer(ctx, t,
		container.Underlying(),
		[]string{"sh", "-c", "cd /app/dayX && go test -v"})
}
```

## Running Tests

### Local Testing (Original)
Run unit tests directly on your machine - fast, good for development:

```bash
cd day1
go test -v
```

### Container Testing (New)
Run tests inside isolated containers:

```bash
# Run integration tests (container-based)
cd day1
go test -v -run Container

# Run all tests (both local and container)
cd day1
go test -v
```

### Running All Days in Containers
```bash
# Run all integration tests
go test ./... -run Container -v
```

## Examples

### Example 1: Running Day1 Tests in Container
```bash
cd day1
go test -v -run TestDay1InContainer
# Output shows container setup, Go test execution inside container
```

### Example 2: Running All Container Tests
```bash
go test ./... -run InContainer -v
```

### Example 3: Custom Container Setup
```go
func TestCustomContainer(t *testing.T) {
	ctx := context.Background()
	
	container, err := testhelpers.NewGoTestContainer(ctx, t, "1.27-bullseye")
	if err != nil {
		t.Fatalf("Failed to create: %v", err)
	}
	
	// Copy your app
	testhelpers.CopyDirToContainer(ctx, t, container.Underlying(), 
		"./myapp", "/app")
	
	// Run go build
	output, err := testhelpers.RunCommandInContainer(ctx, t,
		container.Underlying(),
		[]string{"sh", "-c", "cd /app && go build -o app && ./app"})
	
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
}
```

## Advanced Usage

### Running Tests Against Real Services
TestContainers shines when testing against real services:

```go
func TestWithDatabase(t *testing.T) {
	ctx := context.Background()
	
	// Start PostgreSQL container
	req := testcontainers.ContainerRequest{
		Image: "postgres:15-alpine",
		Env: map[string]string{
			"POSTGRES_PASSWORD": "password",
		},
		WaitingFor: wait.ForListeningPort("5432/tcp"),
	}
	
	pgContainer, err := testhelpers.NewContainer(ctx, t, req)
	if err != nil {
		t.Fatalf("Failed to create DB: %v", err)
	}
	
	// Get container host/port and run tests against it
	host, _ := pgContainer.Underlying().Host(ctx)
	port, _ := pgContainer.Underlying().MappedPort(ctx, "5432")
	
	// Now run your application tests with real DB
	// ...
}
```

### Multi-Version Testing
Test against multiple Go versions:

```go
func TestMultipleGoVersions(t *testing.T) {
	for _, version := range []string{"1.26", "1.27.3", "1.28"} {
		t.Run("Go-"+version, func(t *testing.T) {
			ctx := context.Background()
			container, _ := testhelpers.NewGoTestContainer(ctx, t, version)
			// Run tests...
		})
	}
}
```

## Migration Checklist

- [x] Create root `go.mod` with testcontainers dependency
- [x] Create `testhelpers` package with reusable utilities
- [x] Add `main_integration_test.go` to day1, day2, day3
- [x] Update each day's `go.mod` with testcontainers dependency
- [ ] Run tests locally to verify setup
- [ ] Run container tests to verify isolation
- [ ] Update CI/CD pipeline if needed
- [ ] Document any special requirements per day

## Troubleshooting

### "Cannot connect to Docker daemon"
Ensure Docker is running:
```bash
docker ps
# If this fails, start Docker Desktop or Docker daemon
```

### "Container exited with code X"
Check the test output logs for the specific error. Add more verbose logging:
```go
output, err := testhelpers.RunCommandInContainer(ctx, t, container, cmd)
t.Logf("Container output:\n%s\nError: %v", output, err)
```

### "Failed to copy files to container"
Ensure the source path exists:
```bash
ls -la /home/ametca/repos/adventofcode2026/dayX
```

### Slow Container Startup
- Use `alpine` tags for smaller, faster images: `golang:1.27.3-alpine`
- Cache images locally: `docker pull golang:1.27.3-alpine`
- Run tests in parallel: `go test -parallel 4 ./...`

## CI/CD Integration

### GitHub Actions Example
```yaml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.27.3'
      - run: go test -v ./...
```

## Next Steps

1. **Run the tests**: `go test ./... -run InContainer -v`
2. **Explore the helpers**: Check `testhelpers/*.go` for available utilities
3. **Extend for your needs**: Add custom helpers for your specific use cases
4. **Add more days**: Each new day can get a `main_integration_test.go` file

## Resources

- [TestContainers Go](https://golang.testcontainers.org/)
- [TestContainers Documentation](https://testcontainers.com/)
- [Docker Documentation](https://docs.docker.com/)
- [Go Testing Package](https://golang.org/pkg/testing/)
