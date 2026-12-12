package app

import (
	"context"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
)

// This file answers `pharmacies` (FARMA-01) as a handoff: the Colegio
// publishes the duty roster through its own API, and its legal notice forbids
// extracting and reusing that database without its consent, so this program
// neither reads nor serves it. It gives the official searcher and the
// Colegio's telephone, which is what the charter asks for when the source is
// not reusable (ARRANQUE §15, FARMA-01).

// FarmaciasURL is the Colegio's own duty searcher: the page a person opens to
// see the guard, with the same data the Colegio publishes for that purpose.
const FarmaciasURL = "https://cofalicante.com/farmacias-de-guardia/"

// COFPhone is the Colegio's telephone, published on its own site
// (`tel:+34965123123` on https://cofalicante.com/, read on 2026-12-11): the
// number a person can call when the searcher does not answer.
const COFPhone = "965 123 123"

// PharmaciesQuery is the query of `pharmacies` (§5.1). The flags exist so the
// command answers the same question as the searcher; none of them is applied
// here, because the data is not this program's to serve.
type PharmaciesQuery struct {
	// Date is --date: the day the person is asking about.
	Date string
	// Zone is --zone: the municipality or postal code asked.
	Zone string
	// Near is --near: a street, which needs the callejero (another source).
	Near string
}

// PharmaciesResult holds the handoff and the meta of the answer (§6.1).
type PharmaciesResult struct {
	Handoff output.Handoff
	Meta    output.Meta
}

// pharmaciesNotice is the sentence the answer carries: why the data is not
// served here, and that the searcher is the Colegio's.
var pharmaciesNotice = "El turno de guardia lo publica el Colegio Oficial de Farmacéuticos de Alicante y sus condiciones no permiten reutilizar su base de datos, así que este programa no la copia: abre el buscador oficial o llama al Colegio."

// Pharmacies answers where the duty roster is, never what it says.
func (a *App) Pharmacies(ctx context.Context, q PharmaciesQuery) (PharmaciesResult, error) {
	_ = ctx
	instructions := "Abre el buscador oficial del Colegio, elige la localidad"
	if q.Date != "" {
		instructions += " y la fecha " + q.Date
	}
	if q.Zone != "" {
		instructions += " (zona pedida: " + q.Zone + ")"
	}
	instructions += "; si no responde, llama al " + COFPhone + "."
	if q.Near != "" {
		instructions += " Para buscar por calle hace falta el callejero oficial, que este programa todavía no integra."
	}
	meta := output.Meta{
		Source:      "EXT-FARMA",
		SourceURL:   FarmaciasURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: "Colegio Oficial de Farmacéuticos de Alicante",
		Notice:      &pharmaciesNotice,
	}
	meta = meta.WithAge(a.now())
	return PharmaciesResult{
		Handoff: output.Handoff{
			Required:     true,
			Level:        "person",
			Methods:      []string{"web", "phone"},
			URL:          FarmaciasURL,
			Instructions: instructions,
		},
		Meta: meta,
	}, nil
}
