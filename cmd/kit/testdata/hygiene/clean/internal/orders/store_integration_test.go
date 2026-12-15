//go:build integration

package orders_test

import (
	"context"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const cache = "valkey/valkey:9.0@sha256:36c0c6b32a5cdcbeaa192a2af99f9ac820f08206c964a456a2ca3100b97b1487"

func TestStore(t *testing.T) {
	ctx := context.Background()
	_, _ = postgres.Run(ctx, "postgres:18-alpine@sha256:a942b37ccfaf5a813b1432caa209a43b9d144e47ad0de1549c289c253e556cd5")
	_ = testcontainers.ContainerRequest{Image: cache}
	_ = testcontainers.WithImage(cache)
}
