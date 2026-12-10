package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSaveWritesConfigAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading saved config: %v", err)
	}
	content := string(data)
	for _, want := range []string{"lang = 'es'", "[cache]"} {
		if !strings.Contains(content, want) {
			t.Errorf("saved config does not contain %q;\n%s", want, content)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.toml" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory contains %v, want only config.toml (no temp file left behind)", names)
	}
}

func TestSaveFileNotReadableByOtherUsers(t *testing.T) {
	// T4: the file another user must not be able to read. On POSIX systems
	// this is the 0600 mode; on Windows POSIX bits do not exist and access is
	// governed by ACLs, so only what each platform can actually observe is
	// asserted.
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	switch runtime.GOOS {
	case "windows":
		if info.Mode()&os.ModeType != 0 {
			t.Errorf("mode = %v, want a regular file", info.Mode())
		}
	default:
		if info.Mode().Perm() != 0o600 {
			t.Errorf("saved file mode = %04o, want 0600", info.Mode().Perm())
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("saved file mode = %04o, group or world readable", info.Mode().Perm())
		}
	}
}

func TestSaveFailurePreservesPreviousContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")

	if err := Save(path, &Config{Lang: LangValencian}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the saved config: %v", err)
	}

	// A nil config fails before anything is written, the same shape as a
	// failure mid-way: the previous file must survive untouched and no
	// temporary file may remain.
	if err := Save(path, nil); err == nil {
		t.Fatal("Save(nil) = nil error, want an error")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the config after the failed save: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("the failed save modified the previous content:\nbefore: %q\nafter:  %q", before, after)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.toml" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory contains %v, want only config.toml (no temp file left behind)", names)
	}
}

func TestSaveFailureOnReadOnlyDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		// On Windows a read-only directory does not stop a process with
		// write access (ACLs govern it), so the POSIX failure path cannot be
		// reproduced portably.
		t.Skip("a read-only directory does not block writes on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the saved config: %v", err)
	}

	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	if err := Save(path, &Config{Lang: LangValencian}); err == nil {
		t.Fatal("Save() into a read-only directory, want an error")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the config after the failed save: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("the failed save modified the previous content:\nbefore: %q\nafter:  %q", before, after)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.toml" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory contains %v, want only config.toml (no temp file left behind)", names)
	}
}

func TestSaveCreatesParentDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "config", "nested")
	path := filepath.Join(dir, "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the saved config does not exist: %v", err)
	}
}
