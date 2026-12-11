# Advent of Code 2026 - TestContainers Setup

This project demonstrates how to migrate a multi-module Go repository to use **TestContainers** for isolated, containerized testing.

## 🚀 Quick Start

### Prerequisites
- **Go** 1.27.3 or later
- **Docker** (running)
- **Docker Compose** (optional, for orchestrated testing)

### Verify Setup
```bash
make verify
```

### Run Tests

**Local tests (fast, direct on host):**
```bash
make test-local
# or
go test -v ./...
```

**Container tests (isolated, reproducible):**
```bash
make test-container
# or
go test -v -run InContainer ./...
```

**All tests (both local + container):**
```bash
make test
# or
go test -v ./...
```

## 📁 Project Structure

```
adventofcode2026/
├── Makefile                      # Convenient test runners
├── Dockerfile                    # Container image for testing
├── docker-compose.yml            # Multi-service test orchestration
├── TESTCONTAINERS_GUIDE.md       # In-depth guide (you are here)
├── go.mod                        # Root workspace module
├── testhelpers/                  # Reusable testcontainers utilities
│   ├── testhelpers.go           # Core Container wrapper
│   ├── docker_helpers.go        # Command execution & file transfer
│   └── go_runner.go             # Go-specific container helpers
├── day1/
│   ├── go.mod
│   ├── main.go
│   ├── main_test.go             # Original unit tests
│   ├── main_integration_test.go # NEW: Container-based tests
│   ├── input.txt
│   └── readme.md
├── day2/
│   ├── go.mod
│   ├── main.go
│   ├── main_test.go
│   ├── main_integration_test.go # NEW
│   ├── input.txt
│   └── readme.md
├── day3/
│   └── ... (same structure)
└── ... (day4-day24)
```

## 🧪 Testing Approaches

### 1. Local Unit Tests (Original)
Run directly on your machine. Fast, good for development:

```bash
cd day1
go test -v
```

**Pros:**
- Fast feedback loop
- No Docker overhead
- Good for development

**Cons:**
- Different environment than production
- Requires all dependencies locally

### 2. Container-Based Integration Tests (New)
Run tests inside isolated Go containers:

```bash
cd day1
go test -v -run Container
```

**Pros:**
- Isolated, reproducible environment
- Same setup as CI/CD
- Easy multi-version testing
- No local dependency pollution

**Cons:**
- Slower than local tests
- Requires Docker

### 3. Docker Compose Tests
Run orchestrated tests with docker-compose:

```bash
docker-compose up
```

**Pros:**
- Easy multi-version testing
- Clear service dependencies
- Logs aggregated
- Easy to extend

**Cons:**
- More verbose setup
- Slower startup

## 📚 Usage Examples

### Run All Tests
```bash
# Local only (fast)
go test -v ./...

# Container only
go test -v -run InContainer ./...

# Both (via Makefile)
make test
```

### Run Specific Day
```bash
# Day 1 locally
cd day1 && go test -v

# Day 1 in container
cd day1 && go test -v -run InContainer

# Day 1 via Makefile
make test-day1
make test-day1-container
```

### Run via Makefile
```bash
# See all available commands
make help

# Run all tests
make test

# Run specific day
make test-day1
make test-day1-container
make test-day2
make test-day2-container

# Docker operations
make docker-build
make docker-test
make docker-test-day1
```

### Run via Docker Compose
```bash
# Run all services
docker-compose up

# Run specific service
docker-compose run test-day1
docker-compose run test-day2

# Run only integration tests
docker-compose run test-integration

# Clean up
docker-compose down -v
```

## 🔧 TestContainers API Overview

### Core: Container Wrapper
```go
import "github.com/vantmet/adventofcode2026/testhelpers"

// Create a container
container, err := testhelpers.NewContainer(ctx, t, containerRequest)
if err != nil {
    t.Fatalf("Failed to create: %v", err)
}
// Auto-cleanup registered with t.Cleanup()

// Run commands
output, err := testhelpers.RunCommandInContainer(ctx, t, container.Underlying(), cmd)

// File operations
testhelpers.CopyFileToContainer(ctx, t, container.Underlying(), hostPath, containerPath)
testhelpers.CopyDirToContainer(ctx, t, container.Underlying(), hostDir, containerDir)
```

### Go-Specific: GoTestContainer
```go
// Create Go container
goContainer, err := testhelpers.NewGoTestContainer(ctx, t, "1.27.3-alpine")

// Run go commands
output, err := goContainer.RunGoCommand(ctx, t, "build", "-o", "app", ".")
output, err := goContainer.RunGoTests(ctx, t, "/app", "-v", "./...")
```

### Example: Full Test Flow
```go
func TestInContainer(t *testing.T) {
    ctx := context.Background()
    
    // 1. Create container
    container, err := testhelpers.NewGoTestContainer(ctx, t, "1.27.3-alpine")
    if err != nil {
        t.Fatalf("Failed: %v", err)
    }
    
    // 2. Copy source
    err = testhelpers.CopyDirToContainer(ctx, t, container.Underlying(), 
        "./day1", "/app/day1")
    if err != nil {
        t.Fatalf("Copy failed: %v", err)
    }
    
    // 3. Run tests
    output, err := testhelpers.RunCommandInContainer(ctx, t, 
        container.Underlying(),
        []string{"sh", "-c", "cd /app/day1 && go test -v"})
    if err != nil {
        t.Logf("Test output:\n%s", output)
        t.Fatalf("Tests failed: %v", err)
    }
    
    t.Logf("Success! Output:\n%s", output)
}
```

## 🎯 Key Benefits

### 1. Consistency
Tests run in the same environment everywhere:
- Local development
- CI/CD pipeline
- Production-like setup

### 2. Isolation
Each test gets its own container:
- No cross-test pollution
- Parallel test execution
- Clean state for each test

### 3. Reproducibility
Lock container images:
- Specific Go version: `golang:1.27.3-alpine`
- Same dependencies
- Consistent behavior

### 4. Scalability
Easy to test with:
- Multiple Go versions
- Different Linux distributions
- Real services (databases, brokers, etc.)

## 🚨 Troubleshooting

### "Cannot connect to Docker daemon"
```bash
# Check if Docker is running
docker ps

# If not, start Docker
# macOS: open -a Docker
# Linux: sudo systemctl start docker
# Windows: Open Docker Desktop
```

### "Container exited with code X"
Check logs and add debugging:
```go
output, err := testhelpers.RunCommandInContainer(ctx, t, container, cmd)
t.Logf("Output: %s\nError: %v", output, err)
```

### Tests run very slowly
- Use `alpine` tags: `golang:1.27.3-alpine` (smaller, faster)
- Pre-pull images: `docker pull golang:1.27.3-alpine`
- Run in parallel: `go test -parallel 4 ./...`

### "Failed to copy files to container"
Verify source path:
```bash
ls -la /home/ametca/repos/adventofcode2026/day1
```

## 📖 Learning Resources

### In This Repository
- **[TESTCONTAINERS_GUIDE.md](./TESTCONTAINERS_GUIDE.md)** - Detailed guide with examples
- **[testhelpers/](./testhelpers/)** - Reusable helper functions
- **[day1/main_integration_test.go](./day1/main_integration_test.go)** - Example integration test
- **[Makefile](./Makefile)** - Convenient test runners
- **[docker-compose.yml](./docker-compose.yml)** - Service definitions

### External Resources
- [TestContainers Go](https://golang.testcontainers.org/)
- [TestContainers Documentation](https://testcontainers.com/)
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [Go Testing Package](https://golang.org/pkg/testing/)

## 🔄 Migration Checklist

If you're migrating other projects to testcontainers:

- [ ] Install testcontainers: `go get github.com/testcontainers/testcontainers-go`
- [ ] Create testhelpers package (copy from this repo)
- [ ] Add `main_integration_test.go` to each module
- [ ] Create root `go.mod` for workspace
- [ ] Add Makefile for convenient test runners
- [ ] Add Dockerfile for containerized builds
- [ ] Add docker-compose.yml for orchestration
- [ ] Update CI/CD pipeline if needed
- [ ] Document in README

## 💡 Advanced Patterns

### Multi-Version Testing
```go
func TestMultipleVersions(t *testing.T) {
    for _, version := range []string{"1.26", "1.27.3", "1.28"} {
        t.Run("Go-"+version, func(t *testing.T) {
            container, _ := testhelpers.NewGoTestContainer(ctx, t, version)
            // Run tests...
        })
    }
}
```

### Testing with Real Services
```go
func TestWithPostgres(t *testing.T) {
    pgContainer, _ := testhelpers.NewContainer(ctx, t, 
        testcontainers.ContainerRequest{
            Image: "postgres:15-alpine",
            Env: map[string]string{"POSTGRES_PASSWORD": "password"},
            WaitingFor: wait.ForListeningPort("5432/tcp"),
        })
    
    // Connect to database and run tests...
}
```

### Custom Helpers
```go
// testhelpers/custom.go
func NewCustomContainer(ctx context.Context, t *testing.T) (*Container, error) {
    req := testcontainers.ContainerRequest{
        Image: "myimage:latest",
        // Custom config...
    }
    return testhelpers.NewContainer(ctx, t, req)
}
```

## ✅ Verification

Run the verification script:
```bash
make verify
```

Expected output:
```
Verifying setup...
✓ Go installed: go1.27.3
✓ Docker installed: 24.0.0
✓ Docker daemon running: yes
```

## 🎓 Next Steps

1. **Explore the code**: Read through `testhelpers/*.go` and `day1/main_integration_test.go`
2. **Run tests**: `make test` to run everything
3. **Try examples**: Modify tests to experiment with testcontainers
4. **Extend**: Add custom helpers for your specific needs
5. **Share**: Use this as a template for other projects

---

Happy testing! 🧪
