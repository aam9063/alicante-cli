package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/incidencias"
)

// incMadrid builds a Madrid time without depending on the machine zone.
func incMadrid(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.FixedZone("CET", 3600))
}

// incidenciasStub is the in-memory stand-in of the incidencias source the
// use-case tests use; it records how many times it was asked to fetch.
type incidenciasStub struct {
	page  incidencias.Page
	err   error
	fetch int
}

func (s *incidenciasStub) Fetch(_ context.Context, _ incidencias.Query) (incidencias.Page, error) {
	s.fetch++
	if s.err != nil {
		return incidencias.Page{}, s.err
	}
	return s.page, nil
}

// sampleIncidenciasPage mirrors the capture: the five channels of the
// general list, the three of the concessionaries and the form link, each
// as the sheet publishes it (the capture masks the phones with
// [[TELEFONO_OCULTO]]).
func sampleIncidenciasPage() incidencias.Page {
	return incidencias.Page{
		General: []incidencias.Channel{
			{
				Text:  "A través del siguiente FORMULARIO .",
				Links: []incidencias.Link{{Label: "FORMULARIO", URL: "https://www.alicante.es/es/formularios/formulario-avisos-incidencias-y-solicitud-informacion"}},
			},
			{Text: "A través de las redes sociales SAIC ."},
			{
				Text:   "A través del Servicio de Atención Telefónica 010 - [[TELEFONO_OCULTO]] .",
				Phones: []string{"[[TELEFONO_OCULTO]]"},
			},
			{Text: "Presencialmente con cita previa en las Oficinas de Atención Ciudadana (OAC) , con modelo de Instancia General del Ayuntamiento."},
			{Text: "A través de la Sede Electrónica ."},
		},
		Concessionaries: []incidencias.Channel{
			{Text: "Aguas de Alicante: Tel. [[TELEFONO_OCULTO]] / www.aguasdealicante.es/contacta", Phones: []string{"[[TELEFONO_OCULTO]]"}},
			{Text: "Limpieza Pública 'Tú haces Alicante': Whatsapp [[TELEFONO_OCULTO]] / Tel. [[TELEFONO_OCULTO]] / https://tuhacesalicante.com", Phones: []string{"[[TELEFONO_OCULTO]]", "[[TELEFONO_OCULTO]]"}},
			{Text: "Tratamiento contra plagas Mancomunidad de l'Alacantí: Tel. [[TELEFONO_OCULTO]] / http://www.mancomunidad-alacanti.org/denuncias/", Phones: []string{"[[TELEFONO_OCULTO]]"}},
		},
		FormURL:     "https://www.alicante.es/es/formularios/formulario-avisos-incidencias-y-solicitud-informacion",
		RetrievedAt: incMadrid(2026, time.December, 14),
	}
}

// newIncidenciasStubApp builds an App whose incidencias source is the stub,
// with a fixed clock so the freshness age is observable.
func newIncidenciasStubApp(t *testing.T, s *incidenciasStub, now time.Time) *App {
	t.Helper()
	return New("0.1.0",
		WithClock(func() time.Time { return now }),
		WithReportIssueSource(s),
	)
}

// TestReportIssueServesThePublishedChannels: the answer carries the
// channels in the page's own order and grouped only as the page groups
// them (the general list, then the concessionaries), each channel with its
// published links and phones and nothing more (P-04, ENV-03 L3).
func TestReportIssueServesThePublishedChannels(t *testing.T) {
	s := &incidenciasStub{page: sampleIncidenciasPage()}
	a := newIncidenciasStubApp(t, s, incMadrid(2026, time.December, 14).Add(2*time.Minute))

	res, err := a.ReportIssue(context.Background(), ReportIssueQuery{})
	if err != nil {
		t.Fatalf("ReportIssue: %v", err)
	}
	if s.fetch != 1 {
		t.Errorf("the source was fetched %d times, want one polite read (P-06)", s.fetch)
	}
	if len(res.Channels) != 5 {
		t.Fatalf("the general list carries %d channels, want 5", len(res.Channels))
	}
	if len(res.Concessionaries) != 3 {
		t.Fatalf("the concessionaries' list carries %d channels, want 3", len(res.Concessionaries))
	}
	if res.Channels[0].Group != ReportGroupGeneral || res.Channels[4].Group != ReportGroupGeneral {
		t.Errorf("the general channels carry groups %q and %q, want general", res.Channels[0].Group, res.Channels[4].Group)
	}
	if res.Concessionaries[0].Group != ReportGroupConcessionaries {
		t.Errorf("the concessionary channel carries group %q, want concesionarias", res.Concessionaries[0].Group)
	}
	if res.Channels[0].Text != "A través del siguiente FORMULARIO ." {
		t.Errorf("first channel text %q, want the published wording verbatim", res.Channels[0].Text)
	}
	if res.Channels[0].Kind != "channel" || res.Channels[0].Source != "SRC-INC" {
		t.Errorf("channel identity %q / %q, want channel / SRC-INC", res.Channels[0].Kind, res.Channels[0].Source)
	}
	if res.Channels[0].ID != "canal-general-1" || res.Concessionaries[2].ID != "canal-concesionarias-3" {
		t.Errorf("channel ids %q and %q, want the page-order identifiers", res.Channels[0].ID, res.Concessionaries[2].ID)
	}
	if links := res.Concessionaries[1].Links; len(links) != 0 {
		t.Errorf("the cleaning channel carries %d links, the stub carries no links: the capture DOES publish one for this channel, pinned by the parser tests and the golden", len(links))
	}
	if phones := res.Channels[2].Phones; len(phones) != 1 || phones[0] != "[[TELEFONO_OCULTO]]" {
		t.Errorf("the 010 channel carries %v, want the published phone piece", phones)
	}
	if phones := res.Concessionaries[1].Phones; len(phones) != 2 {
		t.Errorf("the cleaning channel carries %d phones, want the two the sheet publishes", len(phones))
	}
}

// TestReportIssueServesTheHandoffOfThePublishedForm: the handoff names the
// form link the sheet publishes, asks no identification (level low), the
// methods are the ways of presenting the sheet itself publishes, and the
// instructions say the notice is the person's and this program sends
// nothing (P-03, ENV-03).
func TestReportIssueServesTheHandoffOfThePublishedForm(t *testing.T) {
	s := &incidenciasStub{page: sampleIncidenciasPage()}
	a := newIncidenciasStubApp(t, s, incMadrid(2026, time.December, 14).Add(2*time.Minute))

	res, err := a.ReportIssue(context.Background(), ReportIssueQuery{})
	if err != nil {
		t.Fatalf("ReportIssue: %v", err)
	}
	h := res.Handoff
	if !h.Required {
		t.Error("the handoff must be required: presenting the notice is a write the person does")
	}
	if h.Level != output.LevelLow {
		t.Errorf("handoff level %q, want low: no identification is needed to send a notice", h.Level)
	}
	if h.URL != "https://www.alicante.es/es/formularios/formulario-avisos-incidencias-y-solicitud-informacion" {
		t.Errorf("handoff url %q, want the link the sheet publishes for the form", h.URL)
	}
	for _, method := range []string{"web", "social", "phone", "in-person"} {
		found := false
		for _, m := range h.Methods {
			if m == method {
				found = true
			}
		}
		if !found {
			t.Errorf("handoff methods %v miss the published way %q", h.Methods, method)
		}
	}
	if !strings.Contains(h.Instructions, "Este aviso es tuyo") {
		t.Errorf("the instructions %q do not say the notice is the person's", h.Instructions)
	}
	if !strings.Contains(h.Instructions, "no envía nada") {
		t.Errorf("the instructions %q do not say this program sends nothing", h.Instructions)
	}
	if !strings.Contains(h.Instructions, "concesionarias") {
		t.Errorf("the instructions %q do not name the concessionaries", h.Instructions)
	}
}

// TestReportIssueMetaNamesTheSourceAndTheLimits: the meta carries the
// inventory identifier, the sheet served (not the dead node URL), the
// attribution and the notice with the four standing facts (P-05).
func TestReportIssueMetaNamesTheSourceAndTheLimits(t *testing.T) {
	s := &incidenciasStub{page: sampleIncidenciasPage()}
	a := newIncidenciasStubApp(t, s, incMadrid(2026, time.December, 14).Add(2*time.Minute))

	res, err := a.ReportIssue(context.Background(), ReportIssueQuery{})
	if err != nil {
		t.Fatalf("ReportIssue: %v", err)
	}
	if res.Meta.Source != "SRC-INC" {
		t.Errorf("meta source %q, want SRC-INC", res.Meta.Source)
	}
	if res.Meta.SourceURL != "https://www.alicante.es/es/tramites/avisos-incidencias-y-solicitud-informacion" {
		t.Errorf("meta source_url %q, want the sheet served (L2: the node 301s to it)", res.Meta.SourceURL)
	}
	if res.Meta.Attribution != "Ayuntamiento de Alicante" {
		t.Errorf("attribution %q", res.Meta.Attribution)
	}
	if res.Meta.Notice == nil {
		t.Fatal("the meta carries no notice")
	}
	notice := *res.Meta.Notice
	for _, want := range []string{
		"escritura",
		"no envía nada",
		"no un catálogo de incidencias por calle ni por tipo",
		"propias condiciones",
		"/es/node/8136",
		"301",
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("the notice does not carry %q: %q", want, notice)
		}
	}
	if res.Meta.AgeSeconds == nil || *res.Meta.AgeSeconds != 120 {
		t.Errorf("age %v, want 120 from the fixed clock (P-08)", res.Meta.AgeSeconds)
	}
}

// TestReportIssueMissingSourceIsAnInternalFailure: an app without the
// source wired answers the internal failure instead of panicking.
func TestReportIssueMissingSourceIsAnInternalFailure(t *testing.T) {
	a := New("0.1.0", WithClock(func() time.Time { return incMadrid(2026, time.December, 14) }))
	a.incidencias = nil
	_, err := a.ReportIssue(context.Background(), ReportIssueQuery{})
	if err == nil {
		t.Fatal("an app without the source must fail")
	}
	assertErrType(t, err, errs.TypeInternal)
}
