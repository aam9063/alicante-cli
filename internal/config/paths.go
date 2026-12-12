package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// AppDir is the directory name under every base directory
// ($XDG_CONFIG_HOME/alicante-cli/, and so on).
const AppDir = "alicante-cli"

// File names of everything this package manages.
const (
	// ConfigFileName is the TOML configuration file.
	ConfigFileName = "config.toml"
	// ProfilesFileName is the optional profiles file for appointments
	// (docs/ARRANQUE.md §7.3). It is personal data, so it is 0600 like the
	// config file (P-07).
	ProfilesFileName = "profiles.toml"
	// DataFileName is the local SQLite database.
	DataFileName = "alicante.db"
)

// RepoURL is the public repository, used by UserAgent (P-06).
const RepoURL = "https://github.com/aam9063/alicante-cli"

// EnvLookup returns the value of an environment variable, or the empty string
// when the variable is unset. It exists so tests can drive path resolution
// with an injected table instead of the real process environment.
type EnvLookup func(key string) string

// OSEnv is the default EnvLookup backed by the process environment.
func OSEnv(key string) string { return os.Getenv(key) }

// Paths holds the local storage locations of alicante-cli, per
// docs/ARRANQUE.md §7:
//
//	config:   $XDG_CONFIG_HOME/alicante-cli/config.toml
//	profiles: $XDG_CONFIG_HOME/alicante-cli/profiles.toml
//	data:     $XDG_DATA_HOME/alicante-cli/alicante.db
//	cache:    $XDG_CACHE_HOME/alicante-cli/
type Paths struct {
	// ConfigPath is the path of the TOML configuration file.
	ConfigPath string
	// ProfilesPath is the path of the optional profiles file for
	// appointments. It lives next to the config file because it is personal
	// data kept in the private config directory (P-07).
	ProfilesPath string
	// DataPath is the path of the local database (index, watch state).
	DataPath string
	// CacheDir is the directory that holds per-source cached responses.
	CacheDir string
}

// ResolvePaths resolves the storage locations honouring the XDG base directory
// variables. Relative XDG values are ignored, as the XDG specification demands.
//
// Fallbacks when a variable is unset or relative:
//
//   - On Windows, %AppData% for config and data and %LocalAppData% for cache,
//     the same locations os.UserConfigDir and os.UserCacheDir resolve to.
//     XDG-style dot directories under the home directory are never invented
//     there.
//   - Otherwise $HOME with the conventional suffixes .config, .local/share
//     and .cache. On Linux this is the XDG default; on macOS it is this
//     tool's chosen convention, not a platform standard: macOS has no
//     standard configuration location, so the tool honours the XDG variables
//     when they are set and otherwise falls back to XDG-style directories
//     under $HOME (the same choice trafico-cli makes, per ARRANQUE §7.1).
//
// ResolvePaths never touches the filesystem; use EnsureDirs to create the
// directories.
func ResolvePaths(lookup EnvLookup) (Paths, error) {
	if lookup == nil {
		lookup = OSEnv
	}

	var (
		configBase, dataBase, cacheBase string
		err                             error
	)
	switch runtime.GOOS {
	case "windows":
		if configBase, err = windowsBase(lookup, "XDG_CONFIG_HOME", "AppData"); err != nil {
			return Paths{}, err
		}
		if dataBase, err = windowsBase(lookup, "XDG_DATA_HOME", "AppData"); err != nil {
			return Paths{}, err
		}
		if cacheBase, err = windowsBase(lookup, "XDG_CACHE_HOME", "LocalAppData"); err != nil {
			return Paths{}, err
		}
	default:
		if configBase, err = unixBase(lookup, "XDG_CONFIG_HOME", ".config"); err != nil {
			return Paths{}, err
		}
		if dataBase, err = unixBase(lookup, "XDG_DATA_HOME", filepath.Join(".local", "share")); err != nil {
			return Paths{}, err
		}
		if cacheBase, err = unixBase(lookup, "XDG_CACHE_HOME", ".cache"); err != nil {
			return Paths{}, err
		}
	}

	return Paths{
		ConfigPath:   filepath.Join(configBase, AppDir, ConfigFileName),
		ProfilesPath: filepath.Join(configBase, AppDir, ProfilesFileName),
		DataPath:     filepath.Join(dataBase, AppDir, DataFileName),
		CacheDir:     filepath.Join(cacheBase, AppDir),
	}, nil
}

// unixBase resolves one base directory on Unix-like systems (Linux and macOS):
// the XDG variable when it holds an absolute path, otherwise the home
// directory plus suffix.
func unixBase(lookup EnvLookup, xdgVar, suffix string) (string, error) {
	if base := absolute(lookup(xdgVar)); base != "" {
		return base, nil
	}
	home := lookup("HOME")
	if home == "" {
		return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and HOME is not set", xdgVar)
	}
	return filepath.Join(home, suffix), nil
}

// windowsBase resolves one base directory on Windows: the XDG variable when it
// holds an absolute path, otherwise the given well-known variable (%AppData%
// or %LocalAppData%), which is where os.UserConfigDir and os.UserCacheDir
// point.
func windowsBase(lookup EnvLookup, xdgVar, shellVar string) (string, error) {
	if base := absolute(lookup(xdgVar)); base != "" {
		return base, nil
	}
	base := lookup(shellVar)
	if base == "" {
		return "", fmt.Errorf("config: cannot determine the base directory: %s is unset and %%%s%% is not set", xdgVar, shellVar)
	}
	return base, nil
}

// absolute returns dir only when it is a non-empty absolute path; relative XDG
// values must be ignored per the XDG base directory specification.
func absolute(dir string) string {
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// EnsureDirs creates the directories behind every path (config, data and
// cache) with permission 0700, because they hold personal data (P-07). It is
// idempotent. An existing directory with wider permissions is a loud error,
// the same auditable rule as the file permission check in Load: MkdirAll
// neither checks nor corrects a directory that was created wider.
func (p Paths) EnsureDirs() error {
	dirs := []string{
		filepath.Dir(p.ConfigPath),
		filepath.Dir(p.DataPath),
		p.CacheDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("config: cannot create directory %s: %w", dir, err)
		}
		if err := checkPrivateDirPermissions(dir); err != nil {
			return err
		}
	}
	return nil
}
