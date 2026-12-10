package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/pelletier/go-toml/v2"
)

// Save writes cfg to path atomically: it serialises to a temporary file in
// the same directory, fsyncs, closes, sets 0600 and renames over the target.
// A crash mid-write therefore leaves either the old file or the new one,
// never half of either. The cleanup covers every error path; a process crash
// can still leave a temporary file behind (its random name means a later
// write does not reuse it, but it holds nothing that the target file lacks).
func Save(path string, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config: cannot save a nil config to %s", path)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config: cannot save an invalid configuration: %w", err)
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("config: cannot serialise config for %s: %w", path, err)
	}
	return writeAtomic(path, data)
}

// writeAtomic writes data to path with the atomic 0600 pattern shared by the
// config file and the profiles file (docs/ARRANQUE.md §7.1): a temporary file
// in the same directory, fsynced and renamed over the target, so a crash
// never leaves a half-written file. Every error path removes the temporary
// file; only a process crash can leave one behind.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	// The directory holds personal data, so it must be private (P-07).
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("config: cannot create directory %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("config: cannot create temporary file for %s: %w", path, err)
	}
	tmpName := tmp.Name()
	// Best effort cleanup: after a successful rename this file no longer
	// exists and the removal fails silently.
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("config: cannot write temporary file for %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("config: cannot flush temporary file for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("config: cannot close temporary file for %s: %w", path, err)
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return fmt.Errorf("config: cannot set permissions on the temporary file for %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("config: cannot replace %s atomically: %w", path, err)
	}
	// Flush the directory so the rename itself is durable before Save
	// reports success. Deliberately ignored: the rename has already
	// happened, so a filesystem that cannot sync directories (or Windows,
	// where syncDir is a no-op) must never fail the write.
	_ = syncDir(dir)
	return nil
}

// syncDir opens a directory and fsyncs it, the POSIX way to make a rename
// into it durable. It is a no-op on Windows, where a directory cannot be
// opened for syncing; the caller discards the error regardless.
func syncDir(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
