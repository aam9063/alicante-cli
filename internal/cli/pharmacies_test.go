package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/farmacias"
)

// farmaciasFixture loads one of the committed captures of the COF API.
func farmaciasFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "farmacias", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// farmaciasE2EServer serves the two API endpoints from the committed
// captures, routed by locality and day.
func farmaciasE2EServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/wp-json/wp-cofa/v2/locations", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(farmaciasFixture(t, "locations.json"))
	})
	mux.HandleFunc("/wp-json/wp-cofa/v2/pharmacies", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var name string
		switch {
		case q.Get("d") == "2026-12-12" && q.Get("l") == "13":
			name = "alicante-2026-12-12.json"
		case q.Get("l") == "58":
			name = "torrevieja-2026-12-11.json"
		default:
			name = "alicante-2026-12-11.json"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(farmaciasFixture(t, name))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// samplePharmaciesResult builds a deterministic PharmaciesResult with three
// duties of the Alicante capture, so the goldens never depend on the clock
// or the network.
func samplePharmaciesResult() app.PharmaciesResult {
	madrid := time.FixedZone("CET", 3600)
	ret := time.Date(2026, 12, 11, 13, 49, 0, 0, madrid)
	base := func(id string) model.Base {
		return model.Base{ID: id, Source: "EXT-FARMA", SourceURL: "https://cofalicante.com/farmacias-de-guardia/", RetrievedAt: ret}
	}
	address := func(s string) *string { return &s }
	duties := []model.PharmacyDuty{
		{
			Base:    base("farmacias-2026-12-11-100184"),
			Date:    model.NewDate(2026, 12, 11),
			From:    "09:30",
			To:      "09:30",
			Zone:    "Alicante/Alacant",
			Name:    "JORNET GARCIA, ISABEL",
			Address: address("AV. JIJONA, Nº44 ESQ. C/CREVILLENTE"),
		},
		{
			Base:    base("farmacias-2026-12-11-110198"),
			Date:    model.NewDate(2026, 12, 11),
			From:    "09:30",
			To:      "09:30",
			Zone:    "Alicante/Alacant",
			Name:    "CARRASCO GALIPIENSO, MARIA DOLORES",
			Address: address("C/ ELOY ARENAS, Nº46"),
		},
		{
			Base: base("farmacias-2026-12-10-100182"),
			Date: model.NewDate(2026, 12, 10),
			From: "09:30",
			To:   "09:30",
			Zone: "Alicante/Alacant",
			Name: "RIGUAL BONASTRE, SERGIO",
		},
	}
	notice := "El turno de guardia empieza y acaba a las 09:30 y dura 24 horas."
	meta := output.Meta{
		Source:      "EXT-FARMA",
		SourceURL:   "https://cofalicante.com/farmacias-de-guardia/",
		RetrievedAt: ret.Format(time.RFC3339),
		Attribution: "Colegio Oficial de Farmacéuticos de Alicante",
		Notice:      &notice,
	}.WithAge(time.Date(2026, 12, 11, 13, 50, 0, 0, madrid))
	return app.PharmaciesResult{Duties: duties, Zone: "Alicante/Alacant", Meta: meta}
}

// TestPharmaciesFlagsRegistered pins the row flags of §5.1 (S2), including
// the --near flag that answers a usage error until the callejero exists (T4).
func TestPharmaciesFlagsRegistered(t *testing.T) {
	farmaciasCmd := findByInvocation(New("0.1.0"), "farmacias")
	if farmaciasCmd == nil {
		t.Fatal("the pharmacies command is not registered under its alias farmacias")
	}
	for _, name := range []string{"now", "date", "zone", "near"} {
		if farmaciasCmd.LocalFlags().Lookup(name) == nil {
			t.Errorf("the pharmacies command misses its --%s flag", name)
		}
	}
}

// TestGoldenPharmaciesText pins the readable render: header with the zone
// and the day, one block per pharmacy with its guard hours, address and
// verdict of the moment, footer with source and freshness.
func TestGoldenPharmaciesText(t *testing.T) {
	var buf strings.Builder
	now := time.Date(2026, 12, 11, 13, 49, 0, 0, time.FixedZone("CET", 3600))
	if err := renderPharmaciesText(&buf, samplePharmaciesResult(), now, true); err != nil {
		t.Fatalf("renderPharmaciesText: %v", err)
	}
	checkGolden(t, "pharmacies.txt", buf.String())
}

// TestGoldenPharmaciesJSON pins the §6.1 envelope of the same result.
func TestGoldenPharmaciesJSON(t *testing.T) {
	var buf strings.Builder
	if err := renderPharmaciesEnvelope(&buf, samplePharmaciesResult()); err != nil {
		t.Fatalf("renderPharmaciesEnvelope: %v", err)
	}
	checkGolden(t, "pharmacies.json", buf.String())
}

// TestGoldenPharmaciesJSONL pins the one-envelope-per-line render (CORE-01).
func TestGoldenPharmaciesJSONL(t *testing.T) {
	var buf strings.Builder
	if err := renderPharmaciesJSONL(&buf, samplePharmaciesResult()); err != nil {
		t.Fatalf("renderPharmaciesJSONL: %v", err)
	}
	checkGolden(t, "pharmacies.jsonl", buf.String())
}

// TestGoldenPharmaciesDegraded pins the degraded render of S4: no duties,
// the telephone of the COF in the notice, and the stale marker.
func TestGoldenPharmaciesDegraded(t *testing.T) {
	var buf strings.Builder
	res := app.PharmaciesResult{
		Zone: "Alicante/Alacant",
		Meta: output.Meta{
			Source:      "EXT-FARMA",
			SourceURL:   "https://cofalicante.com/farmacias-de-guardia/",
			RetrievedAt: time.Date(2026, 12, 11, 13, 49, 0, 0, time.FixedZone("CET", 3600)).Format(time.RFC3339),
			Stale:       true,
			Attribution: "Colegio Oficial de Farmacéuticos de Alicante",
			Notice:      strPtr("Sin datos frescos de farmacias de guardia: llama al Colegio Oficial de Farmacéuticos de Alicante (965 123 123) o consulta https://cofalicante.com/farmacias-de-guardia/."),
		}.WithAge(time.Date(2026, 12, 11, 13, 50, 0, 0, time.FixedZone("CET", 3600))),
	}
	if err := renderPharmaciesText(&buf, res, time.Date(2026, 12, 11, 13, 49, 0, 0, time.FixedZone("CET", 3600)), true); err != nil {
		t.Fatalf("renderPharmaciesText: %v", err)
	}
	// The golden records the telephone of the COF masked: scripts/scan_pii.sh
	// forbids real telephones anywhere under testdata. The live binary shows
	// the real number; only the versioned golden is scrubbed.
	checkGolden(t, "pharmacies-stale.txt",
		strings.ReplaceAll(buf.String(), farmacias.COFPhone, "[[TELEFONO_OCULTO]]"))
}

// TestPharmaciesNearIsRefused pins T4: --near cannot be answered yet (the
// callejero is another source), so the flag is refused with a usage error
// that says what is missing, instead of being ignored.
func TestPharmaciesNearIsRefused(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", farmaciasE2EServer(t).URL)
	stdout, stderr, code := runMain("farmacias", "--near", "Calle Mayor")
	if code != 2 {
		t.Fatalf("alicante farmacias --near: exit code %d, want 2", code)
	}
	if !strings.Contains(stderr+stdout, "callejero") {
		t.Errorf("the refusal must say the callejero is missing:\nstdout=%s\nstderr=%s", stdout, stderr)
	}
}

// TestPharmaciesNowAndDateAreExclusive pins the exclusive pair of S2.
func TestPharmaciesNowAndDateAreExclusive(t *testing.T) {
	_, stderr, code := runMain("farmacias", "--now", "--date", "2026-12-11")
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "excluyentes") {
		t.Errorf("the refusal must name the exclusive options: %s", stderr)
	}
}

// TestPharmaciesRejectsSpanishDate pins the S8 trap at the entrance: a
// Spanish date is refused with the ISO format named, never sent to the API
// (where it would answer an empty list with 200).
func TestPharmaciesRejectsSpanishDate(t *testing.T) {
	_, stderr, code := runMain("farmacias", "--date", "11/12/2026")
	if code != 2 {
		t.Fatalf("exit code %d, want 2", code)
	}
	if !strings.Contains(stderr, "AAAA-MM-DD") {
		t.Errorf("the refusal must name the ISO format: %s", stderr)
	}
}

// TestPharmaciesEndToEnd runs the row against the captures served on
// loopback: 10 pharmacies of Alicante now, 6 of Torrevieja with --zone, and
// a different roster for --date 2026-12-12 (T5).
func TestPharmaciesEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", farmaciasE2EServer(t).URL)

	stdout, stderr, code := runMain("farmacias", "--json")
	if code != 0 {
		t.Fatalf("alicante farmacias --json: exit %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID      string  `json:"id"`
			Date    string  `json:"date"`
			From    string  `json:"from"`
			To      string  `json:"to"`
			Zone    string  `json:"zone"`
			Name    string  `json:"name"`
			Phone   *string `json:"phone"`
			Address *string `json:"address"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
			Stale  bool   `json:"stale"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 10 {
		t.Errorf("data holds %d pharmacies, want the 10 of the capture", len(envelope.Data))
	}
	if envelope.Meta.Source != "EXT-FARMA" {
		t.Errorf("meta source %q, want EXT-FARMA", envelope.Meta.Source)
	}
	if envelope.Meta.Stale {
		t.Error("fresh data must not be marked stale")
	}
	for _, item := range envelope.Data {
		if item.Phone != nil {
			t.Errorf("%s carries a telephone the API does not publish", item.ID)
		}
		if item.Address == nil {
			t.Errorf("%s lost its address", item.ID)
		}
		if item.From != "09:30" || item.To != "09:30" {
			t.Errorf("%s carries shift %s-%s", item.ID, item.From, item.To)
		}
	}

	stdoutTorre, stderrTorre, codeTorre := runMain("farmacias", "--zone", "Torrevieja", "--json")
	if codeTorre != 0 {
		t.Fatalf("alicante farmacias --zone Torrevieja --json: exit %d, stderr %q", codeTorre, stderrTorre)
	}
	var torre struct {
		Data []struct {
			Name string `json:"name"`
			From string `json:"from"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdoutTorre), &torre); err != nil {
		t.Fatalf("torrevieja stdout is not an envelope: %v\n%s", err, stdoutTorre)
	}
	if len(torre.Data) != 6 {
		t.Errorf("torrevieja holds %d pharmacies, want the 6 of the capture", len(torre.Data))
	}
	for _, item := range torre.Data {
		if item.From != "09:00" {
			t.Errorf("%s carries shift start %s, want 09:00", item.Name, item.From)
		}
	}

	stdoutNext, stderrNext, codeNext := runMain("farmacias", "--date", "2026-12-12", "--json")
	if codeNext != 0 {
		t.Fatalf("alicante farmacias --date 2026-12-12 --json: exit %d, stderr %q", codeNext, stderrNext)
	}
	var next struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdoutNext), &next); err != nil {
		t.Fatalf("12th stdout is not an envelope: %v\n%s", err, stdoutNext)
	}
	nowIDs := map[string]bool{}
	for _, item := range envelope.Data {
		nowIDs[item.ID] = true
	}
	overlap := 0
	for _, item := range next.Data {
		if nowIDs[item.ID] {
			overlap++
		}
	}
	if overlap == len(next.Data) {
		t.Error("the roster of the 12th equals the roster of the 11th: the two days must differ")
	}
}

// TestPharmaciesJSONLEndToEnd pins --jsonl: one envelope per line, each with
// the meta of the batch (P-08).
func TestPharmaciesJSONLEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", farmaciasE2EServer(t).URL)
	stdout, stderr, code := runMain("farmacias", "--jsonl")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) != 10 {
		t.Fatalf("got %d lines, want 10", len(lines))
	}
	for _, line := range lines {
		var envelope struct {
			Data []json.RawMessage `json:"data"`
			Meta struct {
				Source string `json:"source"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil {
			t.Fatalf("line is not an envelope: %v\n%s", err, line)
		}
		if len(envelope.Data) != 1 {
			t.Errorf("a jsonl line carries %d items, want 1", len(envelope.Data))
		}
		if envelope.Meta.Source != "EXT-FARMA" {
			t.Errorf("a jsonl line lost the meta source: %q", envelope.Meta.Source)
		}
	}
}

// TestPharmaciesTextModeEndToEnd pins the readable mode against the capture:
// names, addresses and the guard hours of the shift, no mojibake, and the
// source footer.
func TestPharmaciesTextModeEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", farmaciasE2EServer(t).URL)
	stdout, stderr, code := runMain("farmacias")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "JORNET GARCIA, ISABEL") {
		t.Errorf("the text output does not carry the pharmacy names:\n%s", stdout)
	}
	if !strings.Contains(stdout, "AV. JIJONA") {
		t.Errorf("the text output does not carry the addresses:\n%s", stdout)
	}
	if !strings.Contains(stdout, "09:30") {
		t.Errorf("the text output does not carry the guard hours:\n%s", stdout)
	}
	if strings.Contains(stdout, "Ã") {
		t.Error("the text output is mojibake")
	}
	if !strings.Contains(stdout, "Colegio") {
		t.Errorf("the footer does not name the source:\n%s", stdout)
	}
}

// TestPharmaciesUnknownZoneEndToEnd pins the usage error of an unknown zone
// through the binary.
func TestPharmaciesUnknownZoneEndToEnd(t *testing.T) {
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", farmaciasE2EServer(t).URL)
	_, stderr, code := runMain("farmacias", "--zone", "Barcelona")
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(stderr, "Barcelona") {
		t.Errorf("the refusal must name the zone: %s", stderr)
	}
}

// TestPharmaciesHitsTheFixtureServerOncePerCall pins P-06 politeness at the
// row: one catalogue request (cached) and one roster request per invocation.
func TestPharmaciesHitsTheFixtureServerOncePerCall(t *testing.T) {
	var hits int64
	mux := http.NewServeMux()
	mux.HandleFunc("/wp-json/wp-cofa/v2/locations", func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		_, _ = w.Write(farmaciasFixture(t, "locations.json"))
	})
	mux.HandleFunc("/wp-json/wp-cofa/v2/pharmacies", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		_ = r
		_, _ = w.Write(farmaciasFixture(t, "alicante-2026-12-11.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	t.Setenv("ALICANTE_BASE_URL_FARMACIAS", srv.URL)

	_, stderr, code := runMain("farmacias", "--zone", "Alicante/Alacant", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if got := atomic.LoadInt64(&hits); got != 2 {
		t.Errorf("one call must issue one catalogue fetch and one roster fetch, got %d requests", got)
	}
}
