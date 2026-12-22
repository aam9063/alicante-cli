package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Interface languages of the CLI (docs/ARRANQUE.md §5.2, D-09).
const (
	LangSpanish   = "es"
	LangValencian = "va"
)

// Profile holds the personal data a person may want the CLI to remember for
// booking an appointment (docs/ARRANQUE.md §3 P-07, §7.3, D-06). Saving it is
// opt-in: nothing is stored unless the person asks for it, the file is 0600,
// it is not encrypted and it is deleted by removing the file or its entry.
type Profile struct {
	// Name identifies the profile in the CLI (`--profile NAME`).
	Name string `toml:"name"`
	// Document is the DNI/NIE of the person, when they choose to store it.
	Document string `toml:"document"`
	// DocumentType is the kind of Document in the vocabulary of the source
	// (`NIF`, `NIE`, `PASAPORTE`, `CIF`, the /tipos-documento listing of
	// SPIKE-01 §3.3). Empty means the booking asks for it.
	DocumentType string `toml:"document_type"`
	// GivenName is the person's name (nombre in the booking body).
	GivenName string `toml:"given_name"`
	// FamilyName is the first surname (apellido1 in the booking body).
	FamilyName string `toml:"family_name"`
	// SecondFamilyName is the second surname (apellido2), which the source
	// accepts empty.
	SecondFamilyName string `toml:"second_family_name"`
	// Phone is the contact telephone, when they choose to store it.
	Phone string `toml:"phone"`
	// Email is the contact address, when they choose to store it.
	Email string `toml:"email"`
	// Reason is the motive of the appointment (motivo in the booking body),
	// for the gestiones that ask for one (needs_reason).
	Reason string `toml:"reason"`
}

// ProfilesNotice is the user-facing warning about the profiles file
// (docs/ARRANQUE.md §7.3): the CLI prints it verbatim when it saves a profile.
// User-facing text is Spanish.
const ProfilesNotice = "Los perfiles no van cifrados: se guardan en profiles.toml con permisos 0600 y se borran eliminando ese fichero o la entrada del perfil."

// Config is the whole alicante-cli configuration (docs/ARRANQUE.md §7).
type Config struct {
	// Lang is the interface language: LangSpanish or LangValencian (D-09).
	Lang string `toml:"lang"`
	// Cache overrides the compiled cache TTL of a source by its source ID
	// (docs/ARRANQUE.md §7.2); the source IDs live with internal/httpx.
	// An empty map means "use the compiled TTLs".
	Cache map[string]Duration `toml:"cache"`
	// Watches are the saved vigilances of the `watch` row (docs/ARRANQUE.md
	// §5.3, WATCH-01/02). They live in this config file — 0600, like the
	// rest — because the subject can carry what the person watches (the
	// street of a water outage, the enrolment date of the housing census,
	// P-07/S4) and nothing of it may leave the machine beyond its own sink.
	Watches []Watch `toml:"watches"`
}

// Watch is one saved vigilance in the config file: the TOML form of
// watch.Spec, with the duration as a string ("30m", "6h", "24h") the way
// the cache TTLs already travel.
type Watch struct {
	ID      string   `toml:"id"`
	Type    string   `toml:"type"`
	Subject string   `toml:"subject"`
	Every   string   `toml:"every"`
	Sinks   []string `toml:"sinks"`
}

// Duration is a time.Duration that marshals to and from TOML as a duration
// string ("15m"), the shape of the TTLs in docs/ARRANQUE.md §7.2, instead of a
// raw nanosecond integer.
type Duration time.Duration

// UnmarshalText parses a duration string such as "15m" or "24h".
func (d *Duration) UnmarshalText(text []byte) error {
	parsed, err := time.ParseDuration(string(text))
	if err != nil {
		return fmt.Errorf("config: %q is not a valid duration (e.g. \"15m\"): %w", string(text), err)
	}
	*d = Duration(parsed)
	return nil
}

// MarshalText renders the duration as a compact string such as "15m"
// (time.Duration.String would render the same value as "15m0s").
func (d Duration) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// String renders the duration as a compact string such as "15m".
func (d Duration) String() string {
	v := time.Duration(d)
	switch {
	case v == 0:
		return "0s"
	case v%time.Hour == 0:
		return strconv.Itoa(int(v/time.Hour)) + "h"
	case v%time.Minute == 0:
		return strconv.Itoa(int(v/time.Minute)) + "m"
	case v%time.Second == 0:
		return strconv.Itoa(int(v/time.Second)) + "s"
	case v%time.Millisecond == 0:
		return strconv.Itoa(int(v/time.Millisecond)) + "ms"
	default:
		return v.String()
	}
}

// Default returns the compiled configuration. It is the base that Load merges
// a config file over, so the tool works out of the box.
func Default() *Config {
	return &Config{
		Lang:  LangSpanish,
		Cache: map[string]Duration{},
	}
}

// Equal reports whether two configs hold the same values.
func (c *Config) Equal(other *Config) bool {
	if c == nil || other == nil {
		return c == other
	}
	if c.Lang != other.Lang || len(c.Cache) != len(other.Cache) {
		return false
	}
	for name, ttl := range c.Cache {
		if other.Cache[name] != ttl {
			return false
		}
	}
	return true
}

// Validate reports every rule violation of the configuration at once: an
// unknown language and non-positive or unsafe cache overrides.
func (c *Config) Validate() error {
	var problems []error

	switch c.Lang {
	case LangSpanish, LangValencian:
	default:
		problems = append(problems, fmt.Errorf("lang %q is unknown (want %q or %q)", c.Lang, LangSpanish, LangValencian))
	}

	for name, ttl := range c.Cache {
		if err := validateIdentifier("cache source", name); err != nil {
			problems = append(problems, err)
			continue
		}
		if ttl <= 0 {
			problems = append(problems, fmt.Errorf("cache %q: the TTL must be positive, got %s", name, ttl))
		}
	}

	switch len(problems) {
	case 0:
		return nil
	case 1:
		return problems[0]
	default:
		// Join all problems so a single pass reports every mistake.
		joined := problems[0]
		for _, p := range problems[1:] {
			joined = fmt.Errorf("%w; %v", joined, p)
		}
		return joined
	}
}

// UserAgent returns the User-Agent the CLI and MCP server present to the
// Ayuntamiento servers (docs/ARRANQUE.md §3 P-06): own product, honest, never
// a browser. httpx uses it; config owns the product name and repository.
func UserAgent(version string) string {
	return "alicante-cli/" + version + " (+" + RepoURL + ")"
}

// Validate reports whether the profile is complete enough to save: a name and
// at least one piece of personal data. The document format itself is not
// checked here; the source of the appointment validates it.
func (p Profile) Validate() error {
	var problems []error
	if strings.TrimSpace(p.Name) == "" {
		problems = append(problems, errors.New("config: the profile needs a name (--profile NAME)"))
	}
	if strings.TrimSpace(p.Document) == "" && strings.TrimSpace(p.Phone) == "" && strings.TrimSpace(p.Email) == "" {
		problems = append(problems, fmt.Errorf("the profile %q has no data: give at least one of document, phone or email", strings.TrimSpace(p.Name)))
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

// Equal reports whether two profiles hold the same values.
func (p Profile) Equal(other Profile) bool {
	return p.Name == other.Name && p.Document == other.Document &&
		p.DocumentType == other.DocumentType && p.GivenName == other.GivenName &&
		p.FamilyName == other.FamilyName && p.SecondFamilyName == other.SecondFamilyName &&
		p.Phone == other.Phone && p.Email == other.Email && p.Reason == other.Reason
}

// identifierPattern matches a safe identifier for a config key: a TOML bare
// key that is also safe to echo in messages and that can never read as a path
// or shell fragment. It must start with a letter or digit and continue with
// letters, digits, dots, hyphens or underscores, up to 64 characters.
//
// Profile names are deliberately not restricted to this: they are stored in
// an array of tables, so any non-empty name round-trips.
func validateIdentifier(kind, name string) error {
	if name == "" || len(name) > 64 {
		return fmt.Errorf("%s %q is not a safe identifier: use 1-64 letters, digits, dots, hyphens or underscores, starting with a letter or digit", kind, name)
	}
	for i, r := range name {
		first := i == 0
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case !first && (r == '.' || r == '-' || r == '_'):
		default:
			return fmt.Errorf("%s %q is not a safe identifier: use 1-64 letters, digits, dots, hyphens or underscores, starting with a letter or digit", kind, name)
		}
	}
	return nil
}
