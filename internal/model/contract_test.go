package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
)

// TestSamplesInventNothing checks P-04 over every sample: optional fields the
// source does not give marshal as explicit JSON null, and no invented value
// leaks into the JSON output — no empty string, no zero Go instant
// "0001-01-01", and no zero number except under the keys that legitimately
// carry one (the envelope's age_seconds of ARRANQUE §6.1 and the price of a
// free course).
func TestSamplesInventNothing(t *testing.T) {
	for name, build := range sampleBuilders {
		for _, full := range []bool{false, true} {
			b := renderEnvelope(t, build(full))
			var raw json.RawMessage
			if err := json.Unmarshal(b, &raw); err != nil {
				t.Fatalf("%s (full=%v): %v", name, full, err)
			}
			walkJSON(t, name, full, raw, "")
		}
	}
}

// legitimateZero lists the leaf keys that may carry a real zero: the
// envelope's age_seconds (ARRANQUE §6.1 example) and the price of a free
// course. Any other zero number in the samples is an invented value (P-04).
var legitimateZero = map[string]bool{
	"age_seconds": true,
	"price":       true,
}

// walkJSON fails on the invented values P-04 forbids: empty strings, the zero
// Go instant "0001-01-01", and zero numbers outside the leaves that
// legitimately carry one. Nulls and false are fine.
func walkJSON(t *testing.T, name string, full bool, raw json.RawMessage, path string) {
	t.Helper()
	switch {
	case raw[0] == '{':
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			t.Fatalf("%s (full=%v) %s: %v", name, full, path, err)
		}
		for k, v := range obj {
			walkJSON(t, name, full, v, path+"."+k)
		}
	case raw[0] == '[':
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			t.Fatalf("%s (full=%v) %s: %v", name, full, path, err)
		}
		for i, v := range arr {
			walkJSON(t, name, full, v, fmt.Sprintf("%s[%d]", path, i))
		}
	case raw[0] == '"':
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("%s (full=%v) %s: %v", name, full, path, err)
		}
		if s == "" {
			t.Errorf("%s (full=%v) %s: empty string where the source gave nothing", name, full, path)
		}
		if strings.HasPrefix(s, "0001-01-01") {
			t.Errorf("%s (full=%v) %s: zero Go instant leaked into JSON", name, full, path)
		}
	case raw[0] == 'n' || raw[0] == 't' || raw[0] == 'f':
		// null, true, false: fine.
	default: // number
		n, err := strconv.ParseFloat(string(raw), 64)
		if err != nil {
			t.Fatalf("%s (full=%v) %s: bad number %s", name, full, path, raw)
		}
		if n == 0 {
			leaf := path[strings.LastIndex(path, ".")+1:]
			if !legitimateZero[leaf] {
				t.Errorf("%s (full=%v) %s: zero number where the source gave nothing", name, full, path)
			}
		}
	}
}

// TestEveryEntityCarriesBaseFields checks ARRANQUE §4: every object carries a
// stable id, source, source_url and retrieved_at, and retrieved_at is an ISO
// 8601 instant with zone.
func TestEveryEntityCarriesBaseFields(t *testing.T) {
	for name, build := range sampleBuilders {
		b := renderEnvelope(t, build(true))
		var doc struct {
			Data []map[string]json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(doc.Data) != 1 {
			t.Fatalf("%s: envelope must carry exactly one entity", name)
		}
		entity := doc.Data[0]
		for _, key := range []string{"id", "source", "source_url", "retrieved_at"} {
			if _, ok := entity[key]; !ok {
				t.Errorf("%s: missing base field %q", name, key)
			}
		}
		var retrieved string
		if err := json.Unmarshal(entity["retrieved_at"], &retrieved); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := time.Parse(time.RFC3339, retrieved); err != nil {
			t.Errorf("%s: retrieved_at %q is not an RFC 3339 instant with zone: %v", name, retrieved, err)
		}
	}
}

// TestEnvelopeMatchesSection61Shape checks the response envelope of
// ARRANQUE §6.1: schema_version, data and meta, with meta carrying all nine
// contract fields.
func TestEnvelopeMatchesSection61Shape(t *testing.T) {
	var buf bytes.Buffer
	b, err := json.Marshal(sampleNotice(true))
	if err != nil {
		t.Fatal(err)
	}
	if err := output.JSON(&buf, output.Envelope{
		Data: []json.RawMessage{b},
		Meta: output.Meta{
			Source:      "SRC-OPO",
			SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
			RetrievedAt: "2026-12-10T09:12:03+01:00",
			Attribution: "Ayuntamiento de Alicante",
		}.WithAge(time.Date(2026, 12, 10, 9, 12, 3, 0, time.FixedZone("CET", 3600))),
	}); err != nil {
		t.Fatal(err)
	}
	docBytes := buf.Bytes()
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(docBytes, &doc); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schema_version", "data", "meta"} {
		if _, ok := doc[key]; !ok {
			t.Errorf("envelope missing %q", key)
		}
	}
	if len(doc) != 3 {
		t.Errorf("envelope has unexpected keys: %v", doc)
	}
	var version string
	if err := json.Unmarshal(doc["schema_version"], &version); err != nil || version != output.SchemaVersion {
		t.Errorf("schema_version = %q, want %q (err %v)", version, output.SchemaVersion, err)
	}
	var meta map[string]json.RawMessage
	if err := json.Unmarshal(doc["meta"], &meta); err != nil {
		t.Fatal(err)
	}
	want := []string{"source", "source_url", "retrieved_at", "published_at", "age_seconds", "stale", "license", "attribution", "notice"}
	for _, key := range want {
		if _, ok := meta[key]; !ok {
			t.Errorf("meta missing %q", key)
		}
	}
	if len(meta) != len(want) {
		t.Errorf("meta has unexpected keys: %v", meta)
	}
	// Fields the source does not give must stay explicit null.
	for _, key := range []string{"published_at", "license", "notice"} {
		if !bytes.Equal(meta[key], []byte("null")) {
			t.Errorf("meta.%s = %s, want explicit null", key, meta[key])
		}
	}
}

// TestBaseValidateRejectsZero checks the base contract of ARRANQUE §4 in code,
// not only by convention: Validate rejects a Base missing any of the four
// fields, accepts a complete one, and every entity sample carries a valid base.
func TestBaseValidateRejectsZero(t *testing.T) {
	if err := (Base{}).Validate(); err == nil {
		t.Fatal("a zero Base must be rejected")
	}
	missing := []struct {
		name string
		b    Base
	}{
		{"id", Base{Source: "SRC-CITA", SourceURL: "https://citaprevia.alicante.es/citaprevia/", RetrievedAt: sampleBase("x", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/").RetrievedAt}},
		{"source", Base{ID: "cita-1", SourceURL: "https://citaprevia.alicante.es/citaprevia/", RetrievedAt: sampleBase("x", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/").RetrievedAt}},
		{"source_url", Base{ID: "cita-1", Source: "SRC-CITA", RetrievedAt: sampleBase("x", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/").RetrievedAt}},
		{"retrieved_at", Base{ID: "cita-1", Source: "SRC-CITA", SourceURL: "https://citaprevia.alicante.es/citaprevia/"}},
	}
	for _, tc := range missing {
		if err := tc.b.Validate(); err == nil {
			t.Errorf("a Base without %s must be rejected", tc.name)
		}
	}
	if err := (sampleBase("cita-1", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/")).Validate(); err != nil {
		t.Errorf("a complete Base must validate: %v", err)
	}
	for name, build := range sampleBuilders {
		if err := build(true).Validate(); err != nil {
			t.Errorf("%s: base fields do not validate: %v", name, err)
		}
	}
}

// TestRegulationPublicationVerified checks P-05: a regulation without a
// publication reference is marked unverified_publication: true, and the flag
// is derived from the bulletin reference, never set by hand.
func TestRegulationPublicationVerified(t *testing.T) {
	verified := sampleRegulation(true)
	if verified.UnverifiedPublication() {
		t.Error("a regulation with a BOP reference is verified")
	}
	unverified := sampleRegulation(false)
	if !unverified.UnverifiedPublication() {
		t.Error("a regulation without a publication reference is unverified")
	}
	b, err := json.Marshal(unverified)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"unverified_publication":true`)) {
		t.Errorf("unverified regulation marshals without the flag: %s", b)
	}
	b, err = json.Marshal(verified)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"unverified_publication":false`)) {
		t.Errorf("verified regulation marshals without the flag: %s", b)
	}
}

// TestModelsHaveNoTypeEscapes checks S9 over the package sources: no
// interface{} / any escape, no unsafe, in code (comments are read by people).
func TestModelsHaveNoTypeEscapes(t *testing.T) {
	escape := regexp.MustCompile(`interface\{|\bany\b|unsafe\.|\bnolint\b`)
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(b), "\n")
		for i, line := range lines {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if escape.MatchString(line) {
				t.Errorf("%s:%d: type escape in public model code: %s", name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// TestMadridLocation checks ARRANQUE §4 and §8.1: instants are read back in
// the Europe/Madrid location, which loads everywhere thanks to the embedded
// tzdata.
func TestMadridLocation(t *testing.T) {
	winter := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC).In(Madrid())
	if _, offset := winter.Zone(); offset != 60*60 {
		t.Errorf("winter offset in Madrid = %d s, want 3600", offset)
	}
	summer := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC).In(Madrid())
	if _, offset := summer.Zone(); offset != 2*60*60 {
		t.Errorf("summer offset in Madrid = %d s, want 7200", offset)
	}
}

// TestDateContract checks the Date type: it marshals as an ISO 8601 calendar
// day, round-trips and rejects garbage instead of inventing a zero date.
func TestDateContract(t *testing.T) {
	d, err := ParseDate("2026-12-10")
	if err != nil {
		t.Fatal(err)
	}
	if got := d.String(); got != "2026-12-10" {
		t.Errorf("Date.String() = %q", got)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"2026-12-10"` {
		t.Errorf("Date marshals as %s", b)
	}
	var back Date
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back != d {
		t.Errorf("round trip: got %v, want %v", back, d)
	}
	if _, err := ParseDate("2026-02-30"); err == nil {
		t.Error("Date accepted a day out of range")
	}
	if _, err := ParseDate("10-12-2026"); err == nil {
		t.Error("Date accepted a non ISO 8601 day")
	}
	var zero Date
	b, err = json.Marshal(zero)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"0001-01-01"` {
		t.Errorf("zero Date marshals as %s (callers must use a pointer so it stays null)", b)
	}
}

// TestAppointmentOldShapeIsRetainedUntilCITA03 pins the deliberate
// retention the doc comment of Appointment states: the type still carries
// code and service_code — the shape ARRANQUE §4 drafted, which the source
// has no equivalent for — because no command answers with it yet; the
// correction to the real (area_id, queue_id) pair is CITA-03's, and until
// then the old shape must not drift silently.
func TestAppointmentOldShapeIsRetainedUntilCITA03(t *testing.T) {
	appointment, err := json.Marshal(sampleAppointment(true))
	if err != nil {
		t.Fatalf("marshal appointment: %v", err)
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(appointment, &keys); err != nil {
		t.Fatalf("unmarshal appointment: %v", err)
	}
	for _, k := range []string{"code", "service_code"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("appointment lost %q: the old shape is retained on purpose until CITA-03 corrects it", k)
		}
	}
}

// TestAppointmentPairContract pins the shape SPIKE-01 observed: the source
// has no compound AREA-GESTION code, so AppointmentService carries the real
// (area_id, queue_id) pair and AppointmentSlot references that pair, never a
// service_code. The fields the source may omit (office, phone, email,
// description) stay optional so they marshal as explicit null (P-04).
func TestAppointmentPairContract(t *testing.T) {
	service, err := json.Marshal(sampleAppointmentService(true))
	if err != nil {
		t.Fatalf("marshal service: %v", err)
	}
	slot, err := json.Marshal(sampleAppointmentSlot(true))
	if err != nil {
		t.Fatalf("marshal slot: %v", err)
	}
	for _, tc := range []struct {
		name string
		body []byte
		want []string
		miss []string
	}{
		{name: "service", body: service, want: []string{"area_id", "queue_id"}, miss: []string{"code"}},
		{name: "slot", body: slot, want: []string{"area_id", "queue_id"}, miss: []string{"service_code"}},
	} {
		var keys map[string]json.RawMessage
		if err := json.Unmarshal(tc.body, &keys); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		for _, k := range tc.want {
			if _, ok := keys[k]; !ok {
				t.Errorf("%s does not carry %q: the real identity is the (area_id, queue_id) pair (SPIKE-01)", tc.name, k)
			}
		}
		for _, k := range tc.miss {
			if _, ok := keys[k]; ok {
				t.Errorf("%s still carries %q: the source has no such compound code (SPIKE-01)", tc.name, k)
			}
		}
	}
}
