package config

import (
	"strings"
	"testing"
	"time"
)

func TestUserAgent(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{"dev", "alicante-cli/dev (+https://github.com/aam9063/alicante-cli)"},
		{"v0.1.0", "alicante-cli/v0.1.0 (+https://github.com/aam9063/alicante-cli)"},
	}
	for _, tt := range tests {
		if got := UserAgent(tt.version); got != tt.want {
			t.Errorf("UserAgent(%q) = %q, want %q", tt.version, got, tt.want)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if cfg.Lang != LangSpanish {
		t.Errorf("Default().Lang = %q, want %q", cfg.Lang, LangSpanish)
	}
	if len(cfg.Cache) != 0 {
		t.Errorf("Default().Cache = %v, want empty (the compiled TTLs of docs/ARRANQUE.md §7.2 are the defaults)", cfg.Cache)
	}
}

func TestDurationRoundTrip(t *testing.T) {
	// A cache TTL such as "15m" must survive a save/load cycle as the same
	// compact string, not as a raw nanosecond integer.
	tests := []struct {
		text string
		want Duration
	}{
		{"15m", Duration(15 * time.Minute)},
		{"2m", Duration(2 * time.Minute)},
		{"24h", Duration(24 * time.Hour)},
		{"0s", 0},
	}
	for _, tt := range tests {
		var got Duration
		if err := got.UnmarshalText([]byte(tt.text)); err != nil {
			t.Fatalf("UnmarshalText(%q) error = %v", tt.text, err)
		}
		if got != tt.want {
			t.Errorf("UnmarshalText(%q) = %v, want %v", tt.text, got, tt.want)
		}
		out, err := tt.want.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText() error = %v", err)
		}
		if string(out) != tt.text {
			t.Errorf("MarshalText() = %q, want %q", out, tt.text)
		}
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(cfg *Config)
		wantErrSub string
	}{
		{
			name:   "valid default",
			mutate: func(cfg *Config) {},
		},
		{
			name:   "valencian",
			mutate: func(cfg *Config) { cfg.Lang = LangValencian },
		},
		{
			name:       "unknown language",
			mutate:     func(cfg *Config) { cfg.Lang = "fr" },
			wantErrSub: "lang",
		},
		{
			name: "cache overrides",
			mutate: func(cfg *Config) {
				cfg.Cache = map[string]Duration{"edictos": Duration(15 * time.Minute), "oposiciones": Duration(time.Hour)}
			},
		},
		{
			name: "non-positive cache TTL",
			mutate: func(cfg *Config) {
				cfg.Cache = map[string]Duration{"edictos": 0}
			},
			wantErrSub: "edictos",
		},
		{
			name: "unsafe cache key",
			mutate: func(cfg *Config) {
				cfg.Cache = map[string]Duration{"a b": Duration(15 * time.Minute)}
			},
			wantErrSub: "not a safe identifier",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			tt.mutate(cfg)
			err := cfg.Validate()
			if tt.wantErrSub == "" {
				if err != nil {
					t.Errorf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want an error containing %q", tt.wantErrSub)
			}
			if !strings.Contains(err.Error(), tt.wantErrSub) {
				t.Errorf("Validate() error = %q, want it to contain %q", err.Error(), tt.wantErrSub)
			}
		})
	}
}

func TestProfilesNoticeMentionsPermissionsAndDeletion(t *testing.T) {
	// The notice must warn that profiles live unencrypted in a 0600 file and
	// say how to delete them. The CLI prints it verbatim.
	for _, want := range []string{"0600", "profiles.toml", "borra"} {
		if !strings.Contains(ProfilesNotice, want) {
			t.Errorf("ProfilesNotice = %q, want it to contain %q", ProfilesNotice, want)
		}
	}
	if strings.Contains(ProfilesNotice, "profile rm") {
		t.Errorf("ProfilesNotice = %q names a command that does not exist", ProfilesNotice)
	}
}

func TestValidateProfile(t *testing.T) {
	tests := []struct {
		name    string
		profile Profile
		wantErr bool
	}{
		{
			name:    "document only",
			profile: Profile{Name: "personal", Document: "12345678Z"},
		},
		{
			name:    "phone only",
			profile: Profile{Name: "movil", Phone: "600000000"},
		},
		{
			name:    "email only",
			profile: Profile{Name: "correo", Email: "yo@example.org"},
		},
		{
			name:    "empty name",
			profile: Profile{Document: "12345678Z"},
			wantErr: true,
		},
		{
			name:    "blank name",
			profile: Profile{Name: "   ", Document: "12345678Z"},
			wantErr: true,
		},
		{
			name:    "no data at all",
			profile: Profile{Name: "vacio"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.profile.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProfileEquals(t *testing.T) {
	a := Profile{Name: "p", Document: "12345678Z"}
	b := Profile{Name: "p", Document: "12345678Z"}
	if !a.Equal(b) {
		t.Errorf("Equal() of identical profiles = false, want true")
	}
	b.Phone = "600000000"
	if a.Equal(b) {
		t.Errorf("Equal() of different profiles = true, want false")
	}
}
