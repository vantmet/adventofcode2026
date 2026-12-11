package testhelpers

import (
	"context"
	"fmt"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// GoTestContainer represents a Go test container for running Go applications
type GoTestContainer struct {
	*Container
	GoVersion string
}

// NewGoTestContainer creates a new Go test container
// tag should be something like "1.27.3-alpine" or "1.27.3"
func NewGoTestContainer(ctx context.Context, t *testing.T, tag string) (*GoTestContainer, error) {
	req := testcontainers.ContainerRequest{
		Image:      fmt.Sprintf("golang:%s", tag),
		WaitingFor: wait.ForExit(),
	}

	container, err := NewContainer(ctx, t, req)
	if err != nil {
		return nil, err
	}

	return &GoTestContainer{
		Container: container,
		GoVersion: tag,
	}, nil
}

// RunGoTests runs `go test` in the container for the given module path
// This assumes the working directory in the container is set up correctly
func (g *GoTestContainer) RunGoTests(ctx context.Context, t *testing.T, workDir string, testArgs ...string) (string, error) {
	cmd := []string{"go", "test", "-v"}
	cmd = append(cmd, testArgs...)

	output, err := RunCommandInContainer(ctx, t, g.container, cmd)
	if err != nil {
		t.Logf("Go tests output:\n%s", output)
		return output, err
	}

	return output, nil
}

// RunGoCommand runs an arbitrary go command in the container
func (g *GoTestContainer) RunGoCommand(ctx context.Context, t *testing.T, args ...string) (string, error) {
	cmd := append([]string{"go"}, args...)
	return RunCommandInContainer(ctx, t, g.container, cmd)
}
