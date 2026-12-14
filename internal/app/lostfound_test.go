package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/source/perdidos"
)

// lostFoundPage is the page the fake source serves: the parts the capture
// publishes, byte for byte, so the test pins the composition and the
// verbatim procedure (P-04), not the parser (the parser has its own
// tests).
var lostFoundPage = perdidos.Page{
	Title: "Objetos perdidos",
	Procedure: []string{
		"Si usted ha encontrado algún objeto perdido debe entregarlo a cualquiera de nuestros Agentes.",
		"En caso de pérdida, le será enviado por correo o recibirá aviso. Si algún objeto que debido a su tamaño no pudiera serle enviado por correo, se le enviará una carta comunicándole el hallazgo a su dirección.",
		"Si los documentos que aparezcan son de fácil envío, los recibirá por correo ordinario en su domicilio.",
		"Si usted no reside en Alicante, el hallazgo le será enviado a la Policía Local de la localidad que figure en sus documentos para que se los entreguen.",
		"Si usted es extranjero o reside fuera de España, el hallazgo se enviará a la oficina consular de su país en Alicante o ciudad a la que corresponda por nuestra demarcación.",
		"En breve dispondremos de un portal on line para realizar consultas.",
	},
	Hours: []string{
		"Atención presencial en las oficinas: 8:00 h. a 13:30 h.",
		"SÁBADOS, DOMINGOS Y FESTIVOS CERRADO.",
	},
	Office:               "Oficina situada en Avda. D. Julián Besteiro nº 15 (Edificio Jefatura Policía Local)",
	OnlineQueryAnnounced: lostFoundTrue(),
	PublishedAt:          "2023-04-05T16:26:58+02:00",
	ChangedAt:            "2023-04-05",
	RetrievedAt:          time.Date(2026, 12, 13, 12, 0, 0, 0, time.FixedZone("CET", 3600)),
}

// fakeLostFoundSource stands in for the perdidos client.
type fakeLostFoundSource struct {
	fetches int
	page    perdidos.Page
}

func (f *fakeLostFoundSource) Fetch(context.Context, perdidos.Query) (perdidos.Page, error) {
	f.fetches++
	if f.page.Office != "" {
		return f.page, nil
	}
	return lostFoundPage, nil
}

// lostFoundTestApp builds an app with the fake page source and a fixed
// clock.
func lostFoundTestApp(t *testing.T) *App {
	t.Helper()
	fixed := time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600))
	return New("test",
		WithLostFoundSource(&fakeLostFoundSource{}),
		WithClock(func() time.Time { return fixed }),
	)
}

// TestLostFoundServesTheProcedureVerbatim: the procedure, the hours and
// the office travel as the page publishes them, one item per published
// paragraph (P-04).
func TestLostFoundServesTheProcedureVerbatim(t *testing.T) {
	a := lostFoundTestApp(t)
	res, err := a.LostFound(context.Background(), LostFoundQuery{})
	if err != nil {
		t.Fatalf("LostFound: %v", err)
	}
	ans := res.Answer
	if ans.Source != "SRC-PERDIDOS" {
		t.Errorf("source %q, want SRC-PERDIDOS", ans.Source)
	}
	if ans.SourceURL != perdidos.PageURL {
		t.Errorf("source_url %q, want the canonical page (P-05)", ans.SourceURL)
	}
	if len(ans.Procedure) != len(lostFoundPage.Procedure) {
		t.Fatalf("procedure %d paragraphs, want %d", len(ans.Procedure), len(lostFoundPage.Procedure))
	}
	for i, p := range lostFoundPage.Procedure {
		if ans.Procedure[i] != p {
			t.Errorf("procedure %d %q, want %q", i, ans.Procedure[i], p)
		}
	}
	if len(ans.Hours) != 2 || ans.Hours[0] != lostFoundPage.Hours[0] || ans.Hours[1] != lostFoundPage.Hours[1] {
		t.Errorf("hours %v, want the published lines verbatim", ans.Hours)
	}
	if ans.Office != lostFoundPage.Office {
		t.Errorf("office %q, want the published line verbatim", ans.Office)
	}
	if ans.OnlineQueryAnnounced == nil || !*ans.OnlineQueryAnnounced {
		t.Error("the page announces the online portal: the fact must be true (L5)")
	}
	if res.Meta.PublishedAt == nil || *res.Meta.PublishedAt != "2023-04-05T16:26:58+02:00" {
		t.Errorf("meta published_at %v, want the page's own stamp", res.Meta.PublishedAt)
	}
	if res.Meta.Attribution != attribution {
		t.Errorf("attribution %q, want %q", res.Meta.Attribution, attribution)
	}
}

// TestLostFoundAnnouncementIsAFactNotAnOffer: the answer and the notice
// report what the page announces, and never present the online query as
// available (L5).
func TestLostFoundAnnouncementIsAFactNotAnOffer(t *testing.T) {
	a := lostFoundTestApp(t)
	res, err := a.LostFound(context.Background(), LostFoundQuery{})
	if err != nil {
		t.Fatalf("LostFound: %v", err)
	}
	notice := *res.Meta.Notice
	if !strings.Contains(notice, "La página anuncia") {
		t.Errorf("notice %q does not report the announcement as a fact about the page", notice)
	}
	if !strings.Contains(notice, "hoy no existe ninguna consulta de objetos perdidos en línea") {
		t.Errorf("notice %q does not say the query does not exist", notice)
	}
	for _, forbidden := range []string{"puedes consultar", "disponible en", "consulta en línea disponible"} {
		if strings.Contains(notice, forbidden) {
			t.Errorf("notice %q presents the query as available (%q)", notice, forbidden)
		}
	}
	for _, absence := range []string{"teléfono propio", "tasas"} {
		if !strings.Contains(notice, absence) {
			t.Errorf("notice %q does not say the page publishes no %s", notice, absence)
		}
	}
}

// lostFoundTrue is the pointer form the announcement fact carries: the field
// is tri-state (true announced, null the page says nothing), so a fixture
// cannot spell it as a bare bool.
func lostFoundTrue() *bool { v := true; return &v }

// TestLostFoundWithoutTheAnnouncementSaysSo: a page that publishes no
// announcement at all is served with the fact unset and a notice that says it
// — the day the service may have arrived — instead of the announced branch
// or a refusal (L5).
func TestLostFoundWithoutTheAnnouncementSaysSo(t *testing.T) {
	page := lostFoundPage
	page.OnlineQueryAnnounced = nil
	a := New("test",
		WithLostFoundSource(&fakeLostFoundSource{page: page}),
		WithClock(func() time.Time { return time.Date(2026, 12, 13, 12, 1, 0, 0, time.FixedZone("CET", 3600)) }),
	)
	res, err := a.LostFound(context.Background(), LostFoundQuery{})
	if err != nil {
		t.Fatalf("LostFound: %v", err)
	}
	if res.Answer.OnlineQueryAnnounced != nil {
		t.Errorf("online announcement %v, want nil", *res.Answer.OnlineQueryAnnounced)
	}
	if res.Meta.Notice == nil || !strings.Contains(*res.Meta.Notice, LostFoundOnlineUnpublishedNotice) {
		got := ""
		if res.Meta.Notice != nil {
			got = *res.Meta.Notice
		}
		t.Errorf("the notice does not say the page publishes no announcement: %q", got)
	}
}
