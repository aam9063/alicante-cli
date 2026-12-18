package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// LoadProfiles reads the optional profiles file for appointments
// (docs/ARRANQUE.md §7.3). A missing file is not an error: having saved no
// profile is the normal case. The same private-permissions rule as the config
// file applies to the file itself (P-07); the 0700 directory rule belongs to
// the directory the package owns (EnsureDirs), not to the caller-supplied
// directory holding the file.
func LoadProfiles(path string) ([]Profile, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("config: cannot read the profiles file %s: %w", path, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("config: %s is a directory, want a TOML profiles file", path)
	}
	if err := checkPrivatePermissions(path, info); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: cannot read the profiles file %s: %w", path, err)
	}

	var file profilesFile
	if err := strictDecode(data, &file); err != nil {
		return nil, fmt.Errorf("config: %s is not a valid profiles file: %w", path, err)
	}
	if err := validateProfileList(file.Profiles); err != nil {
		return nil, fmt.Errorf("config: %s is invalid: %w", path, err)
	}
	return file.Profiles, nil
}

// profilesFile is the TOML shape of the profiles file: an array of tables so
// a profile name never has to be a TOML bare key.
type profilesFile struct {
	Profiles []Profile `toml:"profiles"`
}

// validateProfileList checks every profile and that names are unique; a
// duplicate name would make `--profile NAME` ambiguous.
func validateProfileList(profiles []Profile) error {
	var problems []error
	seen := map[string]bool{}
	for _, p := range profiles {
		if err := p.Validate(); err != nil {
			problems = append(problems, err)
		}
		// The name is recorded even when the profile is invalid: a duplicate
		// of an invalid entry is still a duplicate and must be reported.
		if seen[p.Name] {
			problems = append(problems, fmt.Errorf("the profile name %q is duplicated", p.Name))
		}
		seen[p.Name] = true
	}
	switch len(problems) {
	case 0:
		return nil
	case 1:
		return problems[0]
	default:
		joined := problems[0]
		for _, p := range problems[1:] {
			joined = fmt.Errorf("%w; %v", joined, p)
		}
		return joined
	}
}

// SaveProfiles writes profiles to path atomically with permission 0600
// (docs/ARRANQUE.md §7.1 and P-07). It refuses invalid or duplicated
// profiles, so a hand-edited file round-trips through the same rules.
func SaveProfiles(path string, profiles []Profile) error {
	if err := validateProfileList(profiles); err != nil {
		return fmt.Errorf("config: cannot save the profiles: %w", err)
	}
	data, err := marshalProfiles(profiles)
	if err != nil {
		return fmt.Errorf("config: cannot serialise the profiles for %s: %w", path, err)
	}
	return writeAtomic(path, data)
}

// marshalProfiles renders the profile list, always with the [[profiles]]
// array shape even when it is empty, so an empty file stays valid TOML.
func marshalProfiles(profiles []Profile) ([]byte, error) {
	if profiles == nil {
		profiles = []Profile{}
	}
	return toml.Marshal(profilesFile{Profiles: profiles})
}

// UpsertProfile saves one profile, replacing an existing one with the same
// name and keeping the rest in their order.
func UpsertProfile(path string, profile Profile) error {
	profiles, err := LoadProfiles(path)
	if err != nil {
		return err
	}
	replaced := false
	for i, existing := range profiles {
		if existing.Name == profile.Name {
			profiles[i] = profile
			replaced = true
			break
		}
	}
	if !replaced {
		profiles = append(profiles, profile)
	}
	return SaveProfiles(path, profiles)
}

// FindProfile returns the profile with the given name. found is false, with
// no error, when the file is missing or holds no profile with that name.
func FindProfile(path string, name string) (Profile, bool, error) {
	profiles, err := LoadProfiles(path)
	if err != nil {
		return Profile{}, false, err
	}
	for _, p := range profiles {
		if p.Name == name {
			return p, true, nil
		}
	}
	return Profile{}, false, nil
}

// RemoveProfile deletes the profile with the given name. It reports whether
// a profile was removed; removing an unknown name is not an error. When the
// last profile goes away the file itself is deleted, so no empty profiles
// file is left behind.
func RemoveProfile(path string, name string) (bool, error) {
	profiles, err := LoadProfiles(path)
	if err != nil {
		return false, err
	}
	// A fresh slice, not profiles[:0]: reusing the backing array while
	// ranging over it would only be safe because the list always comes
	// freshly loaded from LoadProfiles, and the allocation removes that
	// hidden invariant.
	kept := make([]Profile, 0, len(profiles))
	removed := false
	for _, p := range profiles {
		if p.Name == name {
			removed = true
			continue
		}
		kept = append(kept, p)
	}
	if !removed {
		return false, nil
	}
	if len(kept) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return true, fmt.Errorf("config: cannot delete the profiles file %s: %w", path, err)
		}
		return true, nil
	}
	return true, SaveProfiles(path, kept)
}
