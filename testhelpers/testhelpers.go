package testhelpers

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// ContainerConfig holds the configuration for a test container
type ContainerConfig struct {
	ImageName string
	Tag       string
	Env       map[string]string
	WaitFor   wait.Strategy
}

// StartTestContainer starts a container for testing and returns its ID
// The container will be automatically cleaned up when the test completes
func StartTestContainer(ctx context.Context, t *testing.T, config ContainerConfig) (string, error) {
	req := testcontainers.ContainerRequest{
		Image:        config.ImageName + ":" + config.Tag,
		Env:          config.Env,
		WaitingFor:   config.WaitFor,
		AutoRemove:   true,
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return "", err
	}

	// Register cleanup to run after the test
	t.Cleanup(func() {
		if err := container.Terminate(context.Background()); err != nil {
			t.Logf("Failed to terminate container: %v", err)
		}
	})

	id, err := container.ContainerID(ctx)
	return id, err
}

// Container wraps a testcontainers container for easier testing
type Container struct {
	container testcontainers.Container
	t         *testing.T
}

// NewContainer creates a new Container with automatic cleanup
func NewContainer(ctx context.Context, t *testing.T, req testcontainers.ContainerRequest) (*Container, error) {
	req.AutoRemove = true

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, err
	}

	c := &Container{
		container: container,
		t:         t,
	}

	// Register cleanup
	t.Cleanup(func() {
		if err := c.container.Terminate(context.Background()); err != nil {
			c.t.Logf("Failed to terminate container: %v", err)
		}
	})

	return c, nil
}

// ContainerID returns the ID of the underlying container
func (c *Container) ContainerID(ctx context.Context) (string, error) {
	return c.container.ContainerID(ctx)
}

// Terminate stops the container (called automatically on cleanup)
func (c *Container) Terminate(ctx context.Context) error {
	return c.container.Terminate(ctx)
}

// Underlying returns the raw testcontainers.Container
func (c *Container) Underlying() testcontainers.Container {
	return c.container
}
