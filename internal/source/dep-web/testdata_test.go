package depweb

import (
	"os"
	"path/filepath"
	"testing"
)

// The tests of this package read the committed captures of
// testdata/dep-web (capture of 2026-12-15) and never touch the network:
// the only host a test may dial is 127.0.0.1, and these tests do not dial
// even that (AGENTS.md §5.1).

// capture reads one committed capture by file name.
func capture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "dep-web", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}
