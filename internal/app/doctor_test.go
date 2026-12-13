package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/config"
)

// doctorTempHome points the local paths at a scratch directory and returns the
// paths the run resolved, so each test can create (or break) exactly one of
// them.
func doctorTempHome(t *testing.T) (config.Paths, string) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("XDG_DATA_HOME", base)
	t.Setenv("XDG_CACHE_HOME", base)
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		t.Fatalf("ResolvePaths: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(paths.ConfigPath), 0o700); err != nil {
		t.Fatalf("creating the config directory: %v", err)
	}
	return paths, base
}

// checkOf finds one check by id.
func checkOf(t *testing.T, res DoctorResult, id string) DoctorCheck {
	t.Helper()
	for _, c := range res.Checks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("the diagnosis has no %q check", id)
	return DoctorCheck{}
}

// TestDoctorOnAFreshInstallation pins the states of a machine where nothing has
// run yet: every local file is missing, the diagnosis says so, and the two
// checks that would need the network are unchecked instead of probed (S3, S4).
func TestDoctorOnAFreshInstallation(t *testing.T) {
	doctorTempHome(t)
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	if res.Version != "1.2.3" {
		t.Errorf("version = %q, want the one the app was built with", res.Version)
	}
	for _, id := range []string{"version", "runtime", "config", "profiles", "data", "cache", "config-loaded", "schemas", "clave", "sources"} {
		checkOf(t, res, id)
	}
	if got := checkOf(t, res, "config"); got.Status != DoctorMissing {
		t.Errorf("config status = %q, want missing on a fresh installation", got.Status)
	}
	if got := checkOf(t, res, "config-loaded"); got.Status != DoctorMissing {
		t.Errorf("config-loaded status = %q, want missing (the defaults rule)", got.Status)
	}
	for _, id := range []string{"clave", "sources"} {
		if got := checkOf(t, res, id); got.Status != DoctorUnchecked {
			t.Errorf("%s status = %q, want unchecked: doctor never probes the network", id, got.Status)
		}
	}
	if got := checkOf(t, res, "schemas"); got.Status != DoctorOK {
		t.Errorf("schemas status = %q, want ok: the binary carries them", got.Status)
	}
}

// TestDoctorReadsTheConfiguration pins the loaded check: it counts what the
// file carries (language, own TTLs, saved watches) and never prints values.
func TestDoctorReadsTheConfiguration(t *testing.T) {
	paths, _ := doctorTempHome(t)
	body := "lang = \"va\"\n\n[[watches]]\nid = \"vigilancia-notice-ordenanza\"\ntype = \"notice\"\nsubject = \"ordenanza\"\nevery = \"30m\"\nsinks = [\"stdout\"]\n"
	if err := os.WriteFile(paths.ConfigPath, []byte(body), 0o600); err != nil {
		t.Fatalf("writing the config: %v", err)
	}
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	got := checkOf(t, res, "config-loaded")
	if got.Status != DoctorOK {
		t.Fatalf("config-loaded status = %q, want ok (detail: %s)", got.Status, got.Detail)
	}
	if !strings.Contains(got.Detail, "idioma va") {
		t.Errorf("detail %q does not name the language it read", got.Detail)
	}
	if !strings.Contains(got.Detail, "1 vigilancias guardadas") {
		t.Errorf("detail %q does not count the saved watches", got.Detail)
	}
}

// TestDoctorReportsABrokenConfiguration: a configuration path that is a
// directory is an error, not a silent default (S4).
func TestDoctorReportsABrokenConfiguration(t *testing.T) {
	paths, _ := doctorTempHome(t)
	if err := os.MkdirAll(paths.ConfigPath, 0o700); err != nil {
		t.Fatalf("creating a directory where the config file goes: %v", err)
	}
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	if got := checkOf(t, res, "config"); got.Status != DoctorError {
		t.Errorf("config status = %q, want error for a directory", got.Status)
	}
}
