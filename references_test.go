package units_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// hubDirectory is the hub's checkout that scripts/fetch-references.sh makes, or the one that an
// environment variable names, so that a change to the hub's table of escapes can be tried before
// its commit is pinned. The suite's cases are asked by hubsuite/, which finds the hub itself.
func hubDirectory(t *testing.T, name, variable string) string {
	t.Helper()
	if dir := os.Getenv(variable); dir != "" {
		return dir
	}
	dir := filepath.Join(".references", "hubs", name)
	if _, err := os.Stat(dir); err != nil {
		// Never a skip: a hub that is not fetched is a failure.
		t.Fatal(fmt.Errorf("the hub is not here; ./scripts/fetch-references.sh fetches it: %w", err))
	}
	return dir
}
