package queue

import (
	"context"
	"net"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// startContainer launches image, waits until waitFor is satisfied and returns
// the container together with the host:port that maps to the container's port.
func startContainer(t testing.TB, image, port string, waitFor wait.Strategy) (testcontainers.Container, string) {
	t.Helper()

	ctx := context.Background()
	c, err := testcontainers.Run(
		ctx,
		image,
		testcontainers.WithExposedPorts(port+"/tcp"),
		testcontainers.WithWaitStrategy(waitFor),
	)

	if err != nil {
		t.Fatalf("start container %s: %v", image, err)
	}

	host, err := c.Host(ctx)

	if err != nil {
		t.Fatalf("container host: %v", err)
	}

	mapped, err := c.MappedPort(ctx, port+"/tcp")

	if err != nil {
		t.Fatalf("container port: %v", err)
	}

	return c, net.JoinHostPort(host, mapped.Port())
}

// terminateContainer stops and removes a container started by startContainer.
func terminateContainer(t testing.TB, c testcontainers.Container) {
	t.Helper()

	if c == nil {
		return
	}

	if err := c.Terminate(context.Background()); err != nil {
		t.Logf("terminate container: %v", err)
	}
}
