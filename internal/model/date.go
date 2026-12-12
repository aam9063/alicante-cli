package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	// The tz database is embedded so Europe/Madrid loads everywhere, even
	// without a system zoneinfo (ARRANQUE §8.1).
	_ "time/tzdata"
)

const dateLayout = "2006-01-02"

// Date is a calendar day in ISO 8601 (YYYY-MM-DD). It has no time of day and
// no zone; use time.Time for instants and Clock for wall-clock times. It is
// a value type for fields the source always gives; fields it may omit use
// *Date so they stay explicit null (P-04).
type Date struct {
	t time.Time // midnight UTC
}

// NewDate builds a Date from its calendar parts.
func NewDate(year int, month time.Month, day int) Date {
	return Date{t: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// ParseDate parses an ISO 8601 calendar day (YYYY-MM-DD).
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return Date{}, fmt.Errorf("model: invalid date %q", s)
	}
	return Date{t: t}, nil
}

// String returns the ISO 8601 form (YYYY-MM-DD).
func (d Date) String() string { return d.t.Format(dateLayout) }

// Time returns the instant at midnight UTC of that day, for comparisons and
// arithmetic only; a calendar day carries no local meaning.
func (d Date) Time() time.Time { return d.t }

// MarshalJSON encodes the day as a YYYY-MM-DD string.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

// UnmarshalJSON parses a YYYY-MM-DD string.
func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("model: date must be a JSON string: %w", err)
	}
	parsed, err := ParseDate(s)
	if err != nil {
		return err
	}
	d.t = parsed.t
	return nil
}

// Clock is a wall-clock time of day in ISO 8601 (HH:MM or HH:MM:SS), with no
// date and no zone. Sources are normalized to zero-padded HH:MM.
type Clock string

// clockLayouts are the accepted forms of a wall-clock time a person types:
// the two of the contract, HH:MM and HH:MM:SS.
var clockLayouts = []string{"15:04", "15:04:05"}

// ParseClock parses a wall-clock time typed by a person (HH:MM or HH:MM:SS)
// and normalizes it to the zero-padded HH:MM form of the contract, the form
// the citaprevia availability endpoint answers with. A time that does not
// parse is an error, never a guess.
func ParseClock(s string) (Clock, error) {
	value := strings.TrimSpace(s)
	for _, layout := range clockLayouts {
		if t, err := time.Parse(layout, value); err == nil {
			return Clock(t.Format("15:04")), nil
		}
	}
	return "", fmt.Errorf("model: invalid clock %q: use HH:MM or HH:MM:SS", s)
}

// Madrid returns the Europe/Madrid location the readable output uses for its
// times (ARRANQUE §4). The embedded tzdata guarantees it loads everywhere;
// if it still fails the location falls back to UTC.
func Madrid() *time.Location {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return time.UTC
	}
	return loc
}
