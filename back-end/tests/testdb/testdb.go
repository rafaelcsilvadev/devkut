// Package testdb starts one PostgreSQL container per test binary.
package testdb

import (
	"context"
	"sync"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const image = "postgres:16-alpine"

var (
	once sync.Once
	url  string
	err  error
)

// URL returns the connection string of the shared container, starting it on
// first use. The container is removed by the testcontainers reaper when the
// test binary exits.
func URL(t testing.TB) string {
	t.Helper()
	once.Do(func() {
		ctx := context.Background()
		var ctr *postgres.PostgresContainer
		ctr, err = postgres.Run(ctx, image,
			postgres.WithDatabase("devkurt"),
			postgres.WithUsername("devkurt"),
			postgres.WithPassword("devkurt"),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			return
		}
		url, err = ctr.ConnectionString(ctx, "sslmode=disable")
	})
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	return url
}
