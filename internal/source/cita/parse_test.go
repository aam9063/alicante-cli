package cita

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fixtureBytes loads one of the committed captures of SPIKE-01 (scrubbed, no
// PII) for the parser tests.
func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "cita", name))
	if err != nil {
		t.Fatalf("reading the capture %s: %v", name, err)
	}
	return body
}

// TestParseAreasFromCapture checks the traps of /servicio the capture was
// chosen to teach (SPIKE-01 §3.1): email null and "." are both absence, the
// padded postal code is trimmed, and the address "." means no office.
func TestParseAreasFromCapture(t *testing.T) {
	areas, err := parseAreas(fixtureBytes(t, "servicio.json"))
	if err != nil {
		t.Fatalf("parseAreas: %v", err)
	}
	if len(areas) != 4 {
		t.Fatalf("parseAreas gave %d áreas, want the 4 of the capture", len(areas))
	}
	byID := map[string]Area{}
	for _, a := range areas {
		byID[a.ID] = a
	}
	b, ok := byID["B"]
	if !ok {
		t.Fatal("the capture has no área B")
	}
	if b.Name != "Biciescuela/Taller patinetes eléctricos" {
		t.Errorf("B name %q", b.Name)
	}
	if b.Office == nil || *b.Office != "C/ Arzobispo Loaces 13, 4ª planta, 03003" {
		t.Errorf("B office %v, want the address with the trimmed postal code", b.Office)
	}
	if b.Email == nil || *b.Email != "[[CORREO_OCULTO]]" {
		t.Errorf("B email %v", b.Email)
	}
	a, ok := byID["A"]
	if !ok {
		t.Fatal("the capture has no área A")
	}
	if a.Email != nil {
		t.Errorf("A email %v, want nil: the source answers null and null is absence (P-04)", a.Email)
	}
	p, ok := byID["P"]
	if !ok {
		t.Fatal("the capture has no área P")
	}
	if p.Email != nil {
		t.Errorf("P email %v, want nil: the bare point \".\" is absence too (SPIKE-01)", p.Email)
	}
	if p.Phone != nil {
		t.Errorf("P phone %v, want nil", p.Phone)
	}
	if p.Office != nil {
		t.Errorf("P office %v, want nil: the address \".\" is absence", p.Office)
	}
}

// TestParseAreasRejectsWrongShape: a body that is no longer an array of
// áreas stops with source_changed, never guessed (P-04).
func TestParseAreasRejectsWrongShape(t *testing.T) {
	_, err := parseAreas([]byte(`{"id":"B"}`))
	var e *errs.Error
	if !asErrs(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("parseAreas accepted a wrong shape: %v", err)
	}
}

// TestParseGestionesFromCaptureR checks the single gestión of /cola?idServicio=R.
func TestParseGestionesFromCaptureR(t *testing.T) {
	gestiones, err := parseGestiones(fixtureBytes(t, "cola.json"), "R")
	if err != nil {
		t.Fatalf("parseGestiones: %v", err)
	}
	if len(gestiones) != 1 {
		t.Fatalf("parseGestiones gave %d gestiones, want 1", len(gestiones))
	}
	g := gestiones[0]
	if g.AreaID != "R" || g.QueueID != "A" {
		t.Errorf("gestión identity (%s, %s), want (R, A)", g.AreaID, g.QueueID)
	}
	if g.Name != "SANCIONES" {
		t.Errorf("gestión name %q", g.Name)
	}
	if g.Description == nil || *g.Description != "SANCIONES" {
		t.Errorf("gestión description %v", g.Description)
	}
	if g.DaysAhead == nil || *g.DaysAhead != 15 {
		t.Errorf("gestión days ahead %v, want maxCitas 15", g.DaysAhead)
	}
	if g.NeedsReason {
		t.Error("SANCIONES needs no reason (motivo false)")
	}
	if g.PhoneOnly {
		t.Error("SANCIONES is not phone-only (colaRestringida false)")
	}
}

// TestParseGestionesFromCaptureY checks the five registro gestiones of
// /cola?idServicio=Y: the queue ids are local to the área and the HTML of
// the descripcion is cleaned keeping the text (T2).
func TestParseGestionesFromCaptureY(t *testing.T) {
	gestiones, err := parseGestiones(fixtureBytes(t, "cola-Y.json"), "Y")
	if err != nil {
		t.Fatalf("parseGestiones: %v", err)
	}
	if len(gestiones) != 5 {
		t.Fatalf("parseGestiones gave %d gestiones, want the 5 of the capture", len(gestiones))
	}
	wantQueues := "KLMNP"
	seen := map[string]bool{}
	for _, g := range gestiones {
		seen[g.QueueID] = true
		if g.AreaID != "Y" {
			t.Errorf("gestión %s carries area %q, want Y", g.QueueID, g.AreaID)
		}
		if !g.NeedsReason {
			t.Errorf("gestión %s: the registro gestiones need a reason (motivo true)", g.QueueID)
		}
		if g.DaysAhead == nil || *g.DaysAhead != 15 {
			t.Errorf("gestión %s: days ahead %v, want 15", g.QueueID, g.DaysAhead)
		}
		d := ""
		if g.Description != nil {
			d = *g.Description
		}
		for _, banned := range []string{"<", ">", "&lt;", "  "} {
			if strings.Contains(d, banned) {
				t.Errorf("gestión %s: description still carries %q:\n%s", g.QueueID, banned, d)
			}
		}
	}
	if len(seen) != 5 {
		t.Errorf("queue ids seen %v, want the five local ids of the capture", seen)
	}
	for _, q := range wantQueues {
		if !seen[string(q)] {
			t.Errorf("queue id %q is missing from the capture", string(q))
		}
	}
	k := gestiones[0]
	if !strings.Contains(*k.Description, "C/ Santos Médicos, 8 - 03002") {
		t.Errorf("the cleaned description lost the address text:\n%s", *k.Description)
	}
	if !strings.Contains(*k.Description, "ESTA CITA ES ÚNICAMENTE PARA PRESENTAR DOCUMENTACIÓN") {
		t.Errorf("the cleaned description lost the sentence of the registro:\n%s", *k.Description)
	}
}

// TestParseGestionesWrongAreaStops: a body of another área than the one
// asked for means the source changed its contract; the parse stops instead
// of mislabelling every gestión (P-04).
func TestParseGestionesWrongAreaStops(t *testing.T) {
	_, err := parseGestiones(fixtureBytes(t, "cola.json"), "Y")
	var e *errs.Error
	if !asErrs(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("parseGestiones accepted gestiones of another área: %v", err)
	}
}

// TestCleanHTMLKeepsTextAndAccents: tags go, entities decode, the text and
// the accents of the source stay byte for byte (P-04, SPIKE-01).
func TestCleanHTMLKeepsTextAndAccents(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"<p>Cita &uacute;nica</p>", "Cita única"},
		{"C/ Santos Médicos, 8 - 03002<br>Tel.: X<br>Email: Y<p><FONT COLOR=\"RED\"><STRONG>ESTA CITA</STRONG></FONT>", "C/ Santos Médicos, 8 - 03002\nTel.: X\nEmail: Y\nESTA CITA"},
		{"SANCIONES", "SANCIONES"},
		{"", ""},
		{".", "."},
	} {
		if got := cleanHTML(tc.in); got != tc.want {
			t.Errorf("cleanHTML(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestParseSlotsFromEmptyDayCapture: the empty day of SPIKE-01 is a body
// with no times and no error (T5: an empty day is not an error).
func TestParseSlotsFromEmptyDayCapture(t *testing.T) {
	slots, err := parseSlots(fixtureBytes(t, "citas-disponibles-2026-12-11.json"), "R", "A", mustDate(t, "2026-12-11"), sampleRetrieved(), apiURL)
	if err != nil {
		t.Fatalf("parseSlots of an empty day: %v", err)
	}
	if len(slots) != 0 {
		t.Fatalf("parseSlots gave %d slots, want none", len(slots))
	}
}

// TestParseSlotsFromTimes: the array of "HH:MM:SS" the API returns becomes
// one slot per time, normalized to HH:MM (the official app cuts the
// seconds, SPIKE-01 §3.4), each with the (area, queue) pair it was asked
// for. The times here are the eight of the day the spike observed live.
func TestParseSlotsFromTimes(t *testing.T) {
	body := []byte(`["09:00:00","11:15:00","11:30:00","11:45:00","12:00:00","12:15:00","12:30:00","12:45:00"]`)
	slots, err := parseSlots(body, "R", "A", mustDate(t, "2026-12-10"), sampleRetrieved(), apiURL)
	if err != nil {
		t.Fatalf("parseSlots: %v", err)
	}
	if len(slots) != 8 {
		t.Fatalf("parseSlots gave %d slots, want 8", len(slots))
	}
	first := slots[0]
	if first.Time != "09:00" {
		t.Errorf("first slot time %q, want the seconds cut to 09:00", first.Time)
	}
	if first.AreaID != "R" || first.QueueID != "A" {
		t.Errorf("first slot identity (%s, %s), want (R, A)", first.AreaID, first.QueueID)
	}
	if first.Date.String() != "2026-12-10" {
		t.Errorf("first slot date %s", first.Date.String())
	}
	if first.Base.ID != "cita-hueco-R-A-20261210-0900" {
		t.Errorf("first slot id %q", first.Base.ID)
	}
	if first.Base.Source != "SRC-CITA" || first.Base.SourceURL != apiURL {
		t.Errorf("first slot base %+v", first.Base)
	}
	if first.Office != nil {
		t.Errorf("slot office %v, want nil: the endpoint gives no office per slot (P-04)", first.Office)
	}
	ids := map[string]bool{}
	for _, s := range slots {
		ids[s.Base.ID] = true
	}
	if len(ids) != 8 {
		t.Errorf("slot ids are not unique: %d ids for 8 slots", len(ids))
	}
	for _, s := range slots {
		if err := s.Validate(); err != nil {
			t.Errorf("slot %s does not validate: %v", s.Base.ID, err)
		}
	}
}

// TestParseSlotsRejectsWrongShape: a body that is no longer an array of
// HH:MM:SS strings stops with source_changed (P-04).
func TestParseSlotsRejectsWrongShape(t *testing.T) {
	for _, body := range []string{`{"error":"no"}`, `["9:00:00"]`, `["09:00"]`, `["09:00:00",null]`} {
		_, err := parseSlots([]byte(body), "R", "A", mustDate(t, "2026-12-10"), sampleRetrieved(), apiURL)
		var e *errs.Error
		if !asErrs(err, &e) || e.Type != errs.TypeSourceChanged {
			t.Errorf("parseSlots(%s) accepted a wrong shape: %v", body, err)
		}
	}
}

// sampleRetrieved is the fixed retrieved_at of the parser tests.
func sampleRetrieved() time.Time {
	return time.Date(2026, 12, 10, 11, 47, 0, 0, time.UTC)
}

// mustDate parses an ISO day for the tests.
func mustDate(t *testing.T, s string) model.Date {
	t.Helper()
	d, err := model.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%s): %v", s, err)
	}
	return d
}

// asErrs is errors.As for the typed errors of internal/errs.
func asErrs(err error, target **errs.Error) bool {
	return errors.As(err, target)
}

// TestCleanHTMLPointerTreatsThePointAsAbsence: the bare point the source
// uses for absence is absence in the descripcion too — the same criterion
// absText applies to the /servicio fields, so one source never carries two
// rules for absence (P-04, review CITA-01).
func TestCleanHTMLPointerTreatsThePointAsAbsence(t *testing.T) {
	if got := cleanHTMLPointer("."); got != nil {
		t.Errorf("cleanHTMLPointer(\".\") = %v, want nil: the point is absence", got)
	}
	if got := cleanHTMLPointer("<p>.</p>"); got != nil {
		t.Errorf("cleanHTMLPointer(\"<p>.</p>\") = %v, want nil", got)
	}
	got := cleanHTMLPointer("SANCIONES")
	if got == nil || *got != "SANCIONES" {
		t.Errorf("cleanHTMLPointer(\"SANCIONES\") = %v, want the text", got)
	}
}
