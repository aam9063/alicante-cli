package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"

	"github.com/pelletier/go-toml/v2"
)

// rawConfig mirrors Config with an optional Lang so Load can tell "the file
// set this" from "the file left this at its zero value", which the merge over
// defaults needs (an explicit lang = ” must not restore the default "es",
// and an absent lang must keep it). Cache entries merge entry by entry, and
// the watches section loads whole (a file without watches keeps the empty
// list: the vigilances only live in the file).
type rawConfig struct {
	Lang    *string             `toml:"lang"`
	Cache   map[string]Duration `toml:"cache"`
	Watches *[]Watch            `toml:"watches"`
}

// Load reads the TOML configuration at path and merges it over the compiled
// defaults, so a file that only overrides one cache TTL keeps the rest.
//
// A missing file is not an error: the defaults are returned so the tool works
// out of the box. A file whose permissions are wider than 0600 is a loud
// error, because the config holds personal locations that must never be group
// or world readable (P-07); the check does not apply on Windows, where POSIX
// permission bits do not exist and access is governed by ACLs. Only the
// file's own mode is checked: the directory holding the file is whatever the
// caller resolved, and the 0700 rule applies to the directory this package
// owns (the one ResolvePaths/EnsureDirs create and return, checked by
// EnsureDirs), not to an arbitrary caller-supplied directory.
func Load(path string) (*Config, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("config: cannot read %s: %w", path, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("config: %s is a directory, want a TOML file", path)
	}
	if err := checkPrivatePermissions(path, info); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: cannot read %s: %w", path, err)
	}

	var raw rawConfig
	if err := strictDecode(data, &raw); err != nil {
		return nil, fmt.Errorf("config: %s is not a valid configuration: %w", path, err)
	}

	cfg := Default()
	if raw.Lang != nil {
		cfg.Lang = *raw.Lang
	}
	for name, ttl := range raw.Cache {
		cfg.Cache[name] = ttl
	}
	if raw.Watches != nil {
		cfg.Watches = *raw.Watches
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config: %s is invalid: %w", path, err)
	}
	return cfg, nil
}

// strictDecode parses strict TOML. Unknown keys are rejected because a typo
// silently ignored is a config bug the user cannot see.
func strictDecode(data []byte, target any) error {
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// checkPrivatePermissions reports an error when info shows permissions wider
// than 0600. It applies on POSIX systems only: on Windows the POSIX bits do
// not exist and access is governed by ACLs.
func checkPrivatePermissions(path string, info os.FileInfo) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("config: %s has permissions %04o, want 0600: it holds personal data and must not be group or world readable (run: chmod 600 %s)", path, info.Mode().Perm(), path)
	}
	return nil
}

// checkPrivateDirPermissions reports an error when the directory this
// package owns (the one ResolvePaths resolves and EnsureDirs creates, which
// holds the config, profiles and data files, P-07) exists with permissions
// wider than 0700: a group- or world-accessible directory exposes the files
// inside no matter what their own modes say. It is called only from
// EnsureDirs, never for an arbitrary caller-supplied directory that happens
// to hold a config or profiles file: t.TempDir() is 0755 on POSIX and so is
// ~/.config on most machines, and rejecting those would break every caller
// that keeps its files next to other tools' files. A missing directory
// passes, because MkdirAll creates it 0700. The same auditable rule and
// error style as checkPrivatePermissions, POSIX only.
func checkPrivateDirPermissions(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("config: cannot inspect the directory %s: %w", dir, err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("config: the directory %s has permissions %04o, want 0700: it holds personal data and must not be group or world accessible (run: chmod 700 %s)", dir, info.Mode().Perm(), dir)
	}
	return nil
}
