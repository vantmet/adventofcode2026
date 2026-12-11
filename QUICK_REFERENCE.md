# TestContainers Quick Reference

## 🚀 Quick Start (5 minutes)

### Verify Setup
```bash
make verify
```

### Run Tests Locally
```bash
# Run day2 unit tests only
cd day2 && go test -v

# Run all local unit tests
go test -v ./...
```

### Run Tests in Containers
```bash
# Run day2 in a container
cd day2 && go test -v -run InContainer

# Run all container tests
go test -v -run InContainer ./...

# Or use Makefile
make test-container
```

### Docker Compose
```bash
# Run all test services
docker-compose up

# Run specific day
docker-compose run test-day2

# Or just integration tests
docker-compose run test-integration
```

## 📚 Available Makefile Commands

**Testing:**
- `make test` - Run all tests (local + container)
- `make test-local` - Local unit tests only
- `make test-container` - Container tests only
- `make test-day1` ... `make test-day3` - Specific day locally
- `make test-day1-container` ... `make test-day3-container` - Specific day in container

**Docker:**
- `make docker-build` - Build container images
- `make docker-test` - Run all services
- `make docker-test-day1` - Run day1 in docker-compose

**Maintenance:**
- `make help` - Show all commands
- `make verify` - Check setup
- `make clean` - Clean up containers and cache

## 🧪 Testing Approaches

### 1. Local (Fast for Development)
```bash
cd dayX
go test -v
```
- **Speed:** ⚡⚡⚡ Fast
- **Environment:** Your machine
- **Use when:** Developing, quick feedback
- **Pros:** Instant results, easy debugging
- **Cons:** Different from CI/CD environment

### 2. Container (Realistic for CI/CD)
```bash
cd dayX
go test -v -run InContainer
```
- **Speed:** ⚡ Slower (container overhead)
- **Environment:** Isolated container
- **Use when:** Verifying production setup, before commit
- **Pros:** Same as CI/CD, isolated, reproducible
- **Cons:** Slower startup

### 3. Docker Compose (Full Stack)
```bash
docker-compose run test-day2
```
- **Speed:** ⚡ Slower
- **Environment:** Orchestrated services
- **Use when:** Multi-service testing, full verification
- **Pros:** Easy multi-version, complete isolation
- **Cons:** More verbose setup

## 🛠️ Common Tasks

### Add Container Test to a Day
1. Copy `day2/main_integration_test.go` to `dayX/`
2. Update paths in the test file
3. Run: `cd dayX && go test -v -run InContainer`

### Test Multiple Go Versions
Edit `docker-compose.yml` and add services:
```yaml
test-go-1-26:
  build:
    args:
      GO_VERSION: "1.26"
  # ...
```

Then run:
```bash
docker-compose run test-go-1-26
```

### Run Specific Test in Container
```bash
cd day2
go test -v -run TestDay2InContainer
```

### View Container Logs
```bash
docker-compose logs -f test-day2
```

### Stop & Clean Up
```bash
make clean
# or
docker-compose down -v
```

## 📖 Documentation

| File | Purpose |
|------|---------|
| `IMPLEMENTATION_SUMMARY.md` | What was done (this session) |
| `TESTCONTAINERS_README.md` | Full guide & overview |
| `TESTCONTAINERS_GUIDE.md` | Detailed reference & examples |
| `Makefile` | Command reference |
| `day2/main_integration_test.go` | Working example |

## 🐳 Container Basics

### Create a Container
```go
ctx := context.Background()
req := testcontainers.ContainerRequest{
    Image: "golang:1.27.3-alpine",
    Cmd:   []string{"sleep", "infinity"},
}
container, _ := testcontainers.GenericContainer(ctx, 
    testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
defer container.Terminate(ctx)
```

### Execute Command
```go
exitCode, reader, _ := container.Exec(ctx, []string{
    "go", "test", "-v",
})
output, _ := io.ReadAll(reader)
```

### Copy Files
```go
// File
container.CopyFileToContainer(ctx, "/host/path", "/container/path", 0o644)

// Directory
container.CopyDirToContainer(ctx, "/host/dir", "/container/dir", 0o755)
```

## 🎯 Test Patterns

### Pattern 1: Local Tests Only
```bash
cd dayX
go test -v
```

### Pattern 2: Local + Container
```bash
cd dayX
go test -v              # Local
go test -v -run InContainer  # Container
```

### Pattern 3: Makefile
```bash
make test-dayX          # Local
make test-dayX-container  # Container
make test               # Both
```

### Pattern 4: Docker Compose
```bash
docker-compose run test-dayX
```

## ✅ Verification

After setup, verify everything works:
```bash
make verify           # Check prerequisites
make test-day2        # Run local tests
cd day2
go test -v -run InContainer  # Run container test
```

Expected: All tests pass ✅

## 🚨 Troubleshooting

### "Cannot connect to Docker daemon"
```bash
# Check Docker
docker ps

# If failing: start Docker
# - macOS: open -a Docker
# - Linux: sudo systemctl start docker
# - Windows: Open Docker Desktop
```

### "Container exited with code X"
```bash
cd dayX
go test -v -run InContainer  # View detailed output
```

### "Failed to copy files"
```bash
# Verify source exists
ls -la /path/to/file
```

### "Very slow container startup"
Use Alpine images and cache:
```bash
docker pull golang:1.27.3-alpine
```

## 📊 Performance Tips

1. **Use Alpine images** (smaller, faster)
   ```yaml
   Image: "golang:1.27.3-alpine"  # 300MB
   # vs
   Image: "golang:1.27.3"         # 850MB
   ```

2. **Cache Docker images locally**
   ```bash
   docker pull golang:1.27.3-alpine
   ```

3. **Run tests in parallel**
   ```bash
   go test -parallel 4 ./...
   ```

4. **Skip integration tests for quick feedback**
   ```bash
   go test -v -skip InContainer ./...
   ```

## 🔗 Resources

- [TestContainers Go](https://golang.testcontainers.org/)
- [Docker Reference](https://docs.docker.com/reference/)
- [Go Testing](https://golang.org/pkg/testing/)
- [Go Workspaces](https://go.dev/ref/mod#workspaces)

---

**More help:** See `TESTCONTAINERS_README.md` and `TESTCONTAINERS_GUIDE.md`
