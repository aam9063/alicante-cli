package pleno

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// fixtureIndexHTML assembles the index page the way the captures document
// it: the heading of `w3_plenos.txt` — the only capture that keeps the line
// where the page names its year — over the four session cards of
// `w3_plenos_fila.html` (kept íntegras, with their href). No shape of the
// page is invented here; both fragments are committed captures.
func fixtureIndexHTML(t *testing.T) []byte {
	t.Helper()
	cards, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "pleno", "w3_plenos_fila.html"))
	if err != nil {
		t.Fatalf("reading the committed card capture: %v", err)
	}
	// The capture keeps the cards and the form; the heading lives in the
	// text capture of the same page (SPIKE-05 §5.2).
	heading := "Plenos celebrados en el año 2026"
	return []byte(heading + "\n" + string(cards))
}

// TestParseSessionsPageReadsTheCards: the year comes from the heading, and
// every card answers its identity (fecha, sesion) from the href, its class
// mapped onto the §4 vocabulary, and the document links the card carries.
func TestParseSessionsPageReadsTheCards(t *testing.T) {
	year, sessions, err := parseSessionsPage(fixtureIndexHTML(t), SessionsURL)
	if err != nil {
		t.Fatalf("parseSessionsPage: %v", err)
	}
	if year != 2026 {
		t.Errorf("year = %d, want 2026 (from the heading, not from any query)", year)
	}
	if len(sessions) != 4 {
		t.Fatalf("got %d sessions, want 4 cards: %v", len(sessions), sessions)
	}
	wantIDs := []string{
		"pleno-2026-11-26-s1",
		"pleno-2026-10-08-s2",
		"pleno-2026-10-08-s3",
		"pleno-2026-09-24-s1",
	}
	for i, want := range wantIDs {
		if sessions[i].ID != want {
			t.Errorf("session %d: ID %q, want %q", i, sessions[i].ID, want)
		}
	}
	// Dates and classes, straight from the cards.
	if got := sessions[0].Date.Time(); got.Format("2006-01-02") != "2026-11-26" {
		t.Errorf("first session date: %s", got)
	}
	if sessions[0].Kind != model.KindOrdinaria {
		t.Errorf("first session kind: %s", sessions[0].Kind)
	}
	if sessions[1].Kind != model.KindExtraordinaria {
		t.Errorf("second session kind: %s (Extraordinario y Urgente maps to urgente, not here)", sessions[1].Kind)
	}
	if sessions[2].Kind != model.KindUrgente {
		t.Errorf("third session kind: %s, want urgente (Extraordinario y Urgente)", sessions[2].Kind)
	}
	// The same day carries two sessions: the numbers come from the href,
	// never from the card position (SPIKE-05 §5.2).
	if sessions[1].Sesion != 2 || sessions[2].Sesion != 3 {
		t.Errorf("the two sessions of 08-10: sesion %d and %d, want 2 and 3", sessions[1].Sesion, sessions[2].Sesion)
	}
	// Document links: the orden del día on every card, the extracto and the
	// acta only where the card carries them.
	for i, s := range sessions {
		if s.AgendaURL == "" {
			t.Errorf("session %d (%s) has no orden del día link", i, s.ID)
		}
		if !strings.Contains(s.AgendaURL, "tipo=1") || !strings.Contains(s.AgendaURL, "fecha="+fmt.Sprintf("%02d", s.Date.Time().Day())) {
			t.Errorf("session %d agenda URL does not carry its document identity: %s", i, s.AgendaURL)
		}
	}
	if sessions[0].ExtractoURL == "" || !strings.Contains(sessions[0].ExtractoURL, "extracto.php") {
		t.Errorf("first session extracto link: %q", sessions[0].ExtractoURL)
	}
	if sessions[1].ExtractoURL != "" {
		t.Errorf("the Extraordinario card carries no extracto link, got %q", sessions[1].ExtractoURL)
	}
	if sessions[1].MinutesURL != "" {
		t.Errorf("the acta is not published for the Extraordinario card, got %q", sessions[1].MinutesURL)
	}
	if sessions[2].MinutesURL == "" || !strings.Contains(sessions[2].MinutesURL, "tipo=2") {
		t.Errorf("the urgente card carries its acta link, got %q", sessions[2].MinutesURL)
	}
	// Every URL resolves against the canonical index the capture documents.
	if !strings.HasPrefix(sessions[0].AgendaURL, SessionsURL) {
		t.Errorf("agenda URL %q is not canonical against %s", sessions[0].AgendaURL, SessionsURL)
	}
}

// TestParseSessionsPageStopsOnShapeChange: a heading, a class or an
// identity the page no longer carries is source_changed (exit code 7),
// never a guessed session (P-04).
func TestParseSessionsPageStopsOnShapeChange(t *testing.T) {
	base := string(fixtureIndexHTML(t))
	cases := map[string]string{
		"sin encabezado de año":   strings.Replace(base, "Plenos celebrados en el año 2026", "Plenos celebrados", 1),
		"clase desconocida":       strings.Replace(base, "Ordinario", "Raro", 1),
		"tarjeta sin identidad":   strings.ReplaceAll(base, "fecha=26%2F11%2F2026&sesion=1", ""),
		"sin tarjetas":            "Plenos celebrados en el año 2026",
		"tipo de doc desconocido": strings.Replace(base, "tipo=1", "tipo=9", 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := parseSessionsPage([]byte(body), SessionsURL)
			if err == nil {
				t.Fatal("parseSessionsPage answered no error for a shape change")
			}
			if err.(*errs.Error).Type != errs.TypeSourceChanged {
				t.Errorf("error type %s, want source_changed", err.(*errs.Error).Type)
			}
		})
	}
}

// TestParseSessionsPageIsLineEndingAgnostic: the same index with CRLF line
// endings parses to the same sessions as the LF capture, because the parser
// reads the shape of the cards, never the line terminators: a checkout that
// carries CRLF and one that carries LF answer the same sessions.
func TestParseSessionsPageIsLineEndingAgnostic(t *testing.T) {
	lf := fixtureIndexHTML(t)
	crlf := bytes.ReplaceAll(lf, []byte("\n"), []byte("\r\n"))
	_, want, err := parseSessionsPage(lf, SessionsURL)
	if err != nil {
		t.Fatalf("parseSessionsPage (LF): %v", err)
	}
	_, got, err := parseSessionsPage(crlf, SessionsURL)
	if err != nil {
		t.Fatalf("parseSessionsPage (CRLF): %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("CRLF parse got %d sessions, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("session %d with CRLF:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}

// TestSessionIDIsDerivedFromTheSource: the identifier is the fecha and the
// sesion the href publishes, never a position index (S6).
func TestSessionIDIsDerivedFromTheSource(t *testing.T) {
	id, err := sessionID(2026, 11, 26, 1)
	if err != nil {
		t.Fatal(err)
	}
	if id != "pleno-2026-11-26-s1" {
		t.Errorf("ID %q", id)
	}
	// The same day with a different sesion number is a different session.
	id3, err := sessionID(2026, 10, 8, 3)
	if err != nil {
		t.Fatal(err)
	}
	if id3 == "pleno-2026-10-08-s2" {
		t.Error("two sessions of the same day share an identifier")
	}
	// Impossible dates stop the parse instead of building an identifier.
	if _, err := sessionID(2026, 13, 40, 1); err == nil {
		t.Error("an impossible date built an identifier")
	}
}
