package cli

import (
	"bytes"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
)

// sampleBulletinBopResult is one BOP reference as `bulletin bop` serves it: the
// norm, its bulletin number and date, and the notice that says where it came
// from and that the BOP itself is not listed (PUB-02 S2, S5).
func sampleBulletinBopResult() app.BulletinResult {
	at := time.Date(2026, 12, 13, 9, 0, 0, 0, time.FixedZone("CET", 3600))
	number := "227"
	issuer := "Ayuntamiento de Alicante"
	kind := "ordenanza_fiscal"
	notice := "El BOP no se lista en origen: su robots.txt prohíbe las rutas del BOP y el portal responde 403 sin identificación. Este comando sirve las referencias al BOP que el propio Ayuntamiento publica en su normativa (número y fecha de cada norma). Los anuncios completos se consultan en el portal del BOP."
	return app.BulletinResult{
		Entries: []model.BulletinEntry{{
			Base: model.Base{
				ID:          "bop-normativa-90",
				Source:      "SRC-NORMA",
				SourceURL:   "https://www.alicante.es/es/normativa/impuesto-bienes-inmuebles",
				RetrievedAt: at,
			},
			Bulletin: model.BulletinBOP,
			Number:   &number,
			Date:     model.NewDate(2026, 11, 27),
			Issuer:   &issuer,
			Title:    "Impuesto sobre bienes inmuebles",
			Kind:     &kind,
			URL:      "https://www.alicante.es/sites/default/files/documentos/202611/modif-ordenanza-ibi-2026.pdf",
		}},
		Meta: output.Meta{
			Source:      "SRC-NORMA",
			SourceURL:   "https://www.alicante.es/es/normativa/impuesto-bienes-inmuebles",
			RetrievedAt: at.Format(time.RFC3339),
			Attribution: "Ayuntamiento de Alicante",
			Notice:      &notice,
		}.WithAge(at),
	}
}

// TestGoldenBulletinBopText pins the readable BOP answer: the header, the norm
// with its bulletin number and date, and the notice in the footer.
func TestGoldenBulletinBopText(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinTextOf(&buf, boletinLabel("bop"), boletinAPILabel("bop"), boletinEmptyWord("bop"), sampleBulletinBopResult()); err != nil {
		t.Fatalf("renderBulletinTextOf: %v", err)
	}
	checkGolden(t, "bulletin-bop.txt", buf.String())
}

// TestGoldenBulletinBopJSON pins the envelope of the BOP answer.
func TestGoldenBulletinBopJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderBulletinEnvelope(&buf, sampleBulletinBopResult()); err != nil {
		t.Fatalf("renderBulletinEnvelope: %v", err)
	}
	checkGolden(t, "bulletin-bop.json", buf.String())
}
