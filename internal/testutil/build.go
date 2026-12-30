package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// BuildPath reserves a private output path under the repository root, as
// required by utils.MakePath. SetupBuild can remove it without affecting
// another test running in a separate package.
func BuildPath(t *testing.T, root string) string {
	t.Helper()
	dir, err := os.MkdirTemp(root, "build-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return filepath.Join(dir, "build")
}
