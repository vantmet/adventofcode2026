package testhelpers

import (
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// RunCommandInContainer executes a command inside a running container
func RunCommandInContainer(ctx context.Context, t *testing.T, container testcontainers.Container, cmd []string) (string, error) {
	exitCode, reader, err := container.Exec(ctx, cmd)
	if err != nil {
		return "", fmt.Errorf("failed to execute command: %w", err)
	}

	output, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read output: %w", err)
	}

	if exitCode != 0 {
		return string(output), fmt.Errorf("command exited with code %d", exitCode)
	}

	return string(output), nil
}

// CopyFileToContainer copies a file from host to container
func CopyFileToContainer(ctx context.Context, t *testing.T, container testcontainers.Container, hostPath, containerPath string) error {
	return container.CopyFileToContainer(ctx, hostPath, containerPath, 0o644)
}

// CopyDirToContainer copies a directory from host to container
func CopyDirToContainer(ctx context.Context, t *testing.T, container testcontainers.Container, hostPath, containerPath string) error {
	return container.CopyDirToContainer(ctx, hostPath, containerPath, 0o755)
}
