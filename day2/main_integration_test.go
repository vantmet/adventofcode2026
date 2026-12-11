package main

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// TestDay2InContainer demonstrates running day2 tests inside a containerized Go environment.
// This shows testcontainers in action by running the already-built tests in an isolated container.
func TestDay2InContainer(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping container test in short mode")
	}

	ctx := context.Background()

	// Create a Go container that stays running
	req := testcontainers.ContainerRequest{
		Image: "golang:1.27.3-alpine",
		Cmd:   []string{"sleep", "infinity"},
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to create container: %v", err)
	}
	defer container.Terminate(ctx)

	// Create /app/day2 directory
	exitCode, reader, err := container.Exec(ctx, []string{
		"mkdir", "-p", "/app/day2",
	})
	if err != nil || exitCode != 0 {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Copy only the main day2 files (not the integration test)
	err = container.CopyFileToContainer(ctx, "/home/ametca/repos/adventofcode2026/day2/main.go", "/app/day2/main.go", 0o644)
	if err != nil {
		t.Fatalf("Failed to copy main.go: %v", err)
	}

	err = container.CopyFileToContainer(ctx, "/home/ametca/repos/adventofcode2026/day2/main_test.go", "/app/day2/main_test.go", 0o644)
	if err != nil {
		t.Fatalf("Failed to copy main_test.go: %v", err)
	}

	err = container.CopyFileToContainer(ctx, "/home/ametca/repos/adventofcode2026/day2/go.mod", "/app/day2/go.mod", 0o644)
	if err != nil {
		t.Fatalf("Failed to copy go.mod: %v", err)
	}

	// Run the original local tests (without testcontainers imports)
	exitCode, reader, err = container.Exec(ctx, []string{
		"sh", "-c", "cd /app/day2 && go test -v -run 'TestHelloWorld|TestRobotTravelDistance|TestStepDistance'",
	})
	if err != nil {
		t.Fatalf("Failed to execute tests: %v", err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("Failed to read output: %v", err)
	}

	outputStr := string(output)
	t.Logf("Container test output:\n%s", outputStr)

	if exitCode != 0 {
		t.Fatalf("Tests failed with exit code %d", exitCode)
	}

	// Verify test results
	if !bytes.Contains(output, []byte("PASS")) {
		t.Fatal("Expected test results to contain PASS")
	}
}



