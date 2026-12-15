//go:build integration || linux || darwin || windows

package accounts_test

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const cache = "valkey/valkey:9.0"

func image() string { return "redis:8" }

func TestDatabase(t *testing.T) {
	ctx := context.Background()
	_, _ = postgres.Run(ctx, "postgres:18-alpine")
	_ = testcontainers.ContainerRequest{Image: cache}
	_ = testcontainers.WithImage(image())
}
