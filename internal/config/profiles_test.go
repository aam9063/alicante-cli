package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func profilePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "profiles.toml")
}

func TestLoadProfilesMissingFileIsEmpty(t *testing.T) {
	// Not having saved any profile is the normal case, not an error.
	got, err := LoadProfiles(profilePath(t))
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("LoadProfiles() = %v, want empty", got)
	}
}

func TestProfilesRoundTrip(t *testing.T) {
	path := profilePath(t)
	want := []Profile{
		{Name: "personal", Document: "12345678Z", Email: "yo@example.org"},
		{Name: "trabajo", Phone: "600000000"},
	}
	if err := SaveProfiles(path, want); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}
	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("LoadProfiles() = %v, want %v", got, want)
	}
	for i, p := range want {
		if !got[i].Equal(p) {
			t.Errorf("profile %d = %+v, want %+v", i, got[i], p)
		}
	}
}

func TestUpsertProfileAddsAndReplaces(t *testing.T) {
	path := profilePath(t)
	if err := UpsertProfile(path, Profile{Name: "personal", Document: "11111111H"}); err != nil {
		t.Fatalf("UpsertProfile() error = %v", err)
	}
	if err := UpsertProfile(path, Profile{Name: "trabajo", Phone: "600000000"}); err != nil {
		t.Fatalf("UpsertProfile() error = %v", err)
	}

	// An upsert over an existing name replaces it and keeps the order.
	if err := UpsertProfile(path, Profile{Name: "personal", Document: "22222222G", Email: "nueva@example.org"}); err != nil {
		t.Fatalf("UpsertProfile() error = %v", err)
	}

	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	want := []Profile{
		{Name: "personal", Document: "22222222G", Email: "nueva@example.org"},
		{Name: "trabajo", Phone: "600000000"},
	}
	if len(got) != len(want) {
		t.Fatalf("LoadProfiles() = %v, want %v", got, want)
	}
	for i, p := range want {
		if !got[i].Equal(p) {
			t.Errorf("profile %d = %+v, want %+v", i, got[i], p)
		}
	}
}

func TestUpsertProfileRejectsInvalidProfile(t *testing.T) {
	path := profilePath(t)
	if err := UpsertProfile(path, Profile{Document: "12345678Z"}); err == nil {
		t.Fatal("UpsertProfile() of a profile without a name, want an error")
	}
	// The rejected profile must not have been written.
	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("LoadProfiles() = %v, want empty (the rejected profile was written)", got)
	}
}

func TestFindProfile(t *testing.T) {
	path := profilePath(t)
	if err := SaveProfiles(path, []Profile{{Name: "personal", Document: "12345678Z"}}); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}

	got, found, err := FindProfile(path, "personal")
	if err != nil || !found {
		t.Fatalf("FindProfile() = (%+v, %v, %v), want the profile found", got, found, err)
	}
	want := Profile{Name: "personal", Document: "12345678Z"}
	if !got.Equal(want) {
		t.Errorf("FindProfile() = %+v, want %+v", got, want)
	}

	if _, found, err := FindProfile(path, "nadie"); err != nil || found {
		t.Errorf("FindProfile() of an unknown name = (profile=%v, found=%v, err=%v), want not found without error", got, found, err)
	}
}

func TestFindProfileMissingFile(t *testing.T) {
	if _, found, err := FindProfile(profilePath(t), "personal"); err != nil || found {
		t.Errorf("FindProfile() without a file = (found=%v, err=%v), want not found without error", found, err)
	}
}

func TestRemoveProfileKeepsFileWhenOthersRemain(t *testing.T) {
	path := profilePath(t)
	profiles := []Profile{
		{Name: "personal", Document: "12345678Z"},
		{Name: "trabajo", Phone: "600000000"},
	}
	if err := SaveProfiles(path, profiles); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}

	removed, err := RemoveProfile(path, "personal")
	if err != nil {
		t.Fatalf("RemoveProfile() error = %v", err)
	}
	if !removed {
		t.Error("RemoveProfile() removed = false, want true")
	}

	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	if len(got) != 1 || got[0].Name != "trabajo" {
		t.Errorf("LoadProfiles() = %v, want only trabajo", got)
	}
}

func TestRemoveLastProfileDeletesFile(t *testing.T) {
	// T4: the deletion leaves the directory clean: no empty profiles file and
	// no temporary leftovers.
	dir := t.TempDir()
	path := filepath.Join(dir, "profiles.toml")
	if err := SaveProfiles(path, []Profile{{Name: "personal", Document: "12345678Z"}}); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}

	removed, err := RemoveProfile(path, "personal")
	if err != nil {
		t.Fatalf("RemoveProfile() error = %v", err)
	}
	if !removed {
		t.Error("RemoveProfile() removed = false, want true")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the profiles file still exists after removing the last profile (stat error = %v)", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading directory: %v", err)
	}
	if len(entries) != 0 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory contains %v, want it empty", names)
	}
}

func TestRemoveProfileUnknownNameChangesNothing(t *testing.T) {
	path := profilePath(t)
	if err := SaveProfiles(path, []Profile{{Name: "personal", Document: "12345678Z"}}); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}

	removed, err := RemoveProfile(path, "nadie")
	if err != nil {
		t.Fatalf("RemoveProfile() error = %v", err)
	}
	if removed {
		t.Error("RemoveProfile() of an unknown name removed = true, want false")
	}
	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() error = %v", err)
	}
	if len(got) != 1 || got[0].Name != "personal" {
		t.Errorf("LoadProfiles() = %v, want the profile untouched", got)
	}
}

func TestRemoveProfileMissingFile(t *testing.T) {
	removed, err := RemoveProfile(profilePath(t), "personal")
	if err != nil || removed {
		t.Errorf("RemoveProfile() without a file = (removed=%v, err=%v), want false without error", removed, err)
	}
}

func TestProfilesFileNotReadableByOtherUsers(t *testing.T) {
	// T4: the profiles file holds personal data, so on POSIX it must be 0600;
	// on Windows only what the platform can observe is asserted.
	path := profilePath(t)
	if err := SaveProfiles(path, []Profile{{Name: "personal", Document: "12345678Z"}}); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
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
			t.Errorf("saved profiles file mode = %04o, want 0600", info.Mode().Perm())
		}
	}
}

func TestLoadProfilesAccepts0600FileIn0755Directory(t *testing.T) {
	// Regression (PR #3 CI legs), same rule as the config file: LoadProfiles
	// validates the file's own mode (0600); the 0700 rule belongs to the
	// directory the package owns (EnsureDirs), not to the caller-supplied
	// directory holding the profiles file. On POSIX this test fails if the
	// directory overreach comes back; on Windows the permission assertions
	// skip as before.
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Log("POSIX permission bits do not exist on Windows: the 0755 directory assertion is skipped and only LoadProfiles() success is observed")
	} else if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	path := filepath.Join(dir, ProfilesFileName)
	if err := os.WriteFile(path, []byte("[[profiles]]\nname = 'personal'\ndocument = '12345678Z'\n"), 0o600); err != nil {
		t.Fatalf("writing test profiles: %v", err)
	}
	got, err := LoadProfiles(path)
	if err != nil {
		t.Fatalf("LoadProfiles() of a 0600 profiles file inside a 0755 directory error = %v", err)
	}
	if len(got) != 1 || got[0].Name != "personal" {
		t.Errorf("LoadProfiles() = %v, want the one saved profile", got)
	}
}

func TestSaveProfilesRejectsWidePermissionsOnLoad(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits do not exist on Windows")
	}
	path := profilePath(t)
	if err := SaveProfiles(path, []Profile{{Name: "personal", Document: "12345678Z"}}); err != nil {
		t.Fatalf("SaveProfiles() error = %v", err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	_, err := LoadProfiles(path)
	if err == nil {
		t.Fatal("LoadProfiles() of a 0644 profiles file, want an error")
	}
	if !strings.Contains(err.Error(), "0600") {
		t.Errorf("LoadProfiles() error = %q, want it to mention 0600", err.Error())
	}
}

func TestLoadProfilesRejectsDuplicateNames(t *testing.T) {
	path := profilePath(t)
	if err := os.WriteFile(path, []byte("[[profiles]]\nname = 'a'\ndocument = '1'\n\n[[profiles]]\nname = 'a'\nphone = '2'\n"), 0o600); err != nil {
		t.Fatalf("writing test profiles: %v", err)
	}
	if _, err := LoadProfiles(path); err == nil {
		t.Fatal("LoadProfiles() with duplicate names, want an error")
	}
}

func TestLoadProfilesRejectsInvalidProfile(t *testing.T) {
	path := profilePath(t)
	if err := os.WriteFile(path, []byte("[[profiles]]\nname = 'vacio'\n"), 0o600); err != nil {
		t.Fatalf("writing test profiles: %v", err)
	}
	if _, err := LoadProfiles(path); err == nil {
		t.Fatal("LoadProfiles() with a profile without data, want an error")
	}
}

func TestLoadProfilesReportsDuplicateOfInvalidProfile(t *testing.T) {
	// The first entry is invalid (no data) and the second repeats its name:
	// the duplicate must be reported even though the repeated entry never
	// validated, so a name cannot be reused by slipping an invalid profile
	// in first.
	path := profilePath(t)
	content := "[[profiles]]\nname = 'a'\ndocument = '1'\n\n[[profiles]]\nname = 'a'\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing test profiles: %v", err)
	}
	_, err := LoadProfiles(path)
	if err == nil {
		t.Fatal("LoadProfiles() with a duplicate of an invalid profile, want an error")
	}
	if !strings.Contains(err.Error(), "duplicated") {
		t.Errorf("LoadProfiles() error = %q, want it to report the duplicate", err.Error())
	}
}
