package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
	"github.com/aam9063/alicante-cli/internal/source/promociones"
)

// housingGoldenTime is the fetch moment the housing answers pin, so they
// never depend on the clock (P-08).
var housingGoldenTime = time.Date(2026, 12, 14, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// stubHousingSource serves hand-built pmva structs, the way the real
// client answers: the tests pin the composition and the citation, not the
// parser (the parser and the client have their own tests over the
// committed captures).
type stubHousingSource struct {
	page  pmva.ProgrammesPage
	bases pmva.Bases
	err   error
	// pageErr and basesErr fail one fetch each, for the tests that pin
	// what one lost document does to the answer; err fails both.
	pageErr  error
	basesErr error
	// census and censusErr serve the five census procedures; censusQueries
	// records the queries the use case made.
	census        []pmva.CensusProcedure
	censusErr     error
	censusQueries []pmva.Query
	// bonoNews, bonoBases and their errors serve the two fetches of the
	// Bono call (VIV-04); bonoBasesErr carries the typed sentinel of the
	// bases this machine cannot read (L5).
	bonoNews     pmva.BonoNews
	bonoNewsErr  error
	bonoBases    *pmva.BonoBases
	bonoBasesErr error
}

func (f *stubHousingSource) FetchProgrammes(context.Context, pmva.Query) (pmva.ProgrammesPage, error) {
	if f.pageErr != nil {
		return pmva.ProgrammesPage{}, f.pageErr
	}
	if f.err != nil {
		return pmva.ProgrammesPage{}, f.err
	}
	return f.page, nil
}

func (f *stubHousingSource) FetchBases(context.Context, pmva.Query) (pmva.Bases, error) {
	if f.basesErr != nil {
		return pmva.Bases{}, f.basesErr
	}
	if f.err != nil {
		return pmva.Bases{}, f.err
	}
	return f.bases, nil
}

// FetchCensusProcedures records every census fetch the stub receives, so
// the tests pin what the use case asks the source for (and that it asks it
// for nothing that carries the inscription date of the person).
func (f *stubHousingSource) FetchCensusProcedures(_ context.Context, q pmva.Query) ([]pmva.CensusProcedure, error) {
	f.censusQueries = append(f.censusQueries, q)
	if f.err != nil {
		return nil, f.err
	}
	if f.censusErr != nil {
		return nil, f.censusErr
	}
	return f.census, nil
}

// FetchBonoNews serves the parsed news of the Bono call (VIV-04).
func (f *stubHousingSource) FetchBonoNews(context.Context, pmva.Query) (pmva.BonoNews, error) {
	if f.err != nil {
		return pmva.BonoNews{}, f.err
	}
	if f.bonoNewsErr != nil {
		return pmva.BonoNews{}, f.bonoNewsErr
	}
	return f.bonoNews, nil
}

// FetchBonoBases serves the parsed bases of the Bono call; a nil pointer
// with no error answers the typed sentinel of the bases this machine
// cannot read (L5).
func (f *stubHousingSource) FetchBonoBases(context.Context, pmva.Query) (pmva.BonoBases, error) {
	if f.err != nil {
		return pmva.BonoBases{}, f.err
	}
	if f.bonoBasesErr != nil {
		return pmva.BonoBases{}, f.bonoBasesErr
	}
	if f.bonoBases == nil {
		return pmva.BonoBases{}, pmva.ErrBonoBasesUnreadableHere
	}
	return *f.bonoBases, nil
}

// housingPageStub is the programmes page of the capture, with the lines
// the tests pin, byte for byte (P-04).
func housingPageStub(t *testing.T) pmva.ProgrammesPage {
	t.Helper()
	return pmva.ProgrammesPage{
		Programmes: []pmva.Programme{
			{
				ID:   "programa-municipal-de-arrendamiento-general",
				Name: "Programa Municipal de Arrendamiento General",
				Lines: []string{
					"Este programa está dirigido a cubrir la necesidad de alojamiento de la ciudadanía en general.",
					"Los ingresos de la unidad convivencial, que se encuentren en el Barrio de San Blas, deben tener ingresos inferiores o iguales a 2,5 veces IPREM.",
					"Acreditar la disposición actual de una fuente de ingresos regular, estable y suficiente para hacer frente a los pagos de alquiler.",
				},
			},
			{
				ID:   "programa-municipal-de-arrendamiento-intergeneracional",
				Name: "Programa Municipal de Arrendamiento Intergeneracional",
				Lines: []string{
					"Mayores de 65 años",
					"La unidad conviviencial debe estar compuesta por una o dos personas, que mantengan una unión estable de pareja o matrimonio que hayan cumplido los 65 años.",
				},
			},
			{
				ID:   "programa-municipal-de-emancipacion-para-jovenes-casco-antiguo",
				Name: "Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)",
				Lines: []string{
					"La unidad de convivencia debe estar compuesta por una o dos personas, que mantengan una unión estable de pareja o matrimonio, cuya edad sea mayor de 18 y menor de 36 años a la fecha de presentación de la inscripción.",
					"Respecto a los ingresos de la unidad de convivencial:",
					"Ingresos inferiores o iguales a 2,5 veces IPREM.",
				},
			},
		},
		Presentation: pmva.Presentation{
			Electronic: []pmva.DocumentLink{
				{
					Label: "Solicitud inscripción",
					URL:   "https://www.alicante.es/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal",
				},
			},
			InPerson: []string{
				"Para realizar el trámite de forma presencial en las Oficinas de Atención Ciudadana (OAC) se debe solicitar cita previa: citaprevia.alicante.es.",
			},
		},
		PublishedAt: "2026-09-24T10:00:17+02:00",
		RetrievedAt: housingGoldenTime,
	}
}

// housingBasesStub is the part of the bases the answer cites: the clauses
// the capture documents (SPIKE-14), with the published lines the tests
// pin, byte for byte.
func housingBasesStub(t *testing.T) pmva.Bases {
	t.Helper()
	nine := "Serán requisitos comunes para inscribirse en el censo de demandantes:\n" +
		"1. En todo caso será requisito necesario estar inscritas en el Registro de Demanda de Vivienda de la Comunitat Valenciana.\n" +
		"2. Contar con el empadronamiento como residente en la ciudad de Alicante, al menos los dos años anteriores a la fecha de inscripción.\n" +
		"3. Que tenga necesidad de vivienda de conformidad con la cláusula decimosegunda.\n" +
		"4. Que el cómputo de los ingresos de la unidad de convivencia no exceda de lo regulado en los requisitos específicos y de conformidad con la cláusula decimotercera.\n" +
		"5. Destinar la vivienda a residencia habitual y permanente de la unidad de convivencia adjudicataria.\n" +
		"Serán requisitos específicos para inscribirse en el censo de demandantes para cada uno de los Programas Municipales de Arrendamiento, los siguientes:\n" +
		"A. Programa Municipal de Arrendamiento General.\n" +
		"Respecto a los ingresos de las unidades convivenciales:\n" +
		"1. Los ingresos de las unidades convivenciales que pudieran optar a las viviendas que se encuentran en el Barrio de San Blas deben tener ingresos inferiores o iguales a 2,5 veces IPREM.\n" +
		"2. Acreditar la disposición actual de una fuente de ingresos regular, estable y suficiente para hacer frente a los pagos de alquiler.\n" +
		"B. Programa Municipal de Arrendamiento Intergeneracional.\n" +
		"1. La unidad convivencial debe estar compuesta por una o dos personas, que mantengan una unión estable de pareja o matrimonio que hayan cumplido los 65 años.\n" +
		"C. Programa Municipal de Emancipación para Jóvenes.\n" +
		"1. La unidad convivencial debe estar compuesta por una o dos personas, cuya edad esté comprendida entre los 18 y 35 años a la fecha de presentación de la inscripción."
	return pmva.Bases{
		Clauses: []pmva.Clause{
			{Number: "8", Heading: "Censo de demandantes de viviendas públicas municipales", Text: "1. Para optar al sistema público de viviendas municipales será requisito de las personas o unidades convivenciales, estar inscritas en el Registro de Demanda de Vivienda de la Comunitat Valenciana y en el Censo de Demandantes de vivienda del Patronato Municipal de la Vivienda de Alicante."},
			{Number: "9", Heading: "Condiciones de acceso al censo de demandantes de vivienda comunes y específicas a los Programas Municipales de Arrendamiento", Text: nine},
			{Number: "12", Heading: "Necesidad de vivienda", Text: "Se entenderá que existe necesidad de vivienda cuando ninguna de las personas integrantes de la unidad de convivencia sea titular de un derecho, personal o real, en pleno dominio o usufructo, u otros derechos de uso, posesión o disfrute de una vivienda."},
			{Number: "13", Heading: "Límite de ingresos de la unidad de convivencia", Text: "Las unidades de convivencia podrán inscribirse en el Censo de Demandantes de Viviendas Públicas Municipales cuando el cómputo de los ingresos no exceda de 3.5 veces el IPREM, referido a 12 pagas para promociones de régimen general, a 2.5 veces el IPREM, referido a 12 pagas para promociones de régimen especial y a 1.5 veces IPREM, referido a 12 pagas para las promociones de vivienda pública extendida."},
			{Number: "19", Heading: "Modificación y actualización de datos", Text: "1. La unidad de convivencia comunicará mediante declaración responsable en el plazo de un mes, cualquier modificación de los datos consignados y mantendrá actualizada la información que figura en el Censo de Demandantes de Viviendas Municipales."},
			{Number: "20", Heading: "Vigencia y renovación de la inscripción", Text: "1. La inscripción en el Censo de Demandantes tendrá un plazo de vigencia de dos años a contar desde la fecha de alta inscripción."},
		},
		Pages:       70,
		Quality:     "ok",
		Engine:      "test",
		RetrievedAt: housingGoldenTime,
	}
}

// stubHousingApp builds an app over the stub source, with a fixed clock.
func stubHousingApp(t *testing.T) (*App, *stubHousingSource) {
	t.Helper()
	fake := &stubHousingSource{page: housingPageStub(t), bases: housingBasesStub(t)}
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }), WithHousingSource(fake))
	return a, fake
}

// housingFixtureServer serves the committed HTML captures the way the
// portal serves them; the host is 127.0.0.1, the only host a test may
// touch (ARRANQUE §10). The end-to-end test of the listing runs the real
// pmva client over this server: the listing is HTML, so it is
// engine-independent and runs on every machine.
func housingFixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	read := func(dir, name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", dir, name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return body
	}
	// The alta sheet lives once: testdata/censo/inscripcion.html is the
	// capture VIV-02 unified with the copy VIV-01 used to keep in
	// testdata/vivienda (JD-A-004); every fixture reads one file.
	programmes := read("vivienda", "alquiler-viviendas-sociales.html")
	census := read("censo", "inscripcion.html")
	mux := http.NewServeMux()
	mux.HandleFunc("/es/contenidos/alquiler-viviendas-sociales", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(programmes)
	})
	mux.HandleFunc(pmva.CensusPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(census)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// TestHousingProgramsEndToEnd: the listing runs the real pmva client over
// the loopback fixture server and answers the published programmes (the
// HTML capture, engine-independent).
func TestHousingProgramsEndToEnd(t *testing.T) {
	client := pmva.NewClient(housingFixtureServer(t).URL, "test")
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }), WithHousingSource(client))
	res, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{})
	if err != nil {
		t.Fatalf("HousingPrograms: %v", err)
	}
	if got, want := len(res.Programs), 3; got != want {
		t.Fatalf("the listing answers %d programmes, want %d", got, want)
	}
	if got, want := res.Programs[0].Name, "Programa Municipal de Arrendamiento General"; got != want {
		t.Errorf("first programme = %q, want %q", got, want)
	}
	if res.Meta.Source != "SRC-PMVA" || res.Meta.SourceURL != pmva.ProgrammesURL {
		t.Errorf("meta source = %q / %q, want SRC-PMVA and the published page", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.PublishedAt == nil {
		t.Error("the page publishes its stamp: meta.published_at must carry it")
	}
}

// TestHousingProgramsListsThePublishedProgrammes pins the listing over the
// stub: the programmes of the capture, in page order, with their published
// requirements verbatim and the published channels to register.
func TestHousingProgramsListsThePublishedProgrammes(t *testing.T) {
	a, _ := stubHousingApp(t)
	res, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{})
	if err != nil {
		t.Fatalf("HousingPrograms: %v", err)
	}
	if got, want := len(res.Programs), 3; got != want {
		t.Fatalf("the listing answers %d programmes, want %d", got, want)
	}
	if got, want := res.Programs[0].Name, "Programa Municipal de Arrendamiento General"; got != want {
		t.Errorf("first programme = %q, want %q", got, want)
	}
	if got, want := res.Programs[0].Owner, "PMVA"; got != want {
		t.Errorf("owner = %q, want %q", got, want)
	}
	if got, want := res.Programs[0].Source, "SRC-PMVA"; got != want {
		t.Errorf("source = %q, want %q", got, want)
	}
	first := res.Programs[0].Requirements[0]
	if first.Citation.Origin != "pagina_programas" {
		t.Errorf("requirement origin = %q, want pagina_programas", first.Citation.Origin)
	}
	if first.Citation.URL != pmva.ProgrammesURL {
		t.Errorf("requirement URL = %q, want the published page", first.Citation.URL)
	}
	if got, want := first.Lines[0], "Este programa está dirigido a cubrir la necesidad de alojamiento de la ciudadanía en general."; got != want {
		t.Errorf("first requirement line = %q, want the published line verbatim", got)
	}
	reg := res.Programs[0].HowToRegister
	if len(reg.Electronic) == 0 || len(reg.InPerson) == 0 {
		t.Error("the how-to-register handoff lost its published channels")
	}
}

// TestHousingRequirementsCitesClauseByClause pins the cited answer: the
// page lines and the bases clauses of the programme, each with its
// citation (the clause number for the bases, the published line for the
// page), plus the source, the date and the URL.
func TestHousingRequirementsCitesClauseByClause(t *testing.T) {
	a, _ := stubHousingApp(t)
	res, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "emancipacion"})
	if err != nil {
		t.Fatalf("HousingRequirements: %v", err)
	}
	if got, want := res.Answer.Programme, "Programa Municipal de Emancipación para Jóvenes (Casco Antiguo)"; got != want {
		t.Errorf("programme = %q, want %q", got, want)
	}
	if got, want := res.Answer.SourceURL, pmva.BasesURL; got != want {
		t.Errorf("source_url = %q, want %q (the published bases)", got, want)
	}
	var page, common, specific bool
	for _, group := range res.Answer.Requirements {
		switch {
		case group.Citation.Origin == "pagina_programas" && strings.Contains(group.Citation.Citation, "Emancipación para Jóvenes"):
			page = true
		case group.Citation.Origin == "bases_generales" && strings.Contains(group.Citation.Citation, "cláusula 9ª") && strings.Contains(group.Citation.Citation, "requisitos comunes"):
			common = true
		case group.Citation.Origin == "bases_generales" && strings.Contains(group.Citation.Citation, "apartado C"):
			specific = true
		}
	}
	if !page || !common || !specific {
		t.Fatalf("the answer lost one of its cited groups: page=%v common=%v specific=%v", page, common, specific)
	}
	// The bases clauses are cited clause by clause: the clauses the
	// capture documents (SPIKE-14).
	for _, clause := range []string{"8ª", "9ª", "12ª", "13ª", "19ª", "20ª"} {
		found := false
		for _, group := range res.Answer.Requirements {
			if strings.Contains(group.Citation.Citation, "cláusula "+clause) {
				found = true
			}
		}
		if !found {
			t.Errorf("the answer never cites clause %s", clause)
		}
	}
	if res.Meta.Source != "SRC-PMVA" {
		t.Errorf("meta source = %q, want SRC-PMVA", res.Meta.Source)
	}
}

// TestHousingNeverConcludesEligibility pins the hard rule of ARRANQUE
// §5.1 (S2, S3, S4): no output of either use case says «cumples», «no
// cumples», «tienes derecho» or any equivalent, and the notice names who
// decides the eligibility.
func TestHousingNeverConcludesEligibility(t *testing.T) {
	a, _ := stubHousingApp(t)
	programs, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{})
	if err != nil {
		t.Fatalf("HousingPrograms: %v", err)
	}
	requirements, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "general"})
	if err != nil {
		t.Fatalf("HousingRequirements: %v", err)
	}
	banned := []string{"cumples", "no cumples", "tienes derecho", "puedes optar", "te corresponde"}
	for name, item := range map[string]any{"programs": programs, "requirements": requirements} {
		raw, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("%s: marshal: %v", name, err)
		}
		text := strings.ToLower(string(raw))
		for _, phrase := range banned {
			if strings.Contains(text, phrase) {
				t.Errorf("%s: the answer asserts eligibility: it carries %q", name, phrase)
			}
		}
	}
	for _, res := range []struct {
		name string
		meta output.Meta
	}{
		{"programs", programs.Meta},
		{"requirements", requirements.Meta},
	} {
		if res.meta.Notice == nil {
			t.Fatalf("%s: the answer carries no notice", res.name)
		}
		notice := strings.ToLower(*res.meta.Notice)
		for _, phrase := range banned {
			if strings.Contains(notice, phrase) {
				t.Errorf("%s: the notice asserts eligibility: it carries %q", res.name, phrase)
			}
		}
		if !strings.Contains(notice, "patronato") && !strings.Contains(notice, "generalitat") {
			t.Errorf("%s: the notice does not name who decides the eligibility", res.name)
		}
	}
}

// TestHousingAsksAndStoresNoPersonalData pins the hard rule (S3): the
// queries and the answers carry no field for income, household unit or
// the person's situation — the command neither asks for nor stores them.
func TestHousingAsksAndStoresNoPersonalData(t *testing.T) {
	banned := []string{"ingreso", "income", "unidad", "household", "situacion", "situation", "renta", "salario"}
	types := []reflect.Type{
		reflect.TypeOf(HousingProgramsQuery{}),
		reflect.TypeOf(HousingRequirementsQuery{}),
		reflect.TypeOf(HousingProgram{}),
		reflect.TypeOf(HousingRequirementGroup{}),
		reflect.TypeOf(HousingRegistration{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := strings.ToLower(field.Tag.Get("json"))
			for _, phrase := range banned {
				if strings.Contains(strings.ToLower(field.Name), phrase) || strings.Contains(tag, phrase) {
					t.Errorf("%s.%s carries a personal-data field or key (%s)", typ.Name(), field.Name, phrase)
				}
			}
		}
	}
}

// TestHousingRequirementsUnknownProgrammeIsHonest: a programme the page
// does not publish is answered honestly (no guessing), with the
// published names in the message (S2).
func TestHousingRequirementsUnknownProgrammeIsHonest(t *testing.T) {
	a, _ := stubHousingApp(t)
	_, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "universitario"})
	if err == nil {
		t.Fatal("an unknown programme answered anyway")
	}
	e, ok := err.(*errs.Error)
	if !ok || e.Type != errs.TypeNotFound {
		t.Fatalf("error = %v, want not_found", err)
	}
	for _, name := range []string{"Arrendamiento General", "Intergeneracional", "Emancipación"} {
		if !strings.Contains(e.Message, name) {
			t.Errorf("the message does not name the published programme %q: %s", name, e.Message)
		}
	}
}

// TestHousingRequirementsAmbiguousProgramme: a query that matches several
// published programmes is a usage error that names the candidates, never
// a silent pick.
func TestHousingRequirementsAmbiguousProgramme(t *testing.T) {
	a, _ := stubHousingApp(t)
	_, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "programa municipal"})
	if err == nil {
		t.Fatal("an ambiguous programme answered anyway")
	}
	if e, ok := err.(*errs.Error); !ok || e.Type != errs.TypeUsage {
		t.Fatalf("error = %v, want usage", err)
	}
	if _, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{}); err == nil {
		t.Error("a missing programme name answered anyway")
	}
}

// TestHousingNoticeNamesWhatTheSourceDoesNotPublish: what the source does
// not publish goes to meta.notice (S2, L4), never guessed in.
func TestHousingNoticeNamesWhatTheSourceDoesNotPublish(t *testing.T) {
	a, _ := stubHousingApp(t)
	programs, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{})
	if err != nil {
		t.Fatalf("HousingPrograms: %v", err)
	}
	requirements, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "general"})
	if err != nil {
		t.Fatalf("HousingRequirements: %v", err)
	}
	type wanted struct {
		notice  string
		phrases []string
	}
	for _, p := range []wanted{
		{*programs.Meta.Notice, []string{"no publica", "viviendas libres", "adjudicaci"}},
		{*requirements.Meta.Notice, []string{"no se publica", "expediente", "baremo", "viviendas libres", "adjudicaci"}},
	} {
		folded := strings.ToLower(p.notice)
		for _, phrase := range p.phrases {
			if !strings.Contains(folded, phrase) {
				t.Errorf("the notice %q does not say what the source does not publish: it misses %q", p.notice, phrase)
			}
		}
	}
}

// TestHousingSourceErrorsPropagate: a source that changed shape or is
// unavailable reaches the answer as its own typed error, never a shorter
// answer.
func TestHousingSourceErrorsPropagate(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: los documentos de vivienda del Patronato ya no responden como antes.")
	a := New("test", WithHousingSource(&stubHousingSource{err: changed}))
	if _, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{}); err != changed {
		t.Errorf("HousingPrograms with a changed web: %v, want the source_changed error", err)
	}
	if _, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "general"}); err != changed {
		t.Errorf("HousingRequirements with a changed web: %v, want the source_changed error", err)
	}
}

// TestHousingRequirementsDegradesWhenTheBasesAreUnreadableHere: when the
// bases PDF cannot be read on this machine (the available engine cannot
// decode its text), the answer still serves what could be read — the
// requirements the programmes page publishes, with their apartado
// citation — and meta.notice says, in Spanish, what could not be read,
// why, that installing pdftotext brings the clause citations back, and
// that no clause of the bases is cited here and none is invented
// (P-04). The answer never fails: failing is only for a page the reader
// also lost (the next test).
func TestHousingRequirementsDegradesWhenTheBasesAreUnreadableHere(t *testing.T) {
	fake := &stubHousingSource{page: housingPageStub(t), basesErr: pmva.ErrBasesUnreadableHere}
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }), WithHousingSource(fake))
	res, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "emancipacion"})
	if err != nil {
		t.Fatalf("a bases PDF this machine cannot read must not fail the answer: %v", err)
	}
	if got, want := len(res.Answer.Requirements), 1; got != want {
		t.Fatalf("the degraded answer carries %d groups, want the page's one", got)
	}
	group := res.Answer.Requirements[0]
	if group.Citation.Origin != "pagina_programas" || !strings.Contains(group.Citation.Citation, "Emancipación") {
		t.Errorf("the degraded answer lost the page's cited apartado: %+v", group.Citation)
	}
	for _, line := range housingPageStub(t).Programmes[2].Lines {
		if !slices.Contains(group.Lines, line) {
			t.Errorf("the degraded answer lost the published line %q", line)
		}
	}
	if got, want := res.Answer.SourceURL, pmva.ProgrammesURL; got != want {
		t.Errorf("source_url = %q, want %q (the degraded answer cites the page, the only document it serves)", got, want)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the degraded answer carries no notice")
	}
	notice := *res.Meta.Notice
	for _, want := range []string{
		"no se han podido leer en esta máquina",
		"el motor de extracción propio no puede decodificar el texto de ese PDF",
		pmva.BasesURL,
		"Con la herramienta pdftotext instalada, las citas de las cláusulas de las bases aparecen en la respuesta.",
		"1 grupo de la página y 0 de las bases",
		"no se cita ninguna cláusula de ellas y no se inventa ninguna",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("the notice does not say what the machine could not read: it misses %q\nnotice: %s", want, notice)
		}
	}
	for _, phrase := range []string{"cumples", "tienes derecho", "puedes optar"} {
		if strings.Contains(strings.ToLower(notice), phrase) {
			t.Errorf("the degraded notice asserts eligibility: it carries %q", phrase)
		}
	}
	if !strings.Contains(notice, "Patronato") {
		t.Error("the degraded notice does not name who decides the eligibility")
	}
}

// TestHousingRequirementsLostPageIsSourceChanged: when nothing at all is
// readable — the programmes page lost its shape too — the answer stops
// with the typed changed-web error; there is no degraded answer without
// a page to cite (P-04).
func TestHousingRequirementsLostPageIsSourceChanged(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: los documentos de vivienda del Patronato ya no responden como antes.")
	a := New("test", WithHousingSource(&stubHousingSource{pageErr: changed}))
	_, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "general"})
	if err != changed {
		t.Errorf("a lost page must stop the answer with the changed-web error, got %v", err)
	}
}

// TestHousingRequirementsWithTheBasesReadCitesTheClauses: the degraded
// answer must not become the default. When the bases ARE read, the
// clause citations are the ones the capture documents (the shape
// TestHousingRequirementsCitesClauseByClause pins); this test re-checks
// the boundary against the stub, so a future change of the degrade
// branch cannot swallow them.
func TestHousingRequirementsWithTheBasesReadCitesTheClauses(t *testing.T) {
	a, _ := stubHousingApp(t)
	res, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "emancipacion"})
	if err != nil {
		t.Fatalf("HousingRequirements: %v", err)
	}
	var bases int
	for _, group := range res.Answer.Requirements {
		if group.Citation.Origin == "bases_generales" {
			bases++
		}
	}
	if bases < 6 {
		t.Fatalf("the full answer carries %d bases groups, want the cited clauses of the capture", bases)
	}
	if !strings.Contains(strings.ToLower(*res.Meta.Notice), "baremo") {
		t.Errorf("the full answer keeps its own notice, got %q", *res.Meta.Notice)
	}
}

// TestHousingProgramsLimitCaps: --limit caps the listing without hiding
// the source behind an error.
func TestHousingProgramsLimitCaps(t *testing.T) {
	a, _ := stubHousingApp(t)
	res, err := a.HousingPrograms(context.Background(), HousingProgramsQuery{Limit: 1})
	if err != nil {
		t.Fatalf("HousingPrograms with a limit: %v", err)
	}
	if len(res.Programs) != 1 {
		t.Fatalf("the capped listing answers %d programmes, want 1", len(res.Programs))
	}
}

// TestHousingRequirementsMissingSpecificSectionIsSourceChanged: when the
// bases publish specific sections of clause 9ª and none of them folds into
// the programme asked for, the answer is a shape change — serving the common
// requirements alone would be the shorter answer served in silence that P-04
// forbids (JD-A-001).
func TestHousingRequirementsMissingSpecificSectionIsSourceChanged(t *testing.T) {
	a, fake := stubHousingApp(t)
	bases := fake.bases
	// Rewrite the heading of the programme's own section inside clause 9ª so
	// it no longer folds into any published programme name.
	for i := range bases.Clauses {
		if bases.Clauses[i].Number == "9" {
			bases.Clauses[i].Text = strings.Replace(bases.Clauses[i].Text,
				"C. Programa Municipal de Emancipación para Jóvenes.",
				"C. Apartado con otro título.", 1)
		}
	}
	fake.bases = bases
	_, err := a.HousingRequirements(context.Background(), HousingRequirementsQuery{Programme: "emancipacion"})
	if err == nil {
		t.Fatal("the use case served an answer without the programme's own section")
	}
	var e *errs.Error
	if !errors.As(err, &e) || e.Type != errs.TypeSourceChanged {
		t.Fatalf("error = %v, want the typed source_changed failure", err)
	}
	if !strings.Contains(e.Detail, "Apartado con otro título") {
		t.Errorf("the detail does not name the sections the bases publish: %q", e.Detail)
	}
}

// housingCensusStub is the parsed outcome of the five census sheets of
// the capture (testdata/censo/), the content the census tests pin, byte
// for byte where it matters (P-04). The alta, baja-persona and
// baja-unidad sheets publish bases and documentation; the renovation
// publishes neither, but it publishes the two-year validity rule the
// reminder is arithmetic over.
func housingCensusStub() []pmva.CensusProcedure {
	altaBases := pmva.DocumentLink{Label: "Bases generales del censo de demandantes de vivienda", URL: pmva.BasesURL}
	altaRule := "Las inscripciones tendrán un periodo de vigencia de dos años a contar desde la fecha de alta de la inscripción, se podrá solicitar renovación de la inscripción dentro del plazo de vigencia. La no renovación, supondrá la baja de oficio del Censo."
	renovacionRule := "Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo."
	return []pmva.CensusProcedure{
		{
			Kind:  pmva.CensusAlta,
			Title: "Inscripción en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			Object: []string{
				"El objeto del presente trámite es:",
				"La Solicitud de Inscripción en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			Observations: []string{altaRule},
			ValidityRule: altaRule,
			Models: []pmva.DocumentLink{
				{Label: "solicititud programa arrendamiento general", URL: "https://www.alicante.es/sites/default/files/documentos/202409/solicitud-vivienda-general.pdf"},
			},
			Bases:                  &altaBases,
			Documentation:          []string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-10-01T09:23:31+02:00",
			RetrievedAt:            housingGoldenTime,
		},
		{
			Kind:  pmva.CensusRenovacion,
			Title: "Renovación de la inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			Object: []string{
				"El objeto del presente trámite es:",
				"La renovación de la inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			Observations: []string{
				renovacionRule,
				"IMPORTANTE: Deberá ser renovado por la misma persona que presentó la solicitud de inscripción inicial.",
			},
			ValidityRule: renovacionRule,
			Models: []pmva.DocumentLink{
				{Label: "Declaración renovación censo CASTELLANO", URL: "https://www.alicante.es/sites/default/files/documentos/202606/cas-declaracion-responsable-renovacion-censo.pdf"},
			},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV14&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-06-08T14:14:34+02:00",
			RetrievedAt:            housingGoldenTime,
		},
		{
			Kind:  pmva.CensusModificacion,
			Title: "Modificación de los datos de inscripción en el Censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			Object: []string{
				"El objeto del presente trámite es:",
				"La modificación de los datos de inscripción en el Censo, con el fin de mantener actualizada la información y mediante una variación de datos.",
			},
			Observations: []string{"La unidad de convivencia comunicará mediante declaración responsable en el plazo de un mes, cualquier modificación de los datos consignados y mantendrá actualizada la información que figura en el Censo de Demandantes de Viviendas Municipales."},
			Models: []pmva.DocumentLink{
				{Label: "modificación solicitud programa general", URL: "https://www.alicante.es/sites/default/files/documentos/202409/modificacion-solicitud-general.pdf"},
			},
			Documentation:          []string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV03&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-10-01T09:47:25+02:00",
			RetrievedAt:            housingGoldenTime,
		},
		{
			Kind:  pmva.CensusBajaPersona,
			Title: "Baja de una persona en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			Object: []string{
				"El objeto del presente trámite es:",
				"La Solicitud de baja de una persona en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			Observations: []string{"La salida de personas de la unidad de convivencia requerirá únicamente del consentimiento expreso de las personas salientes."},
			Models: []pmva.DocumentLink{
				{Label: "solicitud baja una persona programa arrendamiento general", URL: "https://www.alicante.es/sites/default/files/documentos/202409/baja-vivienda-general.pdf"},
			},
			Bases:                  &altaBases,
			Documentation:          []string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV04&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-10-01T09:54:39+02:00",
			RetrievedAt:            housingGoldenTime,
		},
		{
			Kind:  pmva.CensusBajaUnidad,
			Title: "Baja de toda la unidad convivencial en el censo de demandantes de viviendas públicas en arrendamiento del Patronato Municipal de la Vivienda de Alicante",
			Object: []string{
				"El objeto del presente trámite es:",
				"La Solicitud de baja de la unidad convivencial en el Censo de Demandantes de Vivienda Pública en Arrendamiento del Patronato Municipal de la Vivienda de Alicante.",
			},
			Observations: []string{"La baja de la unidad convivencial del censo requerirá del consentimiento expreso de todos los miembros mayores de 14 años."},
			Models: []pmva.DocumentLink{
				{Label: "solicitud baja unidad convivencial programa general", URL: "https://www.alicante.es/sites/default/files/documentos/202409/baja-todos-vivienda-general.pdf"},
			},
			Bases:                  &altaBases,
			Documentation:          []string{"Copia del DNI o NIE de la persona solicitante y/o representante de la unidad convivencial"},
			IdentificationRequired: true,
			TramitadorURL:          "https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV05&useClave=true",
			WithCertificate:        true,
			PublishedAt:            "2026-10-01T09:55:44+02:00",
			RetrievedAt:            housingGoldenTime,
		},
	}
}

// stubCensusApp builds an app over the stub source serving the five
// census procedures, with a fixed clock.
func stubCensusApp(t *testing.T) (*App, *stubHousingSource) {
	t.Helper()
	fake := &stubHousingSource{census: housingCensusStub()}
	a := New("test", WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }), WithHousingSource(fake))
	return a, fake
}

// TestHousingCensusServesTheFiveProcedures pins the census answer: the
// five procedures in lifecycle order, each with its sheet's published
// lines, models and handoff, the renovación step carrying the reminder
// with the published rule, and the meta with source, freshness and
// notice.
func TestHousingCensusServesTheFiveProcedures(t *testing.T) {
	a, _ := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{})
	if err != nil {
		t.Fatalf("HousingCensus: %v", err)
	}
	if got, want := len(res.Steps), 5; got != want {
		t.Fatalf("the census answers %d steps, want %d", got, want)
	}
	wantKinds := []string{"alta", "renovacion", "modificacion", "baja-persona", "baja-unidad"}
	for i, kind := range wantKinds {
		if res.Steps[i].Kind != kind {
			t.Errorf("step %d kind = %q, want %q", i, res.Steps[i].Kind, kind)
		}
		if res.Steps[i].Title == "" || len(res.Steps[i].Object) == 0 || len(res.Steps[i].Observations) == 0 {
			t.Errorf("step %s lost its published content", kind)
		}
		if len(res.Steps[i].Models) == 0 {
			t.Errorf("step %s lost its published models", kind)
		}
		if !res.Steps[i].Handoff.IdentificationRequired {
			t.Errorf("step %s does not report the identification its sheet asks for", kind)
		}
		if res.Steps[i].Source != "SRC-PMVA" || res.Steps[i].SourceURL == "" {
			t.Errorf("step %s lost its provenance", kind)
		}
	}
	if res.Steps[0].Bases == nil || res.Steps[0].Bases.URL != pmva.BasesURL {
		t.Errorf("the alta step lost the published bases link: %+v", res.Steps[0].Bases)
	}
	if res.Steps[1].Bases != nil {
		t.Errorf("the renovación step carries bases its sheet does not publish: %+v", res.Steps[1].Bases)
	}
	if got, want := len(res.Steps[1].Documentation), 0; got != want {
		t.Errorf("the renovación step carries %d documentation items, want none (its sheet publishes none)", got)
	}
	remind := res.Steps[1].RenewalReminder
	if remind == nil {
		t.Fatal("the renovación step carries no renewal reminder")
	}
	if want := "Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo."; remind.Rule != want {
		t.Errorf("reminder rule = %q, want the published sentence verbatim", remind.Rule)
	}
	if remind.URL != pmva.CensusProcedureURL(pmva.CensusRenovacion) {
		t.Errorf("reminder URL = %q, want the published renovation sheet", remind.URL)
	}
	if remind.InscriptionDate != "" || remind.ValidityUntil != "" {
		t.Errorf("without a date the reminder computed dates anyway: %q / %q", remind.InscriptionDate, remind.ValidityUntil)
	}
	for i, kind := range wantKinds {
		if kind != "renovacion" && res.Steps[i].RenewalReminder != nil {
			t.Errorf("step %s carries a renewal reminder that belongs to the renovación", kind)
		}
	}
	if res.Meta.Source != "SRC-PMVA" || res.Meta.SourceURL != pmva.CensusURL {
		t.Errorf("meta source = %q / %q, want SRC-PMVA and the alta sheet", res.Meta.Source, res.Meta.SourceURL)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the census answer carries no notice")
	}
}

// TestHousingCensusNoticeNamesWhatTheCensusDoesNotPublish: the notice
// says the three things the hard rules ask (no expediente state, the
// submission happens on the published channels with identification and
// not here, the eligibility is the Patronato's decision).
func TestHousingCensusNoticeNamesWhatTheCensusDoesNotPublish(t *testing.T) {
	a, _ := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{})
	if err != nil {
		t.Fatalf("HousingCensus: %v", err)
	}
	notice := strings.ToLower(*res.Meta.Notice)
	for _, phrase := range []string{"no publica el estado del expediente", "identificación", "no llama al tramitador", "no rellena la solicitud", "no presenta nada", "siga por su cuenta", "decide el patronato"} {
		if !strings.Contains(notice, phrase) {
			t.Errorf("the notice misses %q: %s", phrase, *res.Meta.Notice)
		}
	}
}

// TestHousingCensusReminderComputesThePublishedTwoYears pins the
// arithmetic: with the date the person registered, the reminder says the
// two years end on that date plus two years, echoing the date the person
// passed and citing the published rule. The arithmetic is over the
// published sentence, never invented.
func TestHousingCensusReminderComputesThePublishedTwoYears(t *testing.T) {
	a, _ := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: "2025-03-14"})
	if err != nil {
		t.Fatalf("HousingCensus with a date: %v", err)
	}
	remind := res.Steps[1].RenewalReminder
	if remind == nil {
		t.Fatal("the renovación step carries no renewal reminder")
	}
	if got, want := remind.InscriptionDate, "2025-03-14"; got != want {
		t.Errorf("reminder inscription_date = %q, want %q", got, want)
	}
	if got, want := remind.ValidityUntil, "2027-03-14"; got != want {
		t.Errorf("reminder validity_until = %q, want %q (two years over the published rule)", got, want)
	}
	if want := "Las inscripciones mantendrán su vigencia durante un plazo de dos años a contar desde la fecha de alta. La renovación deberá solicitarse dentro del periodo de vigencia. La falta de renovación determinará la baja de oficio en el Censo."; remind.Rule != want {
		t.Errorf("reminder rule = %q, want the published sentence verbatim", remind.Rule)
	}
}

// TestHousingCensusReminderEndsOnTheRealAnniversary pins the arithmetic
// of the two-year period over the public use case (JD-A-001): the end is
// the anniversary of the alta two years later and, when that year has no
// such day — an alta on 29 February — the last day of that month, never
// a date after the real anniversary. The table states which cases need
// the adjustment: only the 29 February of a leap year loses its day —
// every 31-day month keeps its 31st two whole years later, so a 31st of
// a month can never land on a 30-day month with whole years (the
// 2024-08-31 and 2025-01-31 rows pin exactly that).
func TestHousingCensusReminderEndsOnTheRealAnniversary(t *testing.T) {
	a, _ := stubCensusApp(t)
	cases := []struct {
		alta       string
		wantEnd    string
		wantAdjust bool
	}{
		{"2025-03-14", "2027-03-14", false},
		{"2024-02-29", "2026-02-28", true},
		{"2020-02-29", "2022-02-28", true},
		{"2024-08-31", "2026-08-31", false},
		{"2025-01-31", "2027-01-31", false},
		{"2023-02-28", "2025-02-28", false},
	}
	for _, tc := range cases {
		res, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: tc.alta})
		if err != nil {
			t.Fatalf("alta %s: HousingCensus: %v", tc.alta, err)
		}
		remind := res.Steps[1].RenewalReminder
		if remind == nil {
			t.Fatalf("alta %s: the renovación step carries no renewal reminder", tc.alta)
		}
		if got, want := remind.ValidityUntil, tc.wantEnd; got != want {
			t.Errorf("alta %s: validity_until = %q, want %q", tc.alta, got, want)
		}
		if got, want := remind.Adjusted, tc.wantAdjust; got != want {
			t.Errorf("alta %s: adjusted = %v, want %v", tc.alta, got, want)
		}
	}
}

// TestHousingCensusReminderSaysWhenTheDateIsFuture pins the honest
// answer for a date after today (JD-A-003): the arithmetic is still
// served — it goes over the published rule — and the reminder reports
// the future date so the person checks it. A date before today carries
// no such flag.
func TestHousingCensusReminderSaysWhenTheDateIsFuture(t *testing.T) {
	// stubCensusApp fixes the clock at 2026-12-14 12:05 CET.
	a, _ := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: "2099-01-01"})
	if err != nil {
		t.Fatalf("HousingCensus with a future date: %v", err)
	}
	remind := res.Steps[1].RenewalReminder
	if remind == nil {
		t.Fatal("the renovación step carries no renewal reminder")
	}
	if !remind.Future {
		t.Error("a date after today is served without the future-date clause")
	}
	if got, want := remind.ValidityUntil, "2101-01-01"; got != want {
		t.Errorf("validity_until = %q, want %q (the arithmetic is still served)", got, want)
	}
	res, err = a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: "2025-03-14"})
	if err != nil {
		t.Fatalf("HousingCensus with a past date: %v", err)
	}
	if res.Steps[1].RenewalReminder.Future {
		t.Error("a date before today carried the future-date clause")
	}
}

// TestHousingCensusRefusesAnInvalidDate: a date that is not AAAA-MM-DD
// is the house's usage error (exit 2), and no date at all is fine.
func TestHousingCensusRefusesAnInvalidDate(t *testing.T) {
	a, _ := stubCensusApp(t)
	for _, bad := range []string{"14-03-2025", "2025-13-01", "2025-3-14", "ayer", "2025-03-14T10:00:00Z"} {
		_, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: bad})
		if err == nil {
			t.Fatalf("the invalid date %q answered anyway", bad)
		}
		e, ok := err.(*errs.Error)
		if !ok || e.Type != errs.TypeUsage {
			t.Fatalf("error for %q = %v, want usage", bad, err)
		}
	}
	if _, err := a.HousingCensus(context.Background(), HousingCensusQuery{}); err != nil {
		t.Errorf("no date at all must answer: %v", err)
	}
}

// TestHousingCensusNeverConcludesEligibility pins the hard rule of
// ARRANQUE §5.1 over the census answer (S2, S3): no output says «cumples»,
// «tienes derecho» or any equivalent, and the notice names who decides.
func TestHousingCensusNeverConcludesEligibility(t *testing.T) {
	a, _ := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: "2025-03-14"})
	if err != nil {
		t.Fatalf("HousingCensus: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := strings.ToLower(string(raw))
	for _, phrase := range []string{"cumples", "no cumples", "tienes derecho", "puedes optar", "te corresponde"} {
		if strings.Contains(text, phrase) {
			t.Errorf("the census answer asserts eligibility: it carries %q", phrase)
		}
	}
	if !strings.Contains(strings.ToLower(*res.Meta.Notice), "patronato") {
		t.Error("the notice does not name who decides the eligibility")
	}
}

// TestHousingCensusCarriesNoPersonalDataField pins the hard rule (S3)
// over the census types: no field for income, household unit or the
// person's situation — the date of the reminder is the only personal
// datum the query may carry, and the next test pins what happens to it.
func TestHousingCensusCarriesNoPersonalDataField(t *testing.T) {
	banned := []string{"ingreso", "income", "unidad", "household", "situacion", "situation", "renta", "salario"}
	types := []reflect.Type{
		reflect.TypeOf(HousingCensusQuery{}),
		reflect.TypeOf(HousingCensusStep{}),
		reflect.TypeOf(HousingCensusHandoff{}),
		reflect.TypeOf(HousingCensusReminder{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := strings.ToLower(field.Tag.Get("json"))
			for _, phrase := range banned {
				if strings.Contains(strings.ToLower(field.Name), phrase) || strings.Contains(tag, phrase) {
					t.Errorf("%s.%s carries a personal-data field or key (%s)", typ.Name(), field.Name, phrase)
				}
			}
		}
	}
}

// TestHousingCensusDateIsUsedForArithmeticAndNeverStored pins the fate of
// the date the person passed: it reaches the source in no query (the
// fetch carries only the cache flags), it appears in the answer only in
// the reminder's own two date fields (the echoed date and the computed
// end of the validity), and no store of the app is opened or written
// anywhere in the call.
func TestHousingCensusDateIsUsedForArithmeticAndNeverStored(t *testing.T) {
	a, fake := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{InscriptionDate: "2025-03-14"})
	if err != nil {
		t.Fatalf("HousingCensus: %v", err)
	}
	// The fetch never carries the date: the source query has no field for
	// it and the use case passes only the cache flags.
	if len(fake.censusQueries) != 1 {
		t.Fatalf("the use case asked the source %d times, want one fetch", len(fake.censusQueries))
	}
	if fake.censusQueries[0] != (pmva.Query{}) {
		t.Errorf("the census fetch carries %v, want only the zero cache flags", fake.censusQueries[0])
	}
	// The answer carries the date exactly twice: the echo and the
	// arithmetic result, both inside the renovación reminder.
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := strings.Count(string(raw), "2025-03-14"), 1; got != want {
		t.Errorf("the answer carries the passed date %d times, want only the reminder's echo", got)
	}
	if got, want := strings.Count(string(raw), "2027-03-14"), 1; got != want {
		t.Errorf("the answer carries the computed end date %d times, want only the reminder's arithmetic", got)
	}
	// No store of the app was touched: the use case opens nothing (the
	// handles stay nil) and nothing else changed.
	if a.indexDB != nil || a.jobStoreDB != nil || a.watchStoreDB != nil {
		t.Error("the census use case opened a store handle")
	}
}

// TestHousingCensusSourceErrorsPropagate: a source that changed shape or
// is unavailable reaches the census answer as its own typed error, never
// a shorter list of procedures.
func TestHousingCensusSourceErrorsPropagate(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: los documentos de vivienda del Patronato ya no responden como antes.")
	a := New("test", WithHousingSource(&stubHousingSource{censusErr: changed}))
	if _, err := a.HousingCensus(context.Background(), HousingCensusQuery{}); err != changed {
		t.Errorf("HousingCensus with a changed web: %v, want the source_changed error", err)
	}
}

// TestHousingCensusTramitadorURLTravelsAsData pins the rule over the
// census answer: the exact tramitador href each sheet publishes travels
// in handoff.url, verbatim, as data for the person to identify with
// certificate or Cl@ve and continue on their own — the program never
// calls it, never fills the form and never presents anything — and a
// procedure whose sheet publishes no link carries no url at all (the
// schema allows it absent).
func TestHousingCensusTramitadorURLTravelsAsData(t *testing.T) {
	a, fake := stubCensusApp(t)
	res, err := a.HousingCensus(context.Background(), HousingCensusQuery{})
	if err != nil {
		t.Fatalf("HousingCensus: %v", err)
	}
	// One fetch of the five sheets: the use case has no call to make to
	// the tramitador the sheets publish.
	if len(fake.censusQueries) != 1 {
		t.Fatalf("the use case asked the source %d times, want one fetch of the sheets", len(fake.censusQueries))
	}
	stub := housingCensusStub()
	for i, step := range res.Steps {
		want := stub[i].TramitadorURL
		if step.Handoff.URL != want {
			t.Errorf("step %s: handoff.url = %q, want the published href %q", step.Kind, step.Handoff.URL, want)
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(res); err != nil {
		t.Fatalf("encode: %v", err)
	}
	if got, want := strings.Count(buf.String(), `"url":"https://bpmpmv.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=PV02&useClave=true"`), 1; got != want {
		t.Errorf("the alta tramitador href travels %d times in the JSON, want once, verbatim", got)
	}
	// A procedure whose sheet publishes no link answers no url key at all.
	bare := housingCensusStub()
	bare[0].TramitadorURL = ""
	stepJSON, err := json.Marshal(housingCensusStepOf(bare[0], "", "", false, false))
	if err != nil {
		t.Fatalf("marshal step: %v", err)
	}
	var stepDoc struct {
		Handoff map[string]any `json:"handoff"`
	}
	if err := json.Unmarshal(stepJSON, &stepDoc); err != nil {
		t.Fatalf("unmarshal step: %v", err)
	}
	if _, present := stepDoc.Handoff["url"]; present {
		t.Errorf("a step without a published tramitador link carries a url key: %s", stepJSON)
	}
}

// ---- VIV-04: `housing calls`, the crossed convocatorias ----

// stubCallsGrants serves a hand-built BDNS feed, the way the real client
// answers (the emisor criterion already applied by the source).
type stubCallsGrants struct {
	feed bdns.Feed
	err  error
}

func (f *stubCallsGrants) Grants(context.Context, bdns.Query) (bdns.Feed, error) {
	if f.err != nil {
		return bdns.Feed{}, f.err
	}
	return f.feed, nil
}

// stubCallsDOGV serves a hand-built day of the DOGV and records the dates
// the use case asks for.
type stubCallsDOGV struct {
	day   dogv.Day
	err   error
	dates []string
}

func (f *stubCallsDOGV) Announcements(_ context.Context, date string, _ dogv.Query) (dogv.Day, error) {
	f.dates = append(f.dates, date)
	if f.err != nil {
		return dogv.Day{}, f.err
	}
	return f.day, nil
}

// housingCallsBonoNewsStub is the parsed news of the Bono call, the lines
// the parser tests pin over the capture, trimmed to what the use-case
// tests need (P-04).
func housingCallsBonoNewsStub() pmva.BonoNews {
	return pmva.BonoNews{
		Title:  "Bases Ayudas destinadas al Alquiler de la Vivienda.",
		Amount: "La cuantía de las ayudas podrá alcanzar un máximo de 400 euros mensuales con un máximo de 12 mensualidades en 2026, lo que permite recibir hasta 4.800 euros por beneficiario hasta agotar el crédito disponible.",
		Conditions: []string{
			"Los solicitantes deberán presentar un contrato de arrendamiento de vivienda con un mínimo de duración de un año y un alquiler que no podrá exceder los 1.000 euros mensuales.",
			"En ningún caso podrán presentarse solicitudes por arrendamientos de habitaciones ni subarrendamientos de viviendas.",
		},
		Deadline: "El plazo para presentación de solicitudes será del 14 de mayo de 2026 al 12 de junio de 2026 a través de la sede electrónica municipal mediante el trámite específico habilitado.",
		OpenFrom: "2026-05-14",
		OpenTo:   "2026-06-12",
		Links: []pmva.DocumentLink{
			{Label: "Enlace directo para tramitar la solicitud", URL: "https://www.alicante.es/es/tramites/ayudas-destinadas-al-alquiler-vivienda-2026"},
		},
		BasesLink:   pmva.DocumentLink{Label: "Bases Ayudas Alquiler Vivienda 2026", URL: pmva.BonoBasesURL},
		PublishedAt: "2026-05-08T13:30:30+02:00",
		RetrievedAt: housingGoldenTime,
	}
}

// housingCallsBonoBasesStub is the parsed bases of the Bono call, the
// numbered points the parser tests pin over the capture.
func housingCallsBonoBasesStub() *pmva.BonoBases {
	return &pmva.BonoBases{
		Sections: []pmva.BonoSection{
			{Number: "1", Heading: "OBJETO Y FINALIDAD", Lines: []string{"1.1 – El objeto de estas Bases es regular un programa de subvenciones, para el ejercicio 2026."}},
			{Number: "3", Heading: "REQUISITOS DE LOS SOLICITANTES PARA PODER ACCEDER A LA AYUDA", Lines: []string{"a) Ser persona física mayor de edad de hasta 35 años cumplidos en el momento de la solicitud."}},
			{Number: "7", Heading: "SOLICITUDES Y PLAZO", Lines: []string{"Las solicitudes, acompañadas de la documentación detallada en la Base 5, se presentarán únicamente mediante trámite electrónico."}},
			{Number: "8", Heading: "CUANTÍA Y FINANCIACIÓN DE LAS AYUDAS", Lines: []string{"8.2 - La cuantía máxima de cada subvención otorgada al amparo de esta convocatoria no podrá exceder en ningún caso de 400 euros mensuales."}},
		},
		Pages:       9,
		Quality:     "ok",
		Engine:      "test",
		RetrievedAt: housingGoldenTime,
	}
}

// housingCallsGrantsStub is the BDNS feed the tests pin: the Bono
// convocatoria of the capture (its code 904546 is the one SPIKE-14
// documents) and one non-housing convocatoria of the same emisor, whose
// published title decides that it is not a housing one.
func housingCallsGrantsStub() bdns.Feed {
	openFrom := "2026-12-01"
	openTo := "2027-01-31"
	budget := 248000.0
	return bdns.Feed{
		Grants: []bdns.Grant{
			{
				ID: "700001", Source: "EXT-BDNS", SourceURL: bdns.SourceURL,
				RetrievedAt: housingGoldenTime,
				BDNSCode:    "904546",
				Title:       "AYUDAS DESTINADAS AL ALQUILER DE VIVIENDA HABITUAL PARA JÓVENES DEL MUNICIPIO DE ALICANTE EN 2026",
				Organ:       "AYUNTAMIENTO DE ALICANTE", Municipality: "ALICANTE",
				ReceivedAt: "2026-05-11",
				Budget:     &budget, OpenFrom: &openFrom, OpenTo: &openTo,
				URL: bdns.PortalURL("904546"),
			},
			{
				ID: "700002", Source: "EXT-BDNS", SourceURL: bdns.SourceURL,
				RetrievedAt: housingGoldenTime,
				BDNSCode:    "904547",
				Title:       "SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD",
				Organ:       "AYUNTAMIENTO DE ALICANTE", Municipality: "ALICANTE",
				ReceivedAt: "2026-05-12",
				URL:        bdns.PortalURL("904547"),
			},
		},
		PagesRead:   1,
		RetrievedAt: housingGoldenTime,
	}
}

// housingCallsDOGVStub is the day of the DOGV the tests pin: two
// announcements of the Ayuntamiento, one of them a housing one by its
// published title, and one announcement of another organism the source
// itself leaves out of Items.
func housingCallsDOGVStub() dogv.Day {
	return dogv.Day{
		Date:   "2026-12-14",
		Number: "10511",
		Items: []dogv.Announcement{
			{ID: "2026/11234", Title: "RESOLUCIÓN DE 8 DE MAYO DE 2026, SOBRE AYUDAS AL ALQUILER DE VIVIENDA PARA JÓVENES", Issuer: "Ayuntamiento de Alicante", URL: "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11234"},
			{ID: "2026/11235", Title: "ANUNCIO DE LICITACIÓN DEL SERVICIO DE LIMPIEZA VIARIA", Issuer: "Ayuntamiento de Alicante", URL: "https://dogv.gva.es/es/resultat-dogv?signatura=2026/11235"},
		},
		Total:       3,
		RetrievedAt: housingGoldenTime,
	}
}

// stubCallsApp builds an app over the three stubs, with the fixed clock of
// the housing tests (2026-12-14 12:05 CET).
func stubCallsApp(t *testing.T) (*App, *stubHousingSource, *stubCallsGrants, *stubCallsDOGV) {
	t.Helper()
	housing := &stubHousingSource{
		page:      housingPageStub(t),
		bases:     housingBasesStub(t),
		bonoNews:  housingCallsBonoNewsStub(),
		bonoBases: housingCallsBonoBasesStub(),
	}
	grants := &stubCallsGrants{feed: housingCallsGrantsStub()}
	dogvStub := &stubCallsDOGV{day: housingCallsDOGVStub()}
	a := New("test",
		WithClock(func() time.Time { return housingGoldenTime.Add(5 * time.Minute) }),
		WithHousingSource(housing),
		WithGrantsSource(grants),
		WithDOGVSource(dogvStub))
	return a, housing, grants, dogvStub
}

// TestHousingCallsCrossesTheThreeSources pins the crossing (S9): the
// municipal Bono call from the news, the BDNS convocatorias of the
// Ayuntamiento narrowed by the published title, and the DOGV announcements
// of the day narrowed the same way — each with its provenance and its
// evidence, and the notice saying the state is arithmetic, the narrowing,
// and what no source publishes.
func TestHousingCallsCrossesTheThreeSources(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("HousingCalls: %v", err)
	}
	if got, want := len(res.Calls), 3; got != want {
		t.Fatalf("the crossing answers %d calls, want 3\nNOTICE: %s", got, *res.Meta.Notice)
	}
	// The kinds, in the order the crossing builds them: the municipal call
	// first, then BDNS, then the DOGV day.
	for i, kind := range []string{"bono", "bdns", "dogv"} {
		if res.Calls[i].Kind != kind {
			t.Errorf("call %d kind = %q, want %q", i, res.Calls[i].Kind, kind)
		}
	}
	bono := res.Calls[0]
	if bono.Title != "Bases Ayudas destinadas al Alquiler de la Vivienda." {
		t.Errorf("bono title = %q, want the published one", bono.Title)
	}
	if bono.Source != "SRC-PMVA" || bono.SourceURL != pmva.BonoNewsURL {
		t.Errorf("bono provenance = %q / %q, want SRC-PMVA and the published news", bono.Source, bono.SourceURL)
	}
	if bono.Amount == nil || !strings.Contains(*bono.Amount, "400 euros mensuales") {
		t.Errorf("the bono call lost the published amount: %v", bono.Amount)
	}
	if bono.Deadline == nil || !strings.Contains(*bono.Deadline, "sede electrónica municipal") {
		t.Errorf("the bono call lost the published deadline and channel: %v", bono.Deadline)
	}
	if len(bono.Conditions) != 2 {
		t.Errorf("the bono call carries %d conditions, want the published two", len(bono.Conditions))
	}
	if len(bono.Channels) == 0 {
		t.Error("the bono call lost the published submission links")
	}
	if got, want := bono.StatusDate, "2026-05-08"; got != want {
		t.Errorf("bono status_date = %q, want %q (the date the news stamps)", got, want)
	}
	if bono.Bases == nil {
		t.Fatal("the bono call lost its bases")
	}
	if got, want := bono.Bases.Engine, "test"; got != want {
		t.Errorf("bases engine = %q, want %q", got, want)
	}
	if got, want := len(bono.Bases.Sections), 4; got != want {
		t.Errorf("the bases carry %d sections, want the four cited points", got)
	}
	if got, want := bono.Bases.URL, pmva.BonoBasesURL; got != want {
		t.Errorf("bases url = %q, want %q", got, want)
	}
	bdnsCall := res.Calls[1]
	if got, want := bdnsCall.ID, "904546"; got != want {
		t.Errorf("bdns id = %q, want the published code %q", got, want)
	}
	if bdnsCall.Budget == nil || *bdnsCall.Budget != 248000.0 {
		t.Errorf("bdns budget = %v, want the published one", bdnsCall.Budget)
	}
	if bdnsCall.OpenFrom == nil || *bdnsCall.OpenFrom != "2026-12-01" {
		t.Errorf("bdns open_from = %v, want the published one", bdnsCall.OpenFrom)
	}
	dogvCall := res.Calls[2]
	if got, want := dogvCall.ID, "2026/11234"; got != want {
		t.Errorf("dogv id = %q, want the published signatura %q", got, want)
	}
	if got, want := dogvCall.StatusDate, "2026-12-14"; got != want {
		t.Errorf("dogv status_date = %q, want %q (the fechaSumario of the day)", got, want)
	}
	if dogvCall.Open != nil {
		t.Errorf("dogv open = %v, want null: the DOGV publishes no deadline", *dogvCall.Open)
	}
	for i, call := range res.Calls {
		if len(call.Evidence) == 0 || call.Evidence[0].URL == "" {
			t.Errorf("call %d carries no evidence with URL", i)
		}
		if call.StatusDate == "" {
			t.Errorf("call %d carries no status date", i)
		}
	}
}

// TestHousingCallsNarrowingIsTitleOnlyAndSaid pins the narrowing: the
// published title decides what enters, never a guess, and meta.notice
// names the words and the counts of what was read and what entered.
func TestHousingCallsNarrowingIsTitleOnlyAndSaid(t *testing.T) {
	a, _, grants, _ := stubCallsApp(t)
	// The stub feed carries one housing and one non-housing convocatoria
	// of the same emisor; the DOGV day carries two announcements of the
	// Ayuntamiento, one housing one by its published title.
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("HousingCalls: %v", err)
	}
	for _, call := range res.Calls {
		if call.Title == "SUBVENCIONES A ASOCIACIONES DE FESTIVALES DE LA CIUDAD" {
			t.Error("a convocatoria whose published title carries no housing word entered the crossing")
		}
		if call.Title == "ANUNCIO DE LICITACIÓN DEL SERVICIO DE LIMPIEZA VIARIA" {
			t.Error("a DOGV announcement whose published title carries no housing word entered the crossing")
		}
	}
	if len(grants.feed.Grants) != 2 {
		t.Fatalf("the stub feed carries %d convocatorias, want the two the test pins", len(grants.feed.Grants))
	}
	notice := *res.Meta.Notice
	if !strings.Contains(notice, "se acotó por el título publicado") {
		t.Errorf("the notice does not say how the crossing was narrowed: %s", notice)
	}
	if !strings.Contains(notice, "vivienda, viviendas, alquiler, lloguer, habitatge, habitatges") {
		t.Errorf("the notice does not name the words the narrowing used: %s", notice)
	}
	if !strings.Contains(notice, "2 convocatorias del Ayuntamiento leídas en 1 página; 1 entró") {
		t.Errorf("the notice does not say what BDNS was read and what entered: %s", notice)
	}
	if !strings.Contains(notice, "3 disposiciones leídas; 1 entró") {
		t.Errorf("the notice does not say what the DOGV day carried and what entered: %s", notice)
	}
	if !strings.Contains(notice, "ayuntamiento leídas en 1") && !strings.Contains(notice, "2 convocatorias del Ayuntamiento leídas") {
		t.Errorf("the notice misses the BDNS read count: %s", notice)
	}
}

// TestHousingCallsOpenIsArithmeticOverThePublishedDates pins the state
// rule (L4): `open` is only the arithmetic of the published dates with the
// house clock — a call whose published deadline covers today is open, one
// whose deadline has passed is closed, and one without a published
// deadline has no computed state at all.
func TestHousingCallsOpenIsArithmeticOverThePublishedDates(t *testing.T) {
	// The fixed clock is 2026-12-14: the BDNS stub window
	// (2026-12-01 → 2027-01-31) covers today, the Bono deadline
	// (12-06-2026) has passed, and the DOGV publishes no deadline.
	a, _, _, _ := stubCallsApp(t)
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("HousingCalls: %v", err)
	}
	states := map[string]*bool{}
	for _, call := range res.Calls {
		states[call.Kind] = call.Open
	}
	if states["bdns"] == nil || !*states["bdns"] {
		t.Errorf("bdns open = %v, want true (the published window covers today)", states["bdns"])
	}
	if states["bono"] == nil || *states["bono"] {
		t.Errorf("bono open = %v, want false (the published deadline has passed)", states["bono"])
	}
	if states["dogv"] != nil {
		t.Errorf("dogv open = %v, want null (no published deadline, no computed state)", states["dogv"])
	}
}

// TestHousingCallsOpenFilterKeepsOnlyTheArithmeticOpenOnes pins --open: it
// filters over the computed fact, keeps the open ones, leaves out the ones
// without a published deadline, and the notice counts what stayed out.
func TestHousingCallsOpenFilterKeepsOnlyTheArithmeticOpenOnes(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{Open: true})
	if err != nil {
		t.Fatalf("HousingCalls with --open: %v", err)
	}
	if got, want := len(res.Calls), 1; got != want {
		t.Fatalf("--open answers %d calls, want the one whose published window covers today\nNOTICE: %s", got, *res.Meta.Notice)
	}
	if res.Calls[0].Kind != "bdns" {
		t.Errorf("--open kept the %s call, want the bdns one", res.Calls[0].Kind)
	}
	notice := strings.ToLower(*res.Meta.Notice)
	if !strings.Contains(notice, "solo las convocatorias cuyo plazo publicado cubre hoy") {
		t.Errorf("the notice does not say the filter it applied: %s", *res.Meta.Notice)
	}
	if !strings.Contains(notice, "1 quedan fuera porque la fuente no publica su plazo, y no se asume ninguna apertura") {
		t.Errorf("the notice does not count the calls without a published deadline: %s", *res.Meta.Notice)
	}
}

// TestHousingCallsNoticeSaysWhatTheRulesAsk pins the four sentences the
// crossing owes the person: the state is arithmetic and not a decision;
// no per-municipality list exists from EVha or the Registro de Vivienda;
// the Generalitat publishes its own Bono per exercise, not per
// municipality; and the BDNS dynamic-data warning the reuse conditions
// demand.
func TestHousingCallsNoticeSaysWhatTheRulesAsk(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("HousingCalls: %v", err)
	}
	notice := *res.Meta.Notice
	for _, want := range []string{
		"aritmética sobre las fechas que publica la fuente",
		"no una decisión",
		"quien fija o prorroga el plazo es el órgano que convoca",
		"No existe un listado público de convocatorias por municipio de EVha ni del Registro de Vivienda",
		"La Generalitat publica su propio Bono Alquiler Joven por ejercicio, no por municipio",
		bdnsNoticeBase,
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("the notice misses %q\nNOTICE: %s", want, notice)
		}
	}
}

// TestHousingCallsNeverConcludesEligibility pins the hard rule of AGENTS
// §5.1 (S4, S5): no output of the crossing says «cumples», «tienes
// derecho» or any equivalent, and the notice names who decides.
func TestHousingCallsNeverConcludesEligibility(t *testing.T) {
	a, _, _, _ := stubCallsApp(t)
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{Open: true})
	if err != nil {
		t.Fatalf("HousingCalls: %v", err)
	}
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	text := strings.ToLower(string(raw))
	for _, phrase := range []string{"cumples", "no cumples", "tienes derecho", "puedes optar", "te corresponde"} {
		if strings.Contains(text, phrase) {
			t.Errorf("the calls answer asserts eligibility: it carries %q", phrase)
		}
	}
	if !strings.Contains(strings.ToLower(*res.Meta.Notice), "el órgano que convoca") {
		t.Error("the notice does not name who decides the calls")
	}
}

// TestHousingCallsCarriesNoPersonalDataField pins the hard rule (S4) over
// the calls types: no field for income, household unit or the person's
// situation.
func TestHousingCallsCarriesNoPersonalDataField(t *testing.T) {
	banned := []string{"ingreso", "income", "unidad", "household", "situacion", "situation", "renta", "salario"}
	types := []reflect.Type{
		reflect.TypeOf(HousingCallsQuery{}),
		reflect.TypeOf(HousingCall{}),
		reflect.TypeOf(HousingEvidence{}),
		reflect.TypeOf(HousingCallBases{}),
		reflect.TypeOf(HousingCallSection{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := strings.ToLower(field.Tag.Get("json"))
			for _, phrase := range banned {
				if strings.Contains(strings.ToLower(field.Name), phrase) || strings.Contains(tag, phrase) {
					t.Errorf("%s.%s carries a personal-data field or key (%s)", typ.Name(), field.Name, phrase)
				}
			}
		}
	}
}

// TestHousingCallsDegradesWhenTheBasesAreUnreadableHere pins the honest
// degradation (L5): when the bases PDF cannot be read on this machine, the
// crossing still serves the call — what the news publishes is where the
// deadline lives — and meta.notice says what could not be read, why, and
// that installing pdftotext brings the points back. Nothing is invented.
func TestHousingCallsDegradesWhenTheBasesAreUnreadableHere(t *testing.T) {
	a, housing, _, _ := stubCallsApp(t)
	housing.bonoBases = nil // the typed sentinel answers instead
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("a bases PDF this machine cannot read must not fail the crossing: %v", err)
	}
	if got, want := len(res.Calls), 3; got != want {
		t.Fatalf("the degraded crossing answers %d calls, want 3", got)
	}
	if res.Calls[0].Bases != nil {
		t.Error("the degraded bono call carries bases it could not read")
	}
	if res.Calls[0].Amount == nil || res.Calls[0].Deadline == nil {
		t.Error("the degraded bono call lost what the news publishes")
	}
	notice := *res.Meta.Notice
	for _, want := range []string{
		"Las bases del Bono no se han podido leer en esta máquina",
		pmva.BonoBasesURL,
		"la cuantía, las condiciones y el plazo",
		"con la herramienta pdftotext instalada",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("the degraded notice misses %q\nNOTICE: %s", want, notice)
		}
	}
}

// TestHousingCallsNoDOGVPublication: a day the DOGV does not publish is
// data, not a failure: the crossing answers without the DOGV part and the
// notice says so (PUB-06).
func TestHousingCallsNoDOGVPublication(t *testing.T) {
	a, _, _, dogvStub := stubCallsApp(t)
	dogvStub.day = dogv.Day{NoPublication: true}
	res, err := a.HousingCalls(context.Background(), HousingCallsQuery{})
	if err != nil {
		t.Fatalf("HousingCalls on a day without publication: %v", err)
	}
	for _, call := range res.Calls {
		if call.Kind == "dogv" {
			t.Error("a day without publication carried a dogv call anyway")
		}
	}
	if !strings.Contains(*res.Meta.Notice, "no publicó número el día") {
		t.Errorf("the notice does not say the DOGV published nothing that day: %s", *res.Meta.Notice)
	}
}

// TestHousingCallsSourceErrorsPropagate: a source that fails stops the
// crossing with its typed error, never a shorter answer.
func TestHousingCallsSourceErrorsPropagate(t *testing.T) {
	changed := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: los documentos de vivienda del Patronato ya no responden como antes.")
	// The housing source fails.
	a, housing, _, _ := stubCallsApp(t)
	housing.bonoNewsErr = changed
	if _, err := a.HousingCalls(context.Background(), HousingCallsQuery{}); !errors.Is(err, changed) {
		t.Errorf("HousingCalls with a lost news: %v, want the source_changed error", err)
	}
	// The BDNS source fails.
	a, _, grants, _ := stubCallsApp(t)
	grants.err = errs.New(errs.TypeUpstreamUnavailable, "El API de BDNS no responde bien ahora mismo.")
	if _, err := a.HousingCalls(context.Background(), HousingCallsQuery{}); err == nil {
		t.Error("a failing BDNS answered anyway")
	}
	// The DOGV source fails.
	a, _, _, dogvStub := stubCallsApp(t)
	dogvStub.err = errs.New(errs.TypeNetwork, "No hay conexión con el DOGV ahora mismo.")
	if _, err := a.HousingCalls(context.Background(), HousingCallsQuery{}); err == nil {
		t.Error("a failing DOGV answered anyway")
	}
	// A base failure that is not the unreadable sentinel stops too: a
	// changed web is a finding for a person, never a silent drop.
	a, housing, _, _ = stubCallsApp(t)
	housing.bonoBasesErr = changed
	if _, err := a.HousingCalls(context.Background(), HousingCallsQuery{}); !errors.Is(err, changed) {
		t.Errorf("HousingCalls with changed bases: %v, want the source_changed error", err)
	}
}

// TestHousingCallsOpenWindowBoundaries pins the arithmetic at the edges the
// review named: a window that ends today is still open (the published
// deadline covers the day), an inverted window is closed and decidible, and a
// BDNS grant with no published window has no computed state, exactly like the
// DOGV one (VIV-04, JD-A-006).
func TestHousingCallsOpenWindowBoundaries(t *testing.T) {
	today := "2026-12-14"
	cases := []struct {
		name     string
		from, to *string
		wantOpen bool
		wantDec  bool
	}{
		{"termina hoy", strPtr("2026-12-01"), strPtr(today), true, true},
		{"empezó ayer y termina hoy", strPtr("2026-12-13"), strPtr(today), true, true},
		{"ventana invertida", strPtr("2027-01-31"), strPtr("2026-12-01"), false, true},
		{"sin ventana publicada", nil, nil, false, false},
		{"solo fin publicado, ya pasado", nil, strPtr("2026-12-13"), false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			open, decidable := windowCovers(today, Grant{OpenFrom: c.from, OpenTo: c.to})
			if decidable != c.wantDec {
				t.Fatalf("decidable = %v, want %v", decidable, c.wantDec)
			}
			if decidable && open != c.wantOpen {
				t.Errorf("open = %v, want %v", open, c.wantOpen)
			}
		})
	}
	// A BDNS call with no published window carries no computed state in the
	// served item either, the same as the DOGV one.
	open, decidable := windowCovers(today, Grant{})
	call := housingBDNSCall(bdns.Grant{Title: "Ayudas al alquiler sin plazo publicado"}, today)
	if decidable && call.Open == nil {
		t.Errorf("a decidible call must carry its state (open=%v, decidable=%v)", open, decidable)
	}
	if !decidable && call.Open != nil {
		t.Errorf("a call with no published window served open = %v, want null", *call.Open)
	}
}

// TestHousingPromotionsCuratedDataCarriesDateAndEvidenceURL is the pin
// of the housing hard rule of AGENTS §5.1 this file holds (AGENTS names
// it): the curated promotions data (VIV-03) walks entry by entry and
// evidence by evidence, and an entry without its status_date or its at
// least one evidence URL fails here instead of being served. The fuller
// pins over the served answer live in internal/app/
// housing_promotions_test.go, and the list-vs-capture checks in
// internal/source/promociones/list_test.go.
func TestHousingPromotionsCuratedDataCarriesDateAndEvidenceURL(t *testing.T) {
	for _, entry := range promociones.Curated {
		if entry.StatusDate == "" {
			t.Errorf("the curated promotion %s carries a state (%s) without status_date: the hard rule of AGENTS §5.1 forbids serving it", entry.Slug, entry.Status)
		}
		if len(entry.Evidence) == 0 {
			t.Errorf("the curated promotion %s carries a state without evidence: the hard rule of AGENTS §5.1 forbids serving it", entry.Slug)
		}
		for i, ev := range entry.Evidence {
			if ev.URL == "" {
				t.Errorf("the evidence %d of the curated promotion %s carries no URL: the hard rule of AGENTS §5.1 forbids serving it", i, entry.Slug)
			}
		}
	}
}
