package pmva

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aam9063/alicante-cli/internal/httpx"
)

// censoFixture reads one committed capture of testdata/censo, the five
// sheets read at origin on 2026-12-14 (README.md of the directory).
func censoFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../testdata/censo/" + name)
	if err != nil {
		t.Fatalf("reading the capture %s: %v", name, err)
	}
	return data
}

// TestCensusProcedureTableMatchesTheCaptures pins the table of the five
// census sheets against the captures of testdata/censo: every kind parses,
// and the shape flags of the table are the shape the captures document
// (alta, baja-persona and baja-unidad publish bases and documentation;
// modificación publishes documentation; the renovation publishes neither,
// but it publishes the two-year validity rule).
func TestCensusProcedureTableMatchesTheCaptures(t *testing.T) {
	captures := map[CensusKind]string{
		CensusAlta:         "inscripcion.html",
		CensusRenovacion:   "renovacion.html",
		CensusModificacion: "modificacion.html",
		CensusBajaPersona:  "baja-persona.html",
		CensusBajaUnidad:   "baja-unidad.html",
	}
	if len(captures) != len(censusProcedureDefs) {
		t.Fatalf("the table answers %d sheets, want the five of the capture", len(censusProcedureDefs))
	}
	for _, def := range censusProcedureDefs {
		name, ok := captures[def.Kind]
		if !ok {
			t.Fatalf("the kind %q has no capture in the test", def.Kind)
		}
		procedure, err := parseCensusProcedure(censoFixture(t, name), def)
		if err != nil {
			t.Fatalf("%s: parseCensusProcedure: %v", def.Kind, err)
		}
		if procedure.Kind != def.Kind {
			t.Errorf("%s: kind = %q", def.Kind, procedure.Kind)
		}
		if procedure.Title == "" {
			t.Errorf("%s: the sheet carries no title", def.Kind)
		}
		if len(procedure.Object) == 0 {
			t.Errorf("%s: the sheet answers no object", def.Kind)
		}
		if len(procedure.Observations) == 0 {
			t.Errorf("%s: the sheet answers no observations", def.Kind)
		}
		if len(procedure.Models) == 0 {
			t.Errorf("%s: the sheet answers no models", def.Kind)
		}
		if !procedure.IdentificationRequired {
			t.Errorf("%s: the presentation block links an identification tramitador and the sheet does not report it", def.Kind)
		}
		if procedure.PublishedAt == "" {
			t.Errorf("%s: the sheet carries no published stamp", def.Kind)
		}
		if got, want := (procedure.Bases != nil), def.WantsBases; got != want {
			t.Errorf("%s: bases published = %v, want %v (the shape the capture documents)", def.Kind, got, want)
		}
		if got, want := (len(procedure.Documentation) > 0), def.WantsDocumentation; got != want {
			t.Errorf("%s: documentation published = %v, want %v (the shape the capture documents)", def.Kind, got, want)
		}
		// The identification tramitador is a shape requirement (JD-A-006):
		// the capture documents the link in field-tramite-enlace, so the
		// flag of the table must hold for the capture, not just today.
		if got, want := procedure.IdentificationRequired, def.WantsIdentification; got != want {
			t.Errorf("%s: identification reported = %v, want the shape flag %v (the capture documents the tramitador link)", def.Kind, got, want)
		}
	}
}

// TestCensusProcedurePublishedContent pins what the five sheets publish,
// verbatim: the renewal rule of the renovation sheet (the sentence the
// reminder arithmetic is over), a published line of the alta object, the
// models of the alta, the bases link and the documentation items.
func TestCensusProcedurePublishedContent(t *testing.T) {
	alta, err := parseCensusProcedure(censoFixture(t, "inscripcion.html"), censusProcedureDefs[0])
	if err != nil {
		t.Fatalf("alta: parseCensusProcedure: %v", err)
	}
	if want := "La Solicitud de Inscripción en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante."; !contains(alta.Object, want) {
		t.Errorf("the alta object lost the published line %q", want)
	}
	if want := "Las inscripciones tendrán un periodo de vigencia de dos años a contar desde la fecha de alta de la inscripción, se podrá solicitar renovación de la inscripción dentro del plazo de vigencia. La no renovación, supondrá la baja de oficio del Censo."; !contains(alta.Observations, want) {
		t.Errorf("the alta observations lost the published two-year line %q", want)
	}
	if alta.ValidityRule == "" {
		t.Error("the alta publishes a two-year line and the parse did not pick it")
	}
	if len(alta.Models) < 2 {
		t.Errorf("the alta answers %d models, want the published PDF models", len(alta.Models))
	}
	if alta.Bases == nil || alta.Bases.URL != BasesURL {
		t.Errorf("the alta bases = %+v, want the published bases PDF", alta.Bases)
	}
	if len(alta.Documentation) == 0 {
		t.Error("the alta answers no documentation")
	}
	if !alta.WithCertificate {
		t.Error("the alta marks the electronic presentation with certificate and the parse did not report it")
	}

	renovacion, err := parseCensusProcedure(censoFixture(t, "renovacion.html"), censusProcedureDefs[1])
	if err != nil {
		t.Fatalf("renovacion: parseCensusProcedure: %v", err)
	}
	wantRule := "Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo."
	if renovacion.ValidityRule != wantRule {
		t.Errorf("the renovation rule = %q, want the published sentence verbatim", renovacion.ValidityRule)
	}
	if renovacion.Bases != nil {
		t.Errorf("the renovation publishes no bases and the parse carried %+v", renovacion.Bases)
	}
	if len(renovacion.Documentation) != 0 {
		t.Errorf("the renovation publishes no documentation and the parse carried %d items", len(renovacion.Documentation))
	}
	if got, want := len(renovacion.Models), 2; got != want {
		t.Errorf("the renovation answers %d models, want %d", got, want)
	}

	bajaUnidad, err := parseCensusProcedure(censoFixture(t, "baja-unidad.html"), censusProcedureDefs[4])
	if err != nil {
		t.Fatalf("baja-unidad: parseCensusProcedure: %v", err)
	}
	if want := "La baja de la unidad convivencial del censo requerirá del consentimiento expreso de todos los miembros mayores de 14 años."; !contains(bajaUnidad.Observations, want) {
		t.Errorf("the baja de unidad lost the published observation %q", want)
	}
	if len(bajaUnidad.Place) != 0 {
		t.Errorf("the captures carry the presentation place empty and the parse carried %d lines", len(bajaUnidad.Place))
	}
}

// censoFixtureServer serves the five committed census captures the way
// the portal serves them; the host is 127.0.0.1, the only host a test may
// touch (ARRANQUE §10). The counter tells how many requests the fetch
// made, so a call to the tramitador the sheets link would show.
func censoFixtureServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var hits atomic.Int64
	mux := http.NewServeMux()
	for _, def := range censusProcedureDefs {
		name := map[CensusKind]string{
			CensusAlta:         "inscripcion.html",
			CensusRenovacion:   "renovacion.html",
			CensusModificacion: "modificacion.html",
			CensusBajaPersona:  "baja-persona.html",
			CensusBajaUnidad:   "baja-unidad.html",
		}[def.Kind]
		body, err := os.ReadFile("../../../testdata/censo/" + name)
		if err != nil {
			t.Fatalf("reading the capture %s: %v", name, err)
		}
		mux.HandleFunc(def.Path, func(w http.ResponseWriter, _ *http.Request) {
			hits.Add(1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &hits
}

// TestClientFetchCensusProcedures: the client fetches the five census
// sheets over HTTP (loopback) and hands them to the parser, in the
// lifecycle order of the table. One request per sheet and none to the
// tramitador the sheets link: the program never calls it.
func TestClientFetchCensusProcedures(t *testing.T) {
	srv, hits := censoFixtureServer(t)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	procedures, err := client.FetchCensusProcedures(t.Context(), Query{})
	if err != nil {
		t.Fatalf("FetchCensusProcedures: %v", err)
	}
	if got, want := len(procedures), 5; got != want {
		t.Fatalf("the fetch answered %d procedures, want %d", got, want)
	}
	if got, want := hits.Load(), int64(len(censusProcedureDefs)); got != want {
		t.Errorf("the fetch made %d requests, want one per sheet (%d) and none to the tramitador", got, want)
	}
	for i, def := range censusProcedureDefs {
		if procedures[i].Kind != def.Kind {
			t.Errorf("procedure %d kind = %q, want %q", i, procedures[i].Kind, def.Kind)
		}
		if procedures[i].RetrievedAt.IsZero() {
			t.Errorf("procedure %s: RetrievedAt is zero", def.Kind)
		}
		if procedures[i].PublishedAt == "" {
			t.Errorf("procedure %s: no published stamp", def.Kind)
		}
	}
}

// TestClientFetchCensusProceduresLostSheetIsChanged: one sheet that lost
// its shape stops the whole answer with the typed changed-web error,
// never a shorter list of procedures (P-04).
func TestClientFetchCensusProceduresLostSheetIsChanged(t *testing.T) {
	renovacion, err := os.ReadFile("../../../testdata/censo/renovacion.html")
	if err != nil {
		t.Fatalf("reading the capture: %v", err)
	}
	broken := []byte(strings.Replace(string(renovacion), "node-type-tramites", "node-type-otro", 1))
	mux := http.NewServeMux()
	for _, def := range censusProcedureDefs {
		body := broken
		if def.Kind != CensusRenovacion {
			name := map[CensusKind]string{
				CensusAlta:         "inscripcion.html",
				CensusModificacion: "modificacion.html",
				CensusBajaPersona:  "baja-persona.html",
				CensusBajaUnidad:   "baja-unidad.html",
			}[def.Kind]
			body, err = os.ReadFile("../../../testdata/censo/" + name)
			if err != nil {
				t.Fatalf("reading the capture %s: %v", name, err)
			}
		}
		mux.HandleFunc(def.Path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(body)
		})
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	client := NewWithClient(srv.URL, httpx.New(httpx.Options{TestMode: true, Cache: httpx.NewCache(nil)}))
	if _, err := client.FetchCensusProcedures(t.Context(), Query{}); err == nil {
		t.Fatal("a lost renovation sheet answered anyway")
	}
}

// TestCensusProcedureURLs pins the canonical URLs of the five sheets: the
// slugs the portal publishes (two of them truncated as published; a
// guessed longer slug is a 403, not this URL).
func TestCensusProcedureURLs(t *testing.T) {
	want := map[CensusKind]string{
		CensusAlta:         "https://www.alicante.es" + CensusPath,
		CensusRenovacion:   "https://www.alicante.es" + RenovacionPath,
		CensusModificacion: "https://www.alicante.es" + ModificacionPath,
		CensusBajaPersona:  "https://www.alicante.es" + BajaPersonaPath,
		CensusBajaUnidad:   "https://www.alicante.es" + BajaUnidadPath,
	}
	for kind, url := range want {
		if got := CensusProcedureURL(kind); got != url {
			t.Errorf("URL of %s = %q, want %q", kind, got, url)
		}
	}
}

// TestCensusProceduresCarryThePublishedTramitadorURL pins that the exact
// href each ficha publishes in its field-tramite-enlace link travels on
// the parsed procedure: the published URL is data for the person to
// identify with certificate or Cl@ve and continue on their own, and the
// program never calls it.
func TestCensusProceduresCarryThePublishedTramitadorURL(t *testing.T) {
	want := map[CensusKind]string{
		CensusAlta:         "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true",
		CensusRenovacion:   "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV14&useClave=true",
		CensusModificacion: "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV03&useClave=true",
		CensusBajaPersona:  "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV04&useClave=true",
		CensusBajaUnidad:   "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV05&useClave=true",
	}
	var procedures []CensusProcedure
	for _, def := range censusProcedureDefs {
		procedure, err := parseCensusProcedure(censoFixture(t, map[CensusKind]string{
			CensusAlta:         "inscripcion.html",
			CensusRenovacion:   "renovacion.html",
			CensusModificacion: "modificacion.html",
			CensusBajaPersona:  "baja-persona.html",
			CensusBajaUnidad:   "baja-unidad.html",
		}[def.Kind]), def)
		if err != nil {
			t.Fatalf("%s: parseCensusProcedure: %v", def.Kind, err)
		}
		if procedure.TramitadorURL != want[def.Kind] {
			t.Errorf("%s: TramitadorURL = %q, want the published href %q", def.Kind, procedure.TramitadorURL, want[def.Kind])
		}
		procedures = append(procedures, procedure)
	}
	dump := censusProcedureStringDump(procedures)
	for kind, url := range want {
		if !strings.Contains(dump, url) {
			t.Errorf("the parsed %s sheet does not carry the published tramitador href %q", kind, url)
		}
	}
}

// TestCensusProceduresChanged pins the shape guards: a sheet that loses
// the title, the description, the observations apartado, the models, the
// enlace field, a field its capture documents (bases on the alta,
// documentation on the modificación) or the two-year rule on the
// renovation stops with source_changed, never with a shorter sheet (P-04).
func TestCensusProceduresChanged(t *testing.T) {
	alta := string(censoFixture(t, "inscripcion.html"))
	modificacion := string(censoFixture(t, "modificacion.html"))
	renovacion := string(censoFixture(t, "renovacion.html"))
	cases := []struct {
		name string
		body string
		def  censusProcedureDef
		lose string
		gain string
	}{
		{"alta loses its bases field", alta, censusProcedureDefs[0], "field-tramite-bases", "field-tramite-otro"},
		{"alta loses its models field", alta, censusProcedureDefs[0], "field-tramite-modelo", "field-tramite-otro"},
		{"alta loses its enlace field", alta, censusProcedureDefs[0], "field-tramite-enlace", "field-tramite-otro"},
		// The tramitador moving out of the enlace field (the field stays,
		// the link is gone) silently flips IdentificationRequired to
		// false: with the shape flag that is a changed web (JD-A-006).
		// The whole tramitador URL goes — the regex pins both markers of
		// the tramitador (TramitadorExt and useClave).
		{"alta loses its identification tramitador inside the enlace field", alta, censusProcedureDefs[0], "TramitadorExt.jsp?idioma=es&amp;texpcod=PV02&amp;useClave=true", "otro-portal.ejemplo/otro.jsp"},
		// The field stays and the anchor goes: the tramitador href is gone,
		// so the sheet has no direct link to hand the person.
		{"alta loses the tramitador anchor of the enlace field", alta, censusProcedureDefs[0], `<a href="https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&amp;texpcod=PV02&amp;useClave=true">Acceso al trámite</a>`, "Acceso al trámite"},
		{"modificacion loses its documentation field", modificacion, censusProcedureDefs[2], "field-tramite-documentacion", "field-tramite-otro"},
		{"renovacion loses its two-year rule", renovacion, censusProcedureDefs[1], "durante un plazo de dos años", "durante el plazo que la ficha diga"},
	}
	for _, tc := range cases {
		body := strings.Replace(tc.body, tc.lose, tc.gain, 1)
		if _, err := parseCensusProcedure([]byte(body), tc.def); err == nil {
			t.Errorf("%s: the sheet parsed anyway", tc.name)
		}
	}
	// A sheet that loses the observations apartado is a changed web, and a
	// foreign content type too.
	if _, err := parseCensusProcedure([]byte(strings.Replace(alta, ">Observaciones:<", ">Otras notas:<", 1)), censusProcedureDefs[0]); err == nil {
		t.Error("a sheet without its observations apartado parsed anyway")
	}
	if _, err := parseCensusProcedure([]byte("esto no es una ficha"), censusProcedureDefs[0]); err == nil {
		t.Error("a foreign body parsed anyway")
	}
}

// TestCensusProceduresTolerateNewFields: a sheet that GAINS a field the
// capture does not document is not a shorter answer: the parse reads it
// and keeps serving what it always served (the strict guard is for
// losses, the capture documents).
func TestCensusProceduresTolerateNewFields(t *testing.T) {
	renovacion := string(censoFixture(t, "renovacion.html"))
	// A brand-new field the capture does not document, injected where the
	// parser walks the fields.
	newField := `<div class="field field-name-field-tramite-nuevo"><div class="field-item even">contenido nuevo</div></div>`
	body := strings.Replace(renovacion, `<div class="field field-name-field-tramite-modelo`, newField+`<div class="field field-name-field-tramite-modelo`, 1)
	procedure, err := parseCensusProcedure([]byte(body), censusProcedureDefs[1])
	if err != nil {
		t.Fatalf("a sheet that gained a field must still parse: %v", err)
	}
	if procedure.ValidityRule == "" {
		t.Error("the renovation lost its two-year rule in the tolerance parse")
	}
	if len(procedure.Models) != 2 {
		t.Errorf("the renovation kept %d models in the tolerance parse, want 2", len(procedure.Models))
	}
}
