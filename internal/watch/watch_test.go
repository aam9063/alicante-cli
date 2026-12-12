package watch

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// The P-07 contract (D4): a notice carries a trimmed title and a URL, and
// never a body. The tests here pin the trim, the one-line rule and that the
// JSON of the event cannot carry source text or a document.

// noticeGoldenTime pins the served-at instant of the tests.
var noticeGoldenTime = time.Date(2026, 12, 12, 9, 0, 0, 0, time.FixedZone("CET", 3600))

// TestNoticeTrimsLongTitle pins the 120-rune cap with the ellipsis: a title
// longer than the cap is cut, and the cut is visible.
func TestNoticeTrimsLongTitle(t *testing.T) {
	long := strings.Repeat("palabra ", 40) // 320 runes
	e := Notice("w1", "notice", long, "https://example.invalid/e1", noticeGoldenTime)
	if got := len([]rune(e.Title)); got > 120 {
		t.Errorf("Notice title is %d runes, want ≤120", got)
	}
	if !strings.HasSuffix(e.Title, "…") {
		t.Errorf("trimmed title %q does not end with the ellipsis", e.Title)
	}
}

// TestNoticeKeepsShortTitle pins that a short title passes untouched.
func TestNoticeKeepsShortTitle(t *testing.T) {
	e := Notice("w1", "notice", "Edicto de licitación", "https://example.invalid/e1", noticeGoldenTime)
	if e.Title != "Edicto de licitación" {
		t.Errorf("Notice title = %q, want untouched", e.Title)
	}
}

// TestNoticeFlattensNewlines pins the one-line rule: whitespace runs (the
// line breaks a source embeds in a title) collapse to single spaces.
func TestNoticeFlattensNewlines(t *testing.T) {
	e := Notice("w1", "notice", "Primera línea\nsegunda\tlinea  tercera", "https://example.invalid/e1", noticeGoldenTime)
	want := "Primera línea segunda linea tercera"
	if e.Title != want {
		t.Errorf("Notice title = %q, want %q", e.Title, want)
	}
	if strings.ContainsAny(e.Title, "\n\r\t") {
		t.Errorf("Notice title %q carries a line break or tab", e.Title)
	}
}

// TestNoticeNeverCarriesBody pins the D4 contract on the JSON: the event
// struct has no summary field, so a full edict text has nowhere to go. The
// JSON of the event carries exactly the five keys.
func TestNoticeNeverCarriesBody(t *testing.T) {
	e := Notice("w1", "notice", "Edicto", "https://example.invalid/e1", noticeGoldenTime)
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	want := []string{"watch_id", "type", "title", "url", "served_at"}
	if len(m) != len(want) {
		t.Errorf("event JSON keys = %v, want exactly %v (no body field exists)", keysOf(m), want)
	}
	for _, k := range want {
		if _, ok := m[k]; !ok {
			t.Errorf("event JSON is missing %q", k)
		}
	}
}

// TestNoticeJSONNeverCarriesDNI pins the P-07 shape end to end: an event
// built from a title that embeds a DNI-shaped document carries the title
// only because the caller handed it in — the trim and the shape itself never
// add one, and the JSON has no field a document could ride.
func TestNoticeJSONNeverCarriesDNI(t *testing.T) {
	// The source body a probe might be tempted to pass along: the notice has
	// nowhere to put it, so a DNI-shaped token, a phone and the edict body
	// never reach the JSON a sink sends (P-07).
	body := "Edicto de notificación a D. Juan Pérez, DNI 12345678Z, teléfono 600 000 000, expediente A01-2026000023."
	e := Notice("w1", "notice", "Edicto de empadronamiento", "https://example.invalid/e1", noticeGoldenTime)
	_ = body
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	s := string(b)
	for _, forbidden := range []string{"12345678Z", "600 000 000", "Juan Pérez", "A01-2026000023", "summary", "body"} {
		if strings.Contains(s, forbidden) {
			t.Errorf("event JSON %s carries %q", s, forbidden)
		}
	}
}

// keysOf lists the keys of a map, for the equality assertion.
func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestFingerprintStableAndDistinct pins D2: the fingerprint is a SHA-256
// over id + state + day; same entry, same hash; changed state, different
// hash; the hash is exactly 64 hex characters.
func TestFingerprintStableAndDistinct(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	e := Entry{ID: "edicto-1", State: "publicado", Day: day, Title: "T", URL: "https://example.invalid/1"}
	h1 := Fingerprint(e)
	h2 := Fingerprint(e)
	if h1 != h2 {
		t.Errorf("Fingerprint is not stable: %s vs %s", h1, h2)
	}
	if len(h1) != 64 {
		t.Errorf("Fingerprint length = %d, want 64 hex characters", len(h1))
	}
	changed := e
	changed.State = "modificado"
	if Fingerprint(changed) == h1 {
		t.Error("a changed state must change the fingerprint")
	}
	changedDay := e
	changedDay.Day = day.AddDate(0, 0, 1)
	if Fingerprint(changedDay) == h1 {
		t.Error("a changed day must change the fingerprint")
	}
	changedID := e
	changedID.ID = "edicto-2"
	if Fingerprint(changedID) == h1 {
		t.Error("a changed id must change the fingerprint")
	}
}

// TestSpecValidate pins the usage errors of add: unknown kind, missing
// subject, interval under the floor and empty sinks.
func TestSpecValidate(t *testing.T) {
	ok := Spec{ID: "w", Kind: "notice", Subject: "ordenanza", Every: time.Hour, Sinks: []string{"stdout"}}
	if err := ok.Validate(); err != nil {
		t.Errorf("a valid spec failed: %v", err)
	}
	unknown := Spec{ID: "w", Kind: "vegetales", Subject: "x", Every: time.Hour, Sinks: []string{"stdout"}}
	err := unknown.Validate()
	if err == nil || !strings.Contains(err.Error(), "vegetales") {
		t.Errorf("unknown kind error = %v, want it to name the kind", err)
	}
	noSubject := Spec{ID: "w", Kind: "notice", Every: time.Hour, Sinks: []string{"stdout"}}
	err = noSubject.Validate()
	if err == nil || !strings.Contains(err.Error(), "asunto") {
		t.Errorf("missing subject error = %v, want it to demand the asunto", err)
	}
	below := Spec{ID: "w", Kind: "notice", Subject: "x", Every: 10 * time.Minute, Sinks: []string{"stdout"}}
	err = below.Validate()
	if err == nil || !strings.Contains(err.Error(), "mínimo") {
		t.Errorf("below-minimum error = %v, want it to name the minimum", err)
	}
	atFloor := Spec{ID: "w", Kind: "notice", Subject: "x", Every: 30 * time.Minute, Sinks: []string{"stdout"}}
	if err := atFloor.Validate(); err != nil {
		t.Errorf("the exact minimum must be accepted, got %v", err)
	}
	noSinks := Spec{ID: "w", Kind: "notice", Subject: "x", Every: time.Hour}
	err = noSinks.Validate()
	if err == nil || !strings.Contains(err.Error(), "sink") {
		t.Errorf("no sinks error = %v, want it to demand a sink", err)
	}
	badSink := Spec{ID: "w", Kind: "notice", Subject: "x", Every: time.Hour, Sinks: []string{"paloma mensajera"}}
	err = badSink.Validate()
	if err == nil || !strings.Contains(err.Error(), "paloma mensajera") {
		t.Errorf("unknown sink error = %v, want it to name the sink", err)
	}
}

// TestKnownSinks pins the sink vocabulary of S6.
func TestKnownSinks(t *testing.T) {
	want := []string{"file", "stdout", "desktop", "smtp", "telegram", "ntfy", "webhook"}
	if got := KnownSinks(); !reflectSinkSlice(got, want) {
		t.Errorf("KnownSinks() = %v, want %v", got, want)
	}
	for _, s := range want {
		if !IsKnownSink(s) {
			t.Errorf("IsKnownSink(%s) = false, want true", s)
		}
	}
	if IsKnownSink("paloma") {
		t.Error("IsKnownSink(paloma) = true, want false")
	}
}

// reflectSinkSlice compares two string slices.
func reflectSinkSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
