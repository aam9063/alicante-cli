package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// placesGoldenTime is the fetch moment the goldens and the sample result
// pin, so they never depend on the clock: the capture instant plus five
// minutes, so the age of the meta is five minutes (P-08).
var placesGoldenTime = time.Date(2026, 12, 13, 12, 5, 0, 0, time.FixedZone("CET", 3600))

// placesGoldenSchedule is the schedule text the committed capture
// publishes, the same lines the app-level tests pin.
var placesGoldenSchedule = []string{
	"Invierno",
	"Sala adultos:",
	"De lunes a viernes, de 9:30 h a 20:00 h",
	"Sábados, domingos y festivos, cerrado",
	"Sala infantil-juvenil:",
	"De lunes a viernes, de 16:30 h a 20:00 h",
	"Mañanas, sábados, domingos y festivos, cerrado.",
	"Verano (desde 15 de junio, julio, agosto y hasta 15 de septiembre)",
	"Salas adultos e infantil-juvenil:",
	"Lunes a viernes: mañanas, de 9:00 h a 13:45 h",
}

// goldenPlaceCentral builds the sample of the facility the capture holds;
// it mirrors the mapping the app answers for the stored row, with the
// freshness fixed.
func goldenPlaceCentral() app.Place {
	lat, lon := 38.3388381, -0.513913099999968
	kind := "Bibliotecas"
	address := "Calle Vicente Chávarri, 47, 1º, 03007"
	email := "[[CORREO_OCULTO]]"
	description := "En esta Biblioteca Pública Municipal, puedes encontrar servicios de lectura en sala, préstamo interbibliotecario y talleres."
	district := "Florida Baja, Polígono Babel"
	mapURL := "https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.513913099999968&z=8"
	published := "2024-07-10T10:53:42+02:00"
	changed := "2024-07-10"
	return app.Place{
		ID:          "biblioteca-central-florida-babel",
		Source:      "SRC-EQUIP",
		SourceURL:   "https://www.alicante.es/es/equipamientos/biblioteca-central-florida-babel",
		RetrievedAt: "2026-12-13T12:00:00+01:00",
		Name:        "Biblioteca Central Florida-Babel",
		Kind:        &kind,
		Lineage:     []string{"Equipamientos culturales", "Bibliotecas"},
		Address:     &address,
		Phones:      []string{"[[TELEFONO_OCULTO]]"},
		Email:       &email,
		Schedule:    placesGoldenSchedule,
		Description: &description,
		District:    &district,
		MapURL:      &mapURL,
		Latitude:    &lat,
		Longitude:   &lon,
		PublishedAt: &published,
		ChangedAt:   &changed,
	}
}

// goldenPlacePolideportivo is the second sample facility: a sheet that
// publishes fewer fields, so the golden pins the nulls too (P-04).
func goldenPlacePolideportivo() app.Place {
	kind := "Polideportivos"
	address := "Avenida de Denia, 47"
	return app.Place{
		ID:          "polideportivo-pla-del-bon-repos",
		Source:      "SRC-EQUIP",
		SourceURL:   "https://www.alicante.es/es/equipamientos/polideportivo-pla-del-bon-repos",
		RetrievedAt: "2026-12-13T12:00:00+01:00",
		Name:        "Polideportivo Pla del Bon Repós",
		Kind:        &kind,
		Lineage:     []string{"Equipamientos deportivos", "Polideportivos"},
		Address:     &address,
		Phones:      []string{},
		Schedule:    []string{"De lunes a sábado, de 7 h a 22 h"},
	}
}

// placesSampleMeta is the meta of the golden answers, fixed.
func placesSampleMeta(notice string) output.Meta {
	return output.Meta{
		Source:      "SRC-EQUIP",
		SourceURL:   "https://www.alicante.es/es/equipamientos",
		RetrievedAt: placesGoldenTime.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(placesGoldenTime.Add(5 * time.Minute))
}

// samplePlacesResult builds the deterministic answer of the listing the
// goldens pin: the capture facility plus one sparser facility, without
// open_now (the listing golden is the no-flag contract).
func samplePlacesResult() app.PlacesResult {
	notice := app.PlacesNotice
	return app.PlacesResult{
		Places: []app.Place{goldenPlaceCentral(), goldenPlacePolideportivo()},
		Meta:   placesSampleMeta(notice),
	}
}

// samplePlacesShowResult builds the deterministic answer of `places show`:
// the full sheet, with the open_now the arithmetic answered at the fixed
// clock of the goldens (a Friday morning in winter).
func samplePlacesShowResult() app.PlacesShowResult {
	place := goldenPlaceCentral()
	open := true
	place.OpenNow = &open
	notice := app.PlacesNotice
	meta := output.Meta{
		Source:      "SRC-EQUIP",
		SourceURL:   place.SourceURL,
		RetrievedAt: placesGoldenTime.Format(time.RFC3339),
		PublishedAt: place.PublishedAt,
		Attribution: "Ayuntamiento de Alicante",
		Notice:      &notice,
	}.WithAge(placesGoldenTime.Add(5 * time.Minute))
	return app.PlacesShowResult{Place: place, Meta: meta}
}

// samplePlacesSyncResult builds the deterministic answer of `places sync`
// the goldens pin: the seed, its first sibling and the nine sibling links
// the fixture server does not serve.
func samplePlacesSyncResult() app.PlacesSyncResult {
	return app.PlacesSyncResult{
		Seen:       2,
		Downloaded: 2,
		Skipped:    0,
		Failed:     9,
		Meta:       placesSampleMeta(app.PlacesSyncNotice),
	}
}

// samplePlacesEmptyResult is the honest empty of an index nobody has
// synced: a success whose notice sends the person to `places sync` (S9).
func samplePlacesEmptyResult() app.PlacesResult {
	notice := app.PlacesEmptyNotice + " " + app.PlacesNotice
	return app.PlacesResult{Places: []app.Place{}, Meta: placesSampleMeta(notice)}
}

// TestGoldenPlacesText pins the readable listing: header with the count,
// one block per facility with its type, its address and the command that
// opens it, and the footer with source, freshness and notice.
func TestGoldenPlacesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesText(&buf, samplePlacesResult()); err != nil {
		t.Fatalf("renderPlacesText: %v", err)
	}
	checkGolden(t, "places.txt", buf.String())
}

// TestGoldenPlacesJSON pins the §6.1 envelope of the same answer.
func TestGoldenPlacesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesEnvelope(&buf, samplePlacesResult()); err != nil {
		t.Fatalf("renderPlacesEnvelope: %v", err)
	}
	checkGolden(t, "places.json", buf.String())
}

// TestGoldenPlacesJSONL pins the one-envelope-per-line render (CORE-01).
func TestGoldenPlacesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesJSONL(&buf, samplePlacesResult()); err != nil {
		t.Fatalf("renderPlacesJSONL: %v", err)
	}
	checkGolden(t, "places.jsonl", buf.String())
}

// TestGoldenPlacesEmptyText pins the empty index: a success whose notice
// sends the person to `places sync`, never an error (S9).
func TestGoldenPlacesEmptyText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesText(&buf, samplePlacesEmptyResult()); err != nil {
		t.Fatalf("renderPlacesText: %v", err)
	}
	checkGolden(t, "places-empty.txt", buf.String())
}

// TestGoldenPlacesShowText pins the readable sheet: the name, the type,
// the address and the contact details, the schedule verbatim, the open_now
// the arithmetic answered, the description, the Guía Urbana link and the
// update stamps.
func TestGoldenPlacesShowText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesShowText(&buf, samplePlacesShowResult()); err != nil {
		t.Fatalf("renderPlacesShowText: %v", err)
	}
	checkGolden(t, "places-show.txt", buf.String())
}

// TestGoldenPlacesShowJSON pins the §6.1 envelope of the sheet.
func TestGoldenPlacesShowJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesShowEnvelope(&buf, samplePlacesShowResult()); err != nil {
		t.Fatalf("renderPlacesShowEnvelope: %v", err)
	}
	checkGolden(t, "places-show.json", buf.String())
}

// TestGoldenPlacesShowJSONL pins the one-envelope-per-line render of the
// sheet.
func TestGoldenPlacesShowJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesShowJSONL(&buf, samplePlacesShowResult()); err != nil {
		t.Fatalf("renderPlacesShowJSONL: %v", err)
	}
	checkGolden(t, "places-show.jsonl", buf.String())
}

// TestGoldenPlacesSyncText pins the readable answer of `places sync`: the
// counts of the walk and the courtesy notice of the crawl delay.
func TestGoldenPlacesSyncText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesSyncText(&buf, samplePlacesSyncResult()); err != nil {
		t.Fatalf("renderPlacesSyncText: %v", err)
	}
	checkGolden(t, "places-sync.txt", buf.String())
}

// TestGoldenPlacesSyncJSON pins the §6.1 envelope of the sync counts.
func TestGoldenPlacesSyncJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPlacesSyncEnvelope(&buf, samplePlacesSyncResult()); err != nil {
		t.Fatalf("renderPlacesSyncEnvelope: %v", err)
	}
	checkGolden(t, "places-sync.json", buf.String())
}

// TestPlacesValidatesAgainstItsSchema: every data item of the listing
// validates against schemas/place.json, the contract of the row (S6).
func TestPlacesValidatesAgainstItsSchema(t *testing.T) {
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", "place.json"))
	if err != nil {
		t.Fatalf("reading schemas/place.json: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/place.json: %v", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/place.json", doc)
	sch, err := compiler.Compile("schemas/place.json")
	if err != nil {
		t.Fatalf("compiling schemas/place.json: %v", err)
	}
	for name, render := range map[string]func(*bytes.Buffer) error{
		"listing": func(buf *bytes.Buffer) error { return renderPlacesEnvelope(buf, samplePlacesResult()) },
		"show":    func(buf *bytes.Buffer) error { return renderPlacesShowEnvelope(buf, samplePlacesShowResult()) },
		"empty":   func(buf *bytes.Buffer) error { return renderPlacesEnvelope(buf, samplePlacesEmptyResult()) },
	} {
		var buf bytes.Buffer
		if err := render(&buf); err != nil {
			t.Fatalf("%s render: %v", name, err)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
			t.Fatalf("%s: stdout is not an envelope: %v", name, err)
		}
		for i, raw := range envelope.Data {
			item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("%s: parsing data item %d: %v", name, i, err)
			}
			if err := sch.Validate(item); err != nil {
				t.Errorf("%s: data item %d does not validate against schemas/place.json: %v", name, i, err)
			}
		}
	}
}

// TestPlacesHasABody: the row answers instead of the not-implemented hole,
// and the alias reaches the same body.
func TestPlacesHasABody(t *testing.T) {
	for _, name := range []string{"places", "equipamientos"} {
		cmd := findByInvocation(New("0.1.0"), name)
		if cmd == nil {
			t.Fatalf("the %s command is not registered", name)
		}
		if cmd.Annotations[annotationNotImplemented] == "true" {
			t.Errorf("the %s row still carries the not-implemented annotation", name)
		}
		if cmd.RunE == nil {
			t.Errorf("the %s row has no body", name)
		}
	}
}

// TestPlacesEmptyIndexIsASuccess: with a fresh data directory the listing
// answers exit 0 with the notice that sends the person to `places sync` —
// never an error, never an invented facility (S9).
func TestPlacesEmptyIndexIsASuccess(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, args := range [][]string{{"places", "--json"}, {"equipamientos", "--json"}} {
		stdout, stderr, code := runMain(args...)
		if code != 0 {
			t.Fatalf("alicante %v: exit code %d, stderr %q", args, code, stderr)
		}
		var envelope struct {
			Data []json.RawMessage `json:"data"`
			Meta struct {
				Source string  `json:"source"`
				Notice *string `json:"notice"`
			} `json:"meta"`
		}
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Fatalf("alicante %v: stdout is not an envelope: %v\n%s", args, err, stdout)
		}
		if len(envelope.Data) != 0 {
			t.Errorf("alicante %v: an empty index answered %d facilities", args, len(envelope.Data))
		}
		if envelope.Meta.Source != "SRC-EQUIP" {
			t.Errorf("alicante %v: meta source %q, want SRC-EQUIP", args, envelope.Meta.Source)
		}
		if envelope.Meta.Notice == nil || !strings.Contains(*envelope.Meta.Notice, "places sync") {
			t.Errorf("alicante %v: the notice must send the person to places sync: %v", args, envelope.Meta.Notice)
		}
	}
}

// TestPlacesShowAsksForAnIDAndRefusesWhatItCannotApply: the show body
// needs one ID, refuses --json with --jsonl and refuses the listing
// filters a single sheet cannot use.
func TestPlacesShowAsksForAnIDAndRefusesWhatItCannotApply(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if _, _, code := runMain("places", "show"); code != 2 {
		t.Errorf("places show without ID: exit %d, want 2", code)
	}
	if _, _, code := runMain("places", "show", "biblioteca-central-florida-babel", "--kind", "bibliotecas"); code != 2 {
		t.Errorf("places show --kind: exit %d, want 2", code)
	}
	if _, _, code := runMain("places", "--offline"); code != 2 {
		t.Errorf("places --offline: exit %d, want 2", code)
	}
	stdout, _, code := runMain("places", "--json", "--jsonl")
	if code != 2 || !strings.Contains(stdout, "excluyentes") {
		t.Errorf("places --json --jsonl: exit %d, stdout %q", code, stdout)
	}
}

// TestPlacesSyncOfflineIsSourceUnavailable: without network and without a
// cache, the sync answers the source_unavailable envelope with exit 6,
// never a silent success (S9). The progress of the walk goes to stderr
// (S9), never to stdout.
func TestPlacesSyncOfflineIsSourceUnavailable(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr, code := runMain("places", "sync", "--offline", "--json")
	if code != 6 {
		t.Fatalf("places sync --offline: exit %d, want 6; stderr %q", code, stderr)
	}
	var envelope struct {
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an error envelope: %v\n%s", err, stdout)
	}
	if envelope.Error.Type != "source_unavailable" {
		t.Errorf("error type %q, want source_unavailable", envelope.Error.Type)
	}
	if strings.Contains(stdout, "Leyendo") {
		t.Errorf("progress reached stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "Leyendo las fichas") {
		t.Errorf("the sync announcement never reached stderr: %q", stderr)
	}
}
