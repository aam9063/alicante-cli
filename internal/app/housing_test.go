package app

import (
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
	"github.com/aam9063/alicante-cli/internal/source/pmva"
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
	read := func(name string) []byte {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "vivienda", name))
		if err != nil {
			t.Fatalf("reading the committed capture %s: %v", name, err)
		}
		return body
	}
	programmes := read("alquiler-viviendas-sociales.html")
	census := read("censo-solicitud-inscripcion.html")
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
