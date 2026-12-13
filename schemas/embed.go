// Package schemas carries the JSON Schemas of the contract inside the binary.
//
// The canonical files live here, next to this file, because AGENTS.md §8.3 puts
// the contract in schemas/ and the tests validate the real output against them.
// Embedding from this directory is what lets `alicante schema NAME` serve the
// very file that is versioned — no copy to keep in sync and no generate step to
// remember (OPS-02, S4).
package schemas

import (
	"embed"
	"io/fs"
	"sort"
	"strings"
)

// Files holds every *.json of this directory, embedded at build time.
//
//go:embed *.json
var Files embed.FS

// Name returns the file name of a schema: the JSON file without its extension,
// which is the NAME the command takes (`beach` → `beach.json`).
func Name(file string) string { return strings.TrimSuffix(file, ".json") }

// Names lists the schema names in alphabetical order, read from the embedded
// files so the answer can never disagree with what the binary serves.
func Names() ([]string, error) {
	entries, err := fs.ReadDir(Files, ".")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, Name(e.Name()))
	}
	sort.Strings(names)
	return names, nil
}

// Doc returns the schema file NAME.json as it is on disk.
func Doc(name string) ([]byte, error) { return Files.ReadFile(name + ".json") }
