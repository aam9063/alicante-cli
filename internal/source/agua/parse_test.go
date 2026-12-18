package agua

import (
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureBody reads the committed capture of the page the way it arrived
// from the concession holder (anonymised, testdata/agua/README.md).
func captureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "agua", "cortes-programados.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseServesTheThreePublishedThings: the article publishes the
// introductory text, the ArcGIS dashboard link and the emergency phone,
// each exactly as the page writes it (P-04). The capture masks the phone
// with [[TELEFONO_OCULTO]], so the test checks the shape, not the digits.
func TestParseServesTheThreePublishedThings(t *testing.T) {
	page, err := parsePage(captureBody(t), fixedStamp)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if page.DashboardURL != "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a" {
		t.Errorf("dashboard URL %q, want the link the button publishes", page.DashboardURL)
	}
	if page.Phone != "[[TELEFONO_OCULTO]]" {
		t.Errorf("phone %q, want whatever the emergency paragraph publishes, verbatim", page.Phone)
	}
	wantIntro := "Agradecemos tu comprensión por las molestias que los cortes de suministro pueden ocasionarte A continuación, encontrarás información de todas esas interrupciones en el servicio necesarias para realizar mantenimiento o reparaciones imprescindibles en la red de distribución."
	if page.Intro != wantIntro {
		t.Errorf("intro %q, want the heading and the introductory paragraph as the page writes them", page.Intro)
	}
}

// TestParseLeavesThePortalScriptOut: the article carries a portal <script>
// with jQuery that is not content (L5): none of the served fields may carry
// it, and the parse serves the paragraphs instead of the block.
func TestParseLeavesThePortalScriptOut(t *testing.T) {
	page, err := parsePage(captureBody(t), fixedStamp)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	for name, field := range map[string]string{"intro": page.Intro, "phone": page.Phone, "dashboard": page.DashboardURL} {
		for _, marker := range []string{"$(window)", "jQuery", "<script", "console.log", "sharethis"} {
			if strings.Contains(field, marker) {
				t.Errorf("served %s carries portal scripting (marker %q): %q", name, marker, field)
			}
		}
	}
}

// TestParseStampsTheFetchMoment: the freshness fields travel with the page.
func TestParseStampsTheFetchMoment(t *testing.T) {
	page, err := parsePage(captureBody(t), fixedStamp)
	if err != nil {
		t.Fatalf("parsePage: %v", err)
	}
	if !page.RetrievedAt.Equal(fixedStamp) {
		t.Errorf("RetrievedAt %v, want the fetch moment the caller stamps", page.RetrievedAt)
	}
}

// TestParseStopsWhenTheShapeIsLost: a page that loses the article, the
// button, the emergency paragraph or the heading stops with source_changed
// instead of serving a partial answer (P-04).
func TestParseStopsWhenTheShapeIsLost(t *testing.T) {
	full := string(captureBody(t))
	for _, tc := range []struct {
		name   string
		mutate func(string) string
		detail string
	}{
		{
			name: "no article",
			mutate: func(s string) string {
				return strings.Replace(s, `data-analytics-asset-title="Cortes Programados Links"`, `data-analytics-asset-title="Otra cosa"`, 1)
			},
		},
		{
			name: "no button",
			mutate: func(s string) string {
				return strings.Replace(s, "https://amaem.maps.arcgis.com/apps/dashboards/6e9803356d1348df8f2a62c04f33cc9a", "https://www.aguasdealicante.es/otra-pagina", 1)
			},
		},
		{
			name: "no emergency phone",
			mutate: func(s string) string {
				return strings.Replace(s, "teléfono de averías e incidencias", "teléfono comercial", 1)
			},
		},
		{
			name: "no heading",
			mutate: func(s string) string {
				s = strings.Replace(s, "<h2 style=\"text-align: center;\">", "<p style=\"text-align: center;\">", 1)
				return strings.Replace(s, "</h2>", "</p>", 1)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parsePage([]byte(tc.mutate(full)), fixedStamp)
			if err == nil {
				t.Fatal("a page that lost the documented shape must stop the parse")
			}
			assertSourceChanged(t, err)
		})
	}
}

// TestParseStopsWhenTheEmergencyParagraphGrowsAnotherColon: the phone is
// read after the paragraph's last colon, so a paragraph that gains another
// colon (a mail, a second datum) must stop the parse instead of serving that
// text as the phone (JD-A-003).
func TestParseStopsWhenTheEmergencyParagraphGrowsAnotherColon(t *testing.T) {
	body := string(captureBody(t))
	// The published paragraph closes with the masked number in a <strong>;
	// the rewrite adds a second colon and a mail after it, the shape a page
	// grows when it publishes more than the phone.
	broken := strings.Replace(body, "[[TELEFONO_OCULTO]].</strong>", "[[TELEFONO_OCULTO]]. Avisos también por correo: avisos@ejemplo.invalid</strong>", 1)
	if broken == body {
		t.Fatal("the capture changed: the emergency paragraph the test rewrites is no longer there")
	}
	_, err := parsePage([]byte(broken), time.Unix(0, 0).UTC())
	if err == nil {
		t.Fatal("the parse served a phone paragraph that grew another colon")
	}
	assertErrs(t, err, errs.TypeSourceChanged)
}
