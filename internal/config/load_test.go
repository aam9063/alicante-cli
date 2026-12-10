package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	// A missing config file is not an error: the CLI works out of the box.
	cfg, err := Load(filepath.Join(t.TempDir(), "config.toml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Equal(Default()) {
		t.Errorf("Load() of a missing file = %+v, want the compiled defaults", cfg)
	}
}

func TestLoadReadsSavedConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	want := &Config{
		Lang:  LangValencian,
		Cache: map[string]Duration{"edictos": Duration(15 * time.Minute)},
	}
	if err := Save(path, want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !got.Equal(want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadMergesOverDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("lang = 'va'\n\n[cache]\nedictos = '15m'\n"), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Lang != LangValencian {
		t.Errorf("Lang = %q, want %q", got.Lang, LangValencian)
	}
	if got.Cache["edictos"] != Duration(15*time.Minute) {
		t.Errorf("Cache[edictos] = %v, want 15m", got.Cache["edictos"])
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	// A typo silently ignored is a config bug the user cannot see.
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("lang = 'es'\nlan = 'va'\n"), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() of a config with an unknown key, want an error")
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("lang = 'fr'\n"), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() of an invalid config, want an error")
	}
}

func TestLoadRejectsWidePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() of a 0644 config, want an error")
	}
	if !strings.Contains(err.Error(), "0600") {
		t.Errorf("Load() error = %q, want it to mention 0600", err.Error())
	}
}

func TestLoadAccepts0600Permissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := Load(path); err != nil {
		t.Fatalf("Load() of a 0600 config error = %v", err)
	}
}

func TestLoadRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil {
		t.Fatal("Load() of a directory, want an error")
	}
}

func TestLoadAccepts0600FileIn0755Directory(t *testing.T) {
	// Regression (PR #3 CI legs): t.TempDir() is 0755 on Linux and macOS and
	// so is ~/.config on most machines. Load validates the file's own mode
	// (0600); the 0700 rule applies only to the directory the package owns
	// (EnsureDirs), never to the caller-supplied directory holding the file.
	// On POSIX this test is the one that fails if the directory overreach
	// comes back; on Windows the permission assertions skip as before.
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Log("POSIX permission bits do not exist on Windows: the 0755 directory assertion is skipped and only Load() success is observed")
	} else if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("lang = 'va'\n"), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() of a 0600 config inside a 0755 directory error = %v", err)
	}
	if cfg.Lang != LangValencian {
		t.Errorf("Load() Lang = %q, want %q", cfg.Lang, LangValencian)
	}
}

func TestLoadMissingFileInMissingDirectoryReturnsDefaults(t *testing.T) {
	// The file itself does not exist, so the defaults apply; the parent
	// directory only gets created when something is saved.
	path := filepath.Join(t.TempDir(), "missing-dir", "config.toml")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Equal(Default()) {
		t.Errorf("Load() = %+v, want the compiled defaults", cfg)
	}
}
