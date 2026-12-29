package feature

import (
	"os"
	"testing"

	test_platform "app.local/server/internal/infra/testing"
)

// TestMain drops the migrated template databases this process built.
func TestMain(m *testing.M) {
	os.Exit(test_platform.RunWithPostgresCleanup(m))
}
