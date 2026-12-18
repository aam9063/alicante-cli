package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func testLookup(env map[string]string) EnvLookup {
	return func(key string) string { return env[key] }
}

// baseEnv provides the fallback variables of every platform so the cases
// below only need to set the XDG variable under test. HOME is the POSIX
// fallback and AppData/LocalAppData the Windows one: carrying both keeps the
// table platform-agnostic instead of silently depending on the host.
func baseEnv() map[string]string {
	return map[string]string{
		"HOME":         "/home/test",
		"AppData":      `C:\AppData`,
		"LocalAppData": `C:\LocalAppData`,
	}
}

// wrapBase merges extra environment entries over baseEnv so the fallback of
// either platform resolves without touching the real environment.
func wrapBase(extra map[string]string) map[string]string {
	env := baseEnv()
	for k, v := range extra {
		env[k] = v
	}
	return env
}

func TestResolvePathsHonoursXDGVariables(t *testing.T) {
	configBase := filepath.Join(t.TempDir(), "config")
	dataBase := filepath.Join(t.TempDir(), "data")
	cacheBase := filepath.Join(t.TempDir(), "cache")
	tests := []struct {
		name string
		env  map[string]string
		want Paths
	}{
		{
			name: "config",
			env:  wrapBase(map[string]string{"XDG_CONFIG_HOME": configBase}),
			want: Paths{ConfigPath: filepath.Join(configBase, AppDir, "config.toml")},
		},
		{
			name: "profiles",
			env:  wrapBase(map[string]string{"XDG_CONFIG_HOME": configBase}),
			want: Paths{ProfilesPath: filepath.Join(configBase, AppDir, "profiles.toml")},
		},
		{
			name: "data",
			env:  wrapBase(map[string]string{"XDG_DATA_HOME": dataBase}),
			want: Paths{DataPath: filepath.Join(dataBase, AppDir, "alicante.db")},
		},
		{
			name: "cache",
			env:  wrapBase(map[string]string{"XDG_CACHE_HOME": cacheBase}),
			want: Paths{CacheDir: filepath.Join(cacheBase, AppDir)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ResolvePaths(testLookup(tt.env))
			if err != nil {
				t.Fatalf("ResolvePaths() error = %v", err)
			}
			if tt.want.ConfigPath != "" && got.ConfigPath != tt.want.ConfigPath {
				t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, tt.want.ConfigPath)
			}
			if tt.want.ProfilesPath != "" && got.ProfilesPath != tt.want.ProfilesPath {
				t.Errorf("ProfilesPath = %q, want %q", got.ProfilesPath, tt.want.ProfilesPath)
			}
			if tt.want.DataPath != "" && got.DataPath != tt.want.DataPath {
				t.Errorf("DataPath = %q, want %q", got.DataPath, tt.want.DataPath)
			}
			if tt.want.CacheDir != "" && got.CacheDir != tt.want.CacheDir {
				t.Errorf("CacheDir = %q, want %q", got.CacheDir, tt.want.CacheDir)
			}
		})
	}
}

func TestResolvePathsIgnoresRelativeXDGValues(t *testing.T) {
	// The XDG base directory specification says relative values must be ignored.
	home := t.TempDir()
	env := baseEnv()
	env["HOME"] = home
	env["XDG_CONFIG_HOME"] = "relative/path"
	env["XDG_DATA_HOME"] = "relative/path"
	env["XDG_CACHE_HOME"] = "relative/path"
	lookup := testLookup(env)
	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	for _, path := range []string{got.ConfigPath, got.ProfilesPath, got.DataPath, got.CacheDir} {
		if strings.Contains(path, "relative") {
			t.Errorf("path %q uses the relative XDG value, want it ignored", path)
		}
	}
	if runtime.GOOS != "windows" && !strings.HasPrefix(got.ConfigPath, home) {
		t.Errorf("ConfigPath = %q, want the %q fallback", got.ConfigPath, home)
	}
}

func TestResolvePathsFallsBackWhenXDGUnset(t *testing.T) {
	home := t.TempDir()
	env := baseEnv()
	env["HOME"] = home
	lookup := testLookup(env)

	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	if runtime.GOOS == "windows" {
		// On Windows the fallback is %AppData% / %LocalAppData% (the same
		// locations os.UserConfigDir and os.UserCacheDir resolve to); HOME
		// is irrelevant there. Covered by TestResolvePathsWindowsFallback.
		return
	}

	wantConfig := filepath.Join(home, ".config", AppDir, "config.toml")
	wantProfiles := filepath.Join(home, ".config", AppDir, "profiles.toml")
	wantData := filepath.Join(home, ".local", "share", AppDir, "alicante.db")
	wantCache := filepath.Join(home, ".cache", AppDir)
	if got.ConfigPath != wantConfig {
		t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, wantConfig)
	}
	if got.ProfilesPath != wantProfiles {
		t.Errorf("ProfilesPath = %q, want %q", got.ProfilesPath, wantProfiles)
	}
	if got.DataPath != wantData {
		t.Errorf("DataPath = %q, want %q", got.DataPath, wantData)
	}
	if got.CacheDir != wantCache {
		t.Errorf("CacheDir = %q, want %q", got.CacheDir, wantCache)
	}
}

func TestResolvePathsWindowsFallback(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows fallback only applies on Windows")
	}
	appData := t.TempDir()
	localAppData := t.TempDir()
	lookup := testLookup(map[string]string{
		"AppData":       appData,
		"LocalAppData":  localAppData,
		"XDG_DATA_HOME": "", // never invented on Windows
	})

	got, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	wantConfig := filepath.Join(appData, AppDir, "config.toml")
	wantProfiles := filepath.Join(appData, AppDir, "profiles.toml")
	wantData := filepath.Join(appData, AppDir, "alicante.db")
	wantCache := filepath.Join(localAppData, AppDir)
	if got.ConfigPath != wantConfig {
		t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, wantConfig)
	}
	if got.ProfilesPath != wantProfiles {
		t.Errorf("ProfilesPath = %q, want %q", got.ProfilesPath, wantProfiles)
	}
	if got.DataPath != wantData {
		t.Errorf("DataPath = %q, want %q", got.DataPath, wantData)
	}
	if got.CacheDir != wantCache {
		t.Errorf("CacheDir = %q, want %q", got.CacheDir, wantCache)
	}
}

func TestResolvePathsFailsWithoutAnyBase(t *testing.T) {
	// No XDG variable and no HOME (or AppData on Windows) must be a loud error,
	// never a path relative to the working directory.
	lookup := testLookup(map[string]string{
		"HOME":         "",
		"AppData":      "",
		"LocalAppData": "",
	})
	if _, err := ResolvePaths(lookup); err == nil {
		t.Fatal("ResolvePaths() with no resolvable base directory, want error")
	}
}

func TestEnsureDirsCreatesDirectories(t *testing.T) {
	base := t.TempDir()
	lookup := testLookup(map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(base, "config"),
		"XDG_DATA_HOME":   filepath.Join(base, "data"),
		"XDG_CACHE_HOME":  filepath.Join(base, "cache"),
	})
	paths, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}

	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs() error = %v", err)
	}

	dirs := []string{
		filepath.Dir(paths.ConfigPath),
		filepath.Dir(paths.DataPath),
		paths.CacheDir,
	}
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("directory %s was not created: %v", dir, err)
		}
		if !info.IsDir() {
			t.Errorf("%s is not a directory", dir)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
			t.Errorf("directory %s has mode %04o, want 0700", dir, info.Mode().Perm())
		}
	}
}

func TestEnsureDirsRejectsWideDirectoryPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	// MkdirAll neither checks nor corrects a directory that already exists
	// with wider permissions: EnsureDirs must catch it with the same loud,
	// auditable error as the file permission check in Load.
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "config", AppDir), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	lookup := testLookup(map[string]string{
		"XDG_CONFIG_HOME": filepath.Join(base, "config"),
		"XDG_DATA_HOME":   filepath.Join(base, "data"),
		"XDG_CACHE_HOME":  filepath.Join(base, "cache"),
	})
	paths, err := ResolvePaths(lookup)
	if err != nil {
		t.Fatalf("ResolvePaths() error = %v", err)
	}
	err = paths.EnsureDirs()
	if err == nil {
		t.Fatal("EnsureDirs() over an existing 0755 directory, want an error")
	}
	if !strings.Contains(err.Error(), "0700") {
		t.Errorf("EnsureDirs() error = %q, want it to mention 0700", err.Error())
	}
}

// TestUnixBaseFallback exercises the POSIX fallback directly, so the Linux
// behaviour is covered even when the suite runs on Windows. Without this, a
// POSIX-only regression is invisible locally and only CI can catch it.
func TestUnixBaseFallback(t *testing.T) {
	// The XDG variable wins when it holds an absolute path. The path comes
	// from TempDir so it is absolute on every platform: this helper is about
	// the precedence rule, not about POSIX path syntax.
	abs := t.TempDir()
	got, err := unixBase(testLookup(map[string]string{
		"XDG_DATA_HOME": abs,
		"HOME":          filepath.Join(string(filepath.Separator), "home", "test"),
	}), "XDG_DATA_HOME", filepath.Join(".local", "share"))
	if err != nil {
		t.Fatalf("unixBase() error = %v", err)
	}
	if got != abs {
		t.Errorf("unixBase() = %q, want %q", got, abs)
	}

	// HOME plus the conventional suffix is the fallback.
	home := filepath.Join(string(filepath.Separator), "home", "test")
	got, err = unixBase(testLookup(map[string]string{"HOME": home}),
		"XDG_DATA_HOME", filepath.Join(".local", "share"))
	if err != nil {
		t.Fatalf("unixBase() fallback error = %v", err)
	}
	if want := filepath.Join(home, ".local", "share"); got != want {
		t.Errorf("unixBase() fallback = %q, want %q", got, want)
	}

	// With neither set there is no base to guess from, and it must say so.
	if _, err := unixBase(testLookup(nil), "XDG_DATA_HOME", ".cache"); err == nil {
		t.Fatal("unixBase() without XDG nor HOME, want an error")
	}
}

// TestWindowsBaseFallback covers the other platform's path the same way.
func TestWindowsBaseFallback(t *testing.T) {
	got, err := windowsBase(testLookup(map[string]string{"AppData": `C:\AppData`}), "XDG_CONFIG_HOME", "AppData")
	if err != nil {
		t.Fatalf("windowsBase() error = %v", err)
	}
	if want := `C:\AppData`; got != want {
		t.Errorf("windowsBase() = %q, want %q", got, want)
	}
	if _, err := windowsBase(testLookup(nil), "XDG_CONFIG_HOME", "AppData"); err == nil {
		t.Fatal("windowsBase() without XDG nor AppData, want an error")
	}
}

func TestOSEnvReadsProcessEnvironment(t *testing.T) {
	t.Setenv("ALICANTE_CONFIG_TEST_ENV", "value")
	if got := OSEnv("ALICANTE_CONFIG_TEST_ENV"); got != "value" {
		t.Errorf("OSEnv() = %q, want %q", got, "value")
	}
	if got := OSEnv("ALICANTE_CONFIG_TEST_ENV_UNSET"); got != "" {
		t.Errorf("OSEnv() of an unset variable = %q, want empty", got)
	}
}
