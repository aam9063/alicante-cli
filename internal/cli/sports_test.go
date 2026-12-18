package cli

// The tests of the sports rows serve the committed captures of
// testdata/dep-web from a local server (127.0.0.1, the only host a test
// may touch, AGENTS.md §5.1) and point the dep-web source at it with the
// base URL environment variable. No test writes into the user's real
// database: the data directory goes to a temp dir (the injection the
// composition tests of DIA-02 use).

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// sportsFixtureServer serves the committed captures by path the way the
// portal serves them.
func sportsFixtureServer(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dep-web", file))
			if err != nil {
				t.Fatalf("reading the committed capture %s: %v", file, err)
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("/es/equipamientos/deportes", serve("guia-deportes.html"))
	mux.HandleFunc("/es/noticias/horario-bano-libre-piscinas-municipales-4", serve("horario-bano-libre.html"))
	mux.HandleFunc("/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes", serve("alta-usuario.html"))
	mux.HandleFunc("/es/equipamientos/", func(w http.ResponseWriter, r *http.Request) {
		serve(strings.TrimPrefix(r.URL.Path, "/es/equipamientos/")+".html")(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// withSportsFixtures points the source at the captures and fixes the
// clock at the capture day, so the freshness never depends on the wall.
func withSportsFixtures(t *testing.T) {
	t.Helper()
	t.Setenv("ALICANTE_BASE_URL_DEP_WEB", sportsFixtureServer(t))
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	previous := newApp
	fixed := time.Date(2026, 12, 15, 12, 0, 0, 0, model.Madrid())
	newApp = func(version string, opts ...app.Option) *app.App {
		return app.New(version, append(opts, app.WithClock(func() time.Time { return fixed }))...)
	}
	t.Cleanup(func() { newApp = previous })
}

// TestSportsFacilitiesFlagsRegistered: the rows are real bodies, not the
// not-implemented stub of the registration table.
func TestSportsFacilitiesFlagsRegistered(t *testing.T) {
	cmd := findByInvocation(New("0.1.0"), "facilities")
	if cmd == nil {
		t.Fatal("the facilities command is not registered")
	}
	if cmd.Annotations[annotationNotImplemented] == "true" {
		t.Error("the facilities row is still marked not-implemented")
	}
	if findByInvocation(New("0.1.0"), "instalaciones") == nil {
		t.Error("the instalaciones alias does not resolve")
	}
	if cmd.Flags().Lookup("kind") == nil {
		t.Error("the facilities row does not register --kind")
	}
	if cmd.Flags().Lookup("open-now") == nil {
		t.Error("the facilities row does not register --open-now")
	}
	acc := findByInvocation(New("0.1.0"), "account")
	if acc == nil || acc.Annotations[annotationNotImplemented] == "true" {
		t.Error("the account row is not a real body")
	}
	if findByInvocation(New("0.1.0"), "cuenta") == nil {
		t.Error("the cuenta alias does not resolve")
	}
}

// TestSportsFacilitiesEndToEndServesTheCaptures: over the real captures
// the answer carries the 27 published facilities with their address, the
// published horario of the pools linked to the hours news and the meta of
// the source.
func TestSportsFacilitiesEndToEndServesTheCaptures(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "facilities", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		SchemaVersion string `json:"schema_version"`
		Data          []struct {
			ID      string `json:"id"`
			Kind    string `json:"kind"`
			Address string `json:"address"`
			OpenNow *bool  `json:"open_now"`
			Hours   []struct {
				Days          string `json:"days"`
				State         string `json:"state"`
				EffectiveDate string `json:"effective_date"`
			} `json:"hours"`
		} `json:"data"`
		Meta struct {
			Source      string `json:"source"`
			SourceURL   string `json:"source_url"`
			Attribution string `json:"attribution"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if envelope.SchemaVersion != "1" {
		t.Errorf("schema_version %q, want 1", envelope.SchemaVersion)
	}
	if len(envelope.Data) != 27 {
		t.Fatalf("data carries %d items, want 27", len(envelope.Data))
	}
	if envelope.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta source %q, want SRC-DEP-WEB", envelope.Meta.Source)
	}
	if !strings.Contains(envelope.Meta.SourceURL, "equipamientos/deportes") {
		t.Errorf("meta source_url %q, want the guide (P-05)", envelope.Meta.SourceURL)
	}
	for _, item := range envelope.Data {
		if item.OpenNow != nil {
			t.Errorf("%s answers open_now %v, want null (the source publishes no live state)", item.ID, *item.OpenNow)
		}
		if item.Address == "" {
			t.Errorf("%s answers without an address", item.ID)
		}
	}
}

// TestSportsFacilitiesKindEndToEnd: --kind filters by the published type
// and the notice declares the filter.
func TestSportsFacilitiesKindEndToEnd(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "facilities", "--kind", "piscinas", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			Kind string `json:"kind"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 3 {
		t.Fatalf("--kind piscinas served %d items, want 3", len(envelope.Data))
	}
	for _, item := range envelope.Data {
		if item.Kind != "Piscinas" {
			t.Errorf("served kind %q, want Piscinas", item.Kind)
		}
	}
	if !strings.Contains(envelope.Meta.Notice, "--kind") {
		t.Errorf("the notice does not declare the filter: %q", envelope.Meta.Notice)
	}
}

// TestSportsFacilitiesOpenNowNoticeEndToEnd: --open-now serves all the
// facilities with open_now null and the notice that says the source
// publishes no live state (owner's scope, 2026-12-15).
func TestSportsFacilitiesOpenNowNoticeEndToEnd(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "facilities", "--open-now", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			OpenNow *bool `json:"open_now"`
		} `json:"data"`
		Meta struct {
			Notice string `json:"notice"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 27 {
		t.Fatalf("--open-now served %d items, want 27", len(envelope.Data))
	}
	for _, item := range envelope.Data {
		if item.OpenNow != nil {
			t.Fatalf("open_now %v, want null", *item.OpenNow)
		}
	}
	if !strings.Contains(envelope.Meta.Notice, "no publica") {
		t.Errorf("the notice does not say the source publishes no live state: %q", envelope.Meta.Notice)
	}
}

// TestSportsFacilitiesTextMentionsTheHoursNews: in text mode the pools
// show the structured hours with their effective dates and the link to
// the news the fichas give.
func TestSportsFacilitiesTextMentionsTheHoursNews(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "facilities")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "Instalaciones deportivas · 27 instalaciones") {
		t.Errorf("the header does not count the published facilities:\n%s", stdout[:min(400, len(stdout))])
	}
	if !strings.Contains(stdout, "horario-bano-libre-piscinas-municipales-4") {
		t.Error("the text does not link the hours news the fichas give")
	}
	if !strings.Contains(stdout, "desde el 2026-09-07") {
		t.Error("the text does not carry the effective date of the Luis Asensi pool")
	}
	if !strings.Contains(stdout, "CERRADA al baño libre") {
		t.Error("the text does not carry the CERRADA state of the Monte Tossal exterior pool")
	}
}

// TestSportsAccountEndToEndServesTheTramite: over the capture the account
// answer carries the platform handoff, the ten in-person points and the
// documentation.
func TestSportsAccountEndToEndServesTheTramite(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "account", "--json")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	var envelope struct {
		Data []struct {
			PlatformURL string   `json:"platform_url"`
			Allows      []string `json:"allows"`
			Points      []string `json:"points_of_service"`
		} `json:"data"`
		Meta struct {
			Source string `json:"source"`
		} `json:"meta"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("data carries %d items, want 1", len(envelope.Data))
	}
	acc := envelope.Data[0]
	if acc.PlatformURL != "https://w2.alicante.es/ciudadano/" {
		t.Errorf("platform %q, want the handoff the trámite publishes", acc.PlatformURL)
	}
	if len(acc.Allows) != 5 {
		t.Errorf("allows %d items, want 5", len(acc.Allows))
	}
	if len(acc.Points) != 10 {
		t.Errorf("points %d items, want 10", len(acc.Points))
	}
	if envelope.Meta.Source != "SRC-DEP-WEB" {
		t.Errorf("meta source %q", envelope.Meta.Source)
	}
}

// TestSportsAccountTextIsAHandoff: the text tells the person that the
// entry into the platform is theirs, and never presents a credential.
func TestSportsAccountTextIsAHandoff(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "account")
	if code != 0 {
		t.Fatalf("exit code %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "la entrada es tuya") {
		t.Errorf("the text does not say the entry is the person's:\n%s", stdout[:min(500, len(stdout))])
	}
	if strings.Contains(strings.ToLower(stdout), "contraseña") {
		t.Error("the text carries a credential")
	}
}

// TestSportsAliasEqualsRow: `alicante deportes instalaciones` and
// `alicante sports facilities` print the same thing, byte for byte (D-01),
// through the route the family root carries.
func TestSportsAliasEqualsRow(t *testing.T) {
	withSportsFixtures(t)
	rowOut, rowErr, rowCode := runMain("sports", "facilities", "--json")
	aliasOut, aliasErr, aliasCode := runMain("deportes", "instalaciones", "--json")
	if rowCode != 0 || aliasCode != 0 {
		t.Fatalf("exit codes row=%d alias=%d, stderr %q %q", rowCode, aliasCode, rowErr, aliasErr)
	}
	if rowOut != aliasOut {
		t.Errorf("the route and the row disagree:\n--- row ---\n%.400s\n--- route ---\n%.400s", rowOut, aliasOut)
	}
	accRow, _, accRowCode := runMain("sports", "account", "--json")
	accAlias, _, accAliasCode := runMain("deportes", "cuenta", "--json")
	if accRowCode != 0 || accAliasCode != 0 {
		t.Fatalf("account exit codes row=%d alias=%d", accRowCode, accAliasCode)
	}
	if accRow != accAlias {
		t.Errorf("the account route and the row disagree")
	}
}

// TestSportsFacilitiesOfflineFailsWithExit6: --offline in a fresh process
// answers the source_unavailable envelope, exit 6 (§5.2).
func TestSportsFacilitiesOfflineFailsWithExit6(t *testing.T) {
	withSportsFixtures(t)
	stdout, stderr, code := runMain("sports", "facilities", "--offline")
	if code != 6 {
		t.Fatalf("exit code %d, want 6 (source_unavailable), stderr %q", code, stderr)
	}
	if !strings.Contains(stderr, "no tiene páginas de deportes en caché") {
		t.Errorf("stderr %q does not say what --offline is missing", stderr)
	}
	if stdout != "" {
		t.Errorf("a text-mode error left %q on stdout", stdout)
	}
}

// sportsGoldenTime is the fetch moment the goldens pin: the capture instant
// plus one minute, so the age of the meta is one minute (P-08).
var sportsGoldenTime = time.Date(2026, 12, 15, 12, 1, 0, 0, model.Madrid())

// sportsOpenNowNotice is the notice the goldens pin: the same sentence the
// use case carries.
var sportsOpenNowNotice = "La fuente no publica el estado de apertura en vivo de las instalaciones: open_now es null en todas y no se calcula. Lo que publica es el horario de cada ficha y, para las piscinas, la noticia de horarios con sus fechas de entrada en vigor (enlazada en cada instalación): https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4"

// sampleSportsFacilities builds a deterministic result with two published
// facilities of the capture, one of them linked to the hours news.
func sampleSportsFacilities() app.SportsFacilitiesResult {
	online := false
	hours := []app.SportsHoursEntry{
		{Facility: `PISCINA MUNICIPAL MONTE TOSSAL "JOSÉ ANTONIO CHICOY"`, Space: strPtrOf("PISCINA INTERIOR"), Days: strPtrOf("Lunes a viernes"), Ranges: rangesPtr("8:00-21:30"), Raw: "Lunes a viernes de 8:00h a 21:30h"},
		{Facility: `PISCINA MUNICIPAL MONTE TOSSAL "JOSÉ ANTONIO CHICOY"`, Space: strPtrOf("PISCINA EXTERIOR"), State: strPtrOf("cerrada"), Ranges: rangesPtr(), Raw: "CERRADA al baño libre."},
	}
	facilities := []app.SportsFacility{
		{
			ID:               "complejo-piscinas-monte-tossal-jose-antonio-chicoy",
			Source:           "SRC-DEP-WEB",
			SourceURL:        "https://www.alicante.es/es/equipamientos/complejo-piscinas-monte-tossal-jose-antonio-chicoy",
			RetrievedAt:      sportsGoldenTime,
			Name:             `Complejo de Piscinas Monte Tossal "José Antonio Chicoy"`,
			Kind:             strPtrOf("Piscinas"),
			KindPath:         strPtrOf("Instalaciones deportivas › Piscinas"),
			StreetType:       strPtrOf("Calle"),
			Street:           strPtrOf("Foguerer Romeu Zarandieta"),
			Number:           strPtrOf("2"),
			PostalCode:       strPtrOf("03005"),
			Address:          strPtrOf("Calle Foguerer Romeu Zarandieta 2, 03005"),
			GuideURL:         strPtrOf("https://guiaurbana.alicante.es?lat=38.3555228183233&lon=-0.493429899215698&z=8"),
			Latitude:         latPtr(38.3555228183233),
			Longitude:        latPtr(-0.493429899215698),
			Schedule:         []string{"El horario de baño libre se indica en el siguiente enlace: Horario Baño Libre Piscinas Municipales de Alicante"},
			ScheduleURL:      strPtrOf("https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4"),
			Hours:            hours,
			ReservableOnline: nil,
		},
		{
			ID:               "campo-futbol-cabo",
			Source:           "SRC-DEP-WEB",
			SourceURL:        "https://www.alicante.es/es/equipamientos/campo-futbol-cabo",
			RetrievedAt:      sportsGoldenTime,
			Name:             "Campo de Fútbol El Cabo",
			Kind:             strPtrOf("Campos de fútbol"),
			KindPath:         strPtrOf("Instalaciones deportivas › Campos de fútbol"),
			StreetType:       strPtrOf("Calle"),
			Street:           strPtrOf("Palangre"),
			Number:           strPtrOf("11"),
			PostalCode:       strPtrOf("03540"),
			Address:          strPtrOf("Calle Palangre 11, 03540"),
			GuideURL:         strPtrOf("https://guiaurbana.alicante.es/?lat=38.3587284077781&lon=-0.42620301246643066&z=8"),
			Latitude:         latPtr(38.3587284077781),
			Longitude:        latPtr(-0.42620301246643066),
			Schedule:         []string{"A consultar en la instalación o en las oficinas de la Concejalía."},
			Hours:            []app.SportsHoursEntry{},
			ReservableOnline: &online,
			ReservationText:  strPtrOf("Lugar y forma de reserva: En las Oficinas de la Concejalía de Deportes de Alicante."),
		},
	}
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/equipamientos/deportes", sportsGoldenTime, sportsOpenNowNotice)
	return app.SportsFacilitiesResult{Facilities: facilities, Meta: meta}
}

// sampleSportsAccount builds a deterministic account result from the
// capture's facts.
func sampleSportsAccount() app.SportsAccountResult {
	account := app.SportsAccount{
		ID:               "tramite-alta-como-usuario-registrado-concejalia-deportes",
		Source:           "SRC-DEP-WEB",
		SourceURL:        "https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes",
		RetrievedAt:      sportsGoldenTime,
		PlatformURL:      "https://w2.alicante.es/ciudadano/",
		Allows:           []string{"Reservas de pistas de pádel.", "Reservas de pistas del Área Deportiva de la Playa de San Juan (próximamente)", "Inscripción en actividades y cursillos.", "Compra de abonos para el uso piscina, pista de atletismo, etc,.", "Gestión de pagos y anulaciones de los servicios anteriores."},
		EntitiesExcluded: strPtrOf("La aplicación no está habilitada para su utilización por parte de entidades deportivas."),
		Points:           []string{`Estadio de Atletismo "Joaquín Villar"`, "Ciudad Deportiva \"Antonio Valls\"", "Complejo de Piscinas Monte Tossal \"José Antonio Chicoy\"", "Pabellón Municipal Central \"Pitiu Rochel\"", "Pabellón Municipal Florida Babel", "Piscina Municipal \"Luis Asensi\" (antigua Cochera de Tranvías)", "Piscina Municipal Vía Parque", "Pabellón Ciudad Jardín \"Nacho Novoa\"", "Polideportivo Rubén Berenguer Ayala (Albufereta)", "Campo de Fútbol El Cabo"},
		Documentation:    []string{"Usuario particular:", "Si el usuario es mayor de edad, deberá aportar: DNI, NIE ó Pasaporte", "Si el usuario es menor de edad, deberá aportar: DNI, NIE o Pasaporte (Si lo tuviera), y DNI, NIE o Pasaporte (del padre, madre o tutor), además de acreditar la filiación familiar."},
		ClubsNote:        strPtrOf("Consultar con las oficinas centrales de la Concejalía de Deportes"),
	}
	meta := outputMeta("SRC-DEP-WEB", "https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes", sportsGoldenTime, "")
	return app.SportsAccountResult{Account: account, Meta: meta}
}

// outputMeta builds the meta the samples pin. The age the envelope carries
// is computed by the use case, so the samples leave AgeSeconds unset the
// way a result built by hand does.
func outputMeta(source, url string, retrieved time.Time, notice string) output.Meta {
	m := output.Meta{
		Source:      source,
		SourceURL:   url,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: "Ayuntamiento de Alicante",
	}
	if notice != "" {
		m.Notice = &notice
	}
	return m
}

// TestGoldenSportsFacilitiesText pins the readable render of the row.
func TestGoldenSportsFacilitiesText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsFacilitiesText(&buf, sampleSportsFacilities()); err != nil {
		t.Fatalf("renderSportsFacilitiesText: %v", err)
	}
	checkGolden(t, "sports-facilities.txt", buf.String())
}

// TestGoldenSportsFacilitiesJSON pins the §6.1 envelope of the same result.
func TestGoldenSportsFacilitiesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsFacilitiesEnvelope(&buf, sampleSportsFacilities()); err != nil {
		t.Fatalf("renderSportsFacilitiesEnvelope: %v", err)
	}
	checkGolden(t, "sports-facilities.json", buf.String())
}

// TestGoldenSportsFacilitiesJSONL pins the one-envelope-per-line contract
// (CORE-01).
func TestGoldenSportsFacilitiesJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsFacilitiesJSONL(&buf, sampleSportsFacilities()); err != nil {
		t.Fatalf("renderSportsFacilitiesJSONL: %v", err)
	}
	checkGolden(t, "sports-facilities.jsonl", buf.String())
}

// TestGoldenSportsAccountText pins the readable render of the account row.
func TestGoldenSportsAccountText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsAccountText(&buf, sampleSportsAccount()); err != nil {
		t.Fatalf("renderSportsAccountText: %v", err)
	}
	checkGolden(t, "sports-account.txt", buf.String())
}

// TestGoldenSportsAccountJSON pins the §6.1 envelope of the account row.
func TestGoldenSportsAccountJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsAccountEnvelope(&buf, sampleSportsAccount()); err != nil {
		t.Fatalf("renderSportsAccountEnvelope: %v", err)
	}
	checkGolden(t, "sports-account.json", buf.String())
}

// TestGoldenSportsAccountJSONL pins the JSONL contract of the account row.
func TestGoldenSportsAccountJSONL(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSportsAccountJSONL(&buf, sampleSportsAccount()); err != nil {
		t.Fatalf("renderSportsAccountJSONL: %v", err)
	}
	checkGolden(t, "sports-account.jsonl", buf.String())
}

// TestSportsFacilitiesValidatesAgainstItsSchema: every rendered data item
// validates against schemas/sports-facilities.json (P-09), completed with
// only what the source publishes (DEP-03 S7).
func TestSportsFacilitiesValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-facilities", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsFacilitiesEnvelope(&buf, sampleSportsFacilities()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

// TestSportsAccountValidatesAgainstItsSchema: the account item validates
// against schemas/sports-account.json.
func TestSportsAccountValidatesAgainstItsSchema(t *testing.T) {
	validateItemsAgainstSchema(t, "sports-account", func() ([]json.RawMessage, error) {
		var buf bytes.Buffer
		if err := renderSportsAccountEnvelope(&buf, sampleSportsAccount()); err != nil {
			return nil, err
		}
		return envelopeItems(buf.Bytes())
	})
}

// validateItemsAgainstSchema compiles schemas/<name>.json and validates
// every data item of the envelope the builder produces.
func validateItemsAgainstSchema(t *testing.T, name string, build func() ([]json.RawMessage, error)) {
	t.Helper()
	schemaFile, err := os.ReadFile(filepath.Join("..", "..", "schemas", name+".json"))
	if err != nil {
		t.Fatalf("reading schemas/%s.json: %v", name, err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaFile))
	if err != nil {
		t.Fatalf("parsing schemas/%s.json: %v", name, err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	compiler.AddResource("schemas/"+name+".json", doc)
	sch, err := compiler.Compile("schemas/" + name + ".json")
	if err != nil {
		t.Fatalf("compiling schemas/%s.json: %v", name, err)
	}
	items, err := build()
	if err != nil {
		t.Fatalf("building the envelope: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("the envelope carries no items to validate")
	}
	for i, raw := range items {
		item, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("parsing data item %d: %v", i, err)
		}
		if err := sch.Validate(item); err != nil {
			t.Errorf("data item %d does not validate against schemas/%s.json: %v", i, name, err)
		}
	}
}

// envelopeItems decodes the data array of a rendered envelope.
func envelopeItems(raw []byte) ([]json.RawMessage, error) {
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	return envelope.Data, nil
}

func latPtr(v float64) *float64 { return &v }

func strPtrOf(s string) *string { return &s }

func rangesPtr(vs ...string) *[]string {
	r := make([]string, 0, len(vs))
	r = append(r, vs...)
	return &r
}
