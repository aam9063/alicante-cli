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
	for _, id := range []string{"version", "runtime", "config", "profiles", "data", "cache", "config-loaded", "schemas", "tramitar-sessions", "clave", "sources"} {
		checkOf(t, res, id)
	}
	if got := checkOf(t, res, "tramitar-sessions"); got.Status != DoctorMissing {
		t.Errorf("tramitar-sessions status = %q, want missing on a fresh installation", got.Status)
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

// placeDoctorTramitarSession lays out one session the way a real session
// leaves it: 0700 directories, 0600 files, a profile and a nested capture.
// The record names the cdp provider so the cdp reconnect is refused with
// ALICANTE_BROWSER_CDP unset before any dial: the diagnosis never touches
// the network, not even loopback.
func placeDoctorTramitarSession(t *testing.T, paths config.Paths, id string) string {
	t.Helper()
	dir := filepath.Join(filepath.Dir(paths.DataPath), "sesiones", id)
	if err := os.MkdirAll(filepath.Join(dir, "perfil"), 0o700); err != nil {
		t.Fatalf("creating the profile dir: %v", err)
	}
	nested := filepath.Join(dir, "capturas", "anidada")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatalf("creating the nested captures dir: %v", err)
	}
	record := `{"id":"` + id + `","tramite_id":"empadronamiento","tramite_name":"Certificado de empadronamiento","provider":"cdp","created_at":"2026-12-21T10:00:00Z","expires_at":"2026-12-21T10:20:00Z","ttl_minutes":20,"phase":"form","sede_domains":["sede.ejemplo.es"]}`
	if err := os.WriteFile(filepath.Join(dir, "sesion.json"), []byte(record), 0o600); err != nil {
		t.Fatalf("writing the record: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "conexion"), []byte("ws://127.0.0.1:9222/devtools/browser/fake-id\n"), 0o600); err != nil {
		t.Fatalf("writing the connection file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "perfil", "Preferences"), []byte("{}"), 0o600); err != nil {
		t.Fatalf("writing the profile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "captura-1.png"), []byte("png"), 0o600); err != nil {
		t.Fatalf("writing the nested capture: %v", err)
	}
	return dir
}

// TestDoctorReportsTramitarSessionsWithTheCleanHint: with sessions on disk
// the diagnosis counts them and names the honest way to delete them.
func TestDoctorReportsTramitarSessionsWithTheCleanHint(t *testing.T) {
	paths, _ := doctorTempHome(t)
	t.Setenv("ALICANTE_BROWSER_CDP", "")
	placeDoctorTramitarSession(t, paths, strings.Repeat("a", 32))
	placeDoctorTramitarSession(t, paths, strings.Repeat("b", 32))
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorOK {
		t.Errorf("tramitar-sessions status = %q, want ok (detail: %s)", got.Status, got.Detail)
	}
	if !strings.Contains(got.Detail, "2 sesiones") {
		t.Errorf("detail %q does not count the two sessions", got.Detail)
	}
	if !strings.Contains(got.Detail, "alicante doctor --clean") {
		t.Errorf("detail %q does not name the honest way to clean them", got.Detail)
	}
	if !strings.Contains(got.Path, "sesiones") {
		t.Errorf("path = %q, want the sessions root", got.Path)
	}
}

// TestDoctorCleanRemovesTheWholeSessionsTreeAndLeavesOtherPaths: --clean
// deletes the whole sesiones root (ficha, conexión, perfil y capturas
// anidadas) and leaves the config, the cache and the data DB untouched.
func TestDoctorCleanRemovesTheWholeSessionsTreeAndLeavesOtherPaths(t *testing.T) {
	paths, _ := doctorTempHome(t)
	t.Setenv("ALICANTE_BROWSER_CDP", "")
	if err := os.WriteFile(paths.ConfigPath, []byte("lang = \"es\"\n"), 0o600); err != nil {
		t.Fatalf("writing the config: %v", err)
	}
	if err := os.MkdirAll(paths.CacheDir, 0o700); err != nil {
		t.Fatalf("creating the cache dir: %v", err)
	}
	cacheFile := filepath.Join(paths.CacheDir, "cache.json")
	if err := os.WriteFile(cacheFile, []byte(`{"cache":true}`), 0o600); err != nil {
		t.Fatalf("writing the cache: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(paths.DataPath), 0o700); err != nil {
		t.Fatalf("creating the data dir: %v", err)
	}
	if err := os.WriteFile(paths.DataPath, []byte("sqlite"), 0o600); err != nil {
		t.Fatalf("writing the data DB: %v", err)
	}
	placeDoctorTramitarSession(t, paths, strings.Repeat("c", 32))
	root := filepath.Join(filepath.Dir(paths.DataPath), "sesiones")

	a := New("1.2.3")
	res, err := a.DoctorWith(DoctorOptions{Clean: true})
	if err != nil {
		t.Fatalf("DoctorWith(Clean): %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("the sessions root still exists after --clean: %v", err)
	}
	for label, p := range map[string]string{"config": paths.ConfigPath, "cache": cacheFile, "data": paths.DataPath} {
		if data, err := os.ReadFile(p); err != nil {
			t.Errorf("--clean touched the %s path %s: %v", label, p, err)
		} else if len(data) == 0 {
			t.Errorf("--clean emptied the %s path %s", label, p)
		}
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorOK {
		t.Errorf("tramitar-sessions status = %q, want ok after --clean (detail: %s)", got.Status, got.Detail)
	}
	// JD-A-005: one removed session is said in singular.
	if want := "Se ha borrado 1 sesión de tramitar (ficha, conexión, perfil y capturas)."; got.Detail != want {
		t.Errorf("detail = %q, want %q", got.Detail, want)
	}
}

// TestDoctorCleanWithNoSessionsDirIsFine: an absent sesiones root is not an
// error for --clean and the check stays honest about there being nothing.
func TestDoctorCleanWithNoSessionsDirIsFine(t *testing.T) {
	doctorTempHome(t)
	a := New("1.2.3")
	res, err := a.DoctorWith(DoctorOptions{Clean: true})
	if err != nil {
		t.Fatalf("DoctorWith(Clean): %v", err)
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorMissing {
		t.Errorf("tramitar-sessions status = %q, want missing when there is nothing to clean (detail: %s)", got.Status, got.Detail)
	}
	if strings.Contains(got.Detail, "alicante doctor --clean") {
		t.Errorf("detail %q names --clean when there is nothing to clean", got.Detail)
	}
}

// TestDoctorReportsUnreadableTramitarSessions: a sesiones path that is not
// a readable directory is an error, never a silent zero.
func TestDoctorReportsUnreadableTramitarSessions(t *testing.T) {
	paths, _ := doctorTempHome(t)
	root := filepath.Join(filepath.Dir(paths.DataPath), "sesiones")
	if err := os.MkdirAll(filepath.Dir(root), 0o700); err != nil {
		t.Fatalf("creating the data dir: %v", err)
	}
	if err := os.WriteFile(root, []byte("no es una carpeta"), 0o600); err != nil {
		t.Fatalf("writing a file where sesiones goes: %v", err)
	}
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorError {
		t.Errorf("tramitar-sessions status = %q, want error (detail: %s)", got.Status, got.Detail)
	}
}

// TestDoctorCleanErrorsWhenTheSessionsPathIsNotADir: --clean refuses to
// delete a path that is not the sessions directory, and the refusal is
// reported inside the tramitar-sessions check as a problem: the rest of the
// diagnosis still renders and DoctorWith does not fail (JD-A-006).
func TestDoctorCleanErrorsWhenTheSessionsPathIsNotADir(t *testing.T) {
	paths, _ := doctorTempHome(t)
	root := filepath.Join(filepath.Dir(paths.DataPath), "sesiones")
	if err := os.MkdirAll(filepath.Dir(root), 0o700); err != nil {
		t.Fatalf("creating the data dir: %v", err)
	}
	if err := os.WriteFile(root, []byte("no es una carpeta"), 0o600); err != nil {
		t.Fatalf("writing a file where sesiones goes: %v", err)
	}
	a := New("1.2.3")
	res, err := a.DoctorWith(DoctorOptions{Clean: true})
	if err != nil {
		t.Fatalf("DoctorWith(Clean) must not fail: the clean problem goes in the check (%v)", err)
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorError {
		t.Errorf("tramitar-sessions status = %q, want error for a clean that could not run (detail: %s)", got.Status, got.Detail)
	}
	if !strings.Contains(got.Detail, "no es una carpeta") {
		t.Errorf("detail %q does not say why the clean failed", got.Detail)
	}
	for _, id := range []string{"version", "runtime", "config", "data", "cache", "schemas", "clave", "sources"} {
		checkOf(t, res, id)
	}
	if _, err := os.Stat(root); err != nil {
		t.Errorf("the path that is not a directory was deleted: %v", err)
	}
}

// TestDoctorRefusesASymlinkedSessionsRoot: a sesiones root that is a symlink
// is refused, never followed (JD-A-003): neither the check nor --clean
// touches what the link points to.
func TestDoctorRefusesASymlinkedSessionsRoot(t *testing.T) {
	paths, _ := doctorTempHome(t)
	t.Setenv("ALICANTE_BROWSER_CDP", "")
	target := t.TempDir()
	targetSession := filepath.Join(target, strings.Repeat("f", 32))
	if err := os.MkdirAll(filepath.Join(targetSession, "perfil"), 0o700); err != nil {
		t.Fatalf("creating the target session: %v", err)
	}
	if err := os.WriteFile(filepath.Join(targetSession, "sesion.json"), []byte(`{"id":"`+strings.Repeat("f", 32)+`"}`), 0o600); err != nil {
		t.Fatalf("writing the target record: %v", err)
	}
	root := filepath.Join(filepath.Dir(paths.DataPath), "sesiones")
	if err := os.MkdirAll(filepath.Dir(root), 0o700); err != nil {
		t.Fatalf("creating the data dir: %v", err)
	}
	if err := os.Symlink(target, root); err != nil {
		t.Skipf("symlinks are not available here: %v", err)
	}
	a := New("1.2.3")
	res, err := a.Doctor()
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	got := checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorError {
		t.Errorf("tramitar-sessions status = %q, want error for a symlinked root (detail: %s)", got.Status, got.Detail)
	}
	if !strings.Contains(strings.ToLower(got.Detail), "enlace simbólico") {
		t.Errorf("detail %q does not name the symlink", got.Detail)
	}
	res, err = a.DoctorWith(DoctorOptions{Clean: true})
	if err != nil {
		t.Fatalf("DoctorWith(Clean): %v", err)
	}
	got = checkOf(t, res, "tramitar-sessions")
	if got.Status != DoctorError {
		t.Errorf("tramitar-sessions status = %q, want error after --clean on a symlinked root (detail: %s)", got.Status, got.Detail)
	}
	if !strings.Contains(strings.ToLower(got.Detail), "enlace simbólico") {
		t.Errorf("detail %q does not name the symlink", got.Detail)
	}
	if _, err := os.Stat(targetSession); err != nil {
		t.Errorf("--clean followed the symlink and removed the target contents: %v", err)
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != 1 {
		t.Errorf("--clean touched the target of the symlink: %d entries, err %v", len(entries), err)
	}
}
