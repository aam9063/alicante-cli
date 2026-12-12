package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
)

// TestPharmaciesHandsOver: the row never serves a roster —the Colegio's notice
// forbids reusing its database— so it answers the official searcher and the
// telephone, which is the fallback ARRANQUE §15 names.
func TestPharmaciesHandsOver(t *testing.T) {
	var buf bytes.Buffer
	res := samplePharmaciesResult()
	if err := renderPharmaciesText(&buf, res); err != nil {
		t.Fatalf("renderPharmaciesText: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, app.FarmaciasURL) {
		t.Errorf("the answer must name the official searcher:\n%s", out)
	}
	if !strings.Contains(out, "[[TELEFONO_OCULTO]]") && !strings.Contains(out, app.COFPhone) {
		t.Errorf("the answer must carry a telephone to call:\n%s", out)
	}
	if !strings.Contains(out, "no permiten reutilizar") {
		t.Errorf("the answer must say why the roster is not served here:\n%s", out)
	}
	checkGolden(t, "pharmacies.txt", out)
}

// TestGoldenPharmaciesJSON pins the §6.1 envelope with the handoff.
func TestGoldenPharmaciesJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := renderPharmaciesEnvelope(&buf, samplePharmaciesResult()); err != nil {
		t.Fatalf("renderPharmaciesEnvelope: %v", err)
	}
	checkGolden(t, "pharmacies.json", buf.String())
}

// TestPharmaciesEndToEnd: `farmacias` and `pharmacies` answer the handoff with
// exit 0, and `--json` with `--jsonl` is refused.
func TestPharmaciesEndToEnd(t *testing.T) {
	for _, name := range []string{"farmacias", "pharmacies"} {
		stdout, stderr, code := runMain(name, "--json")
		if code != 0 {
			t.Fatalf("alicante %s --json: exit %d, stderr %q", name, code, stderr)
		}
		if !strings.Contains(stdout, app.FarmaciasURL) {
			t.Errorf("alicante %s: the handoff is missing from the answer", name)
		}
	}
	_, _, code := runMain("farmacias", "--json", "--jsonl")
	if code != 2 {
		t.Errorf("--json --jsonl: exit %d, want 2", code)
	}
}

// TestPharmaciesInstructionsCarryTheColegioPhone: the production use case puts
// the Colegio's telephone in the instructions the person reads.
func TestPharmaciesInstructionsCarryTheColegioPhone(t *testing.T) {
	a := app.New("0.1.0")
	res, err := a.Pharmacies(context.Background(), app.PharmaciesQuery{})
	if err != nil {
		t.Fatalf("Pharmacies: %v", err)
	}
	if !strings.Contains(res.Handoff.Instructions, app.COFPhone) {
		t.Errorf("the instructions do not carry the Colegio's telephone: %q", res.Handoff.Instructions)
	}
}

// samplePharmaciesResult builds the deterministic handoff of the goldens.
func samplePharmaciesResult() app.PharmaciesResult {
	ret := "2026-12-11T12:00:00+01:00"
	notice := "El turno de guardia lo publica el Colegio Oficial de Farmacéuticos de Alicante y sus condiciones no permiten reutilizar su base de datos, así que este programa no la copia: abre el buscador oficial o llama al Colegio."
	return app.PharmaciesResult{
		Handoff: output.Handoff{
			Required: true,
			Level:    "person",
			Methods:  []string{"web", "phone"},
			URL:      app.FarmaciasURL,
			// The golden masks the telephone the way the fixtures do: the
			// number is public, but no testdata file carries a real one.
			Instructions: "Abre el buscador oficial del Colegio, elige la localidad; si no responde, llama al [[TELEFONO_OCULTO]].",
		},
		Meta: output.Meta{
			Source:      "EXT-FARMA",
			SourceURL:   app.FarmaciasURL,
			RetrievedAt: ret,
			Attribution: "Colegio Oficial de Farmacéuticos de Alicante",
			Notice:      &notice,
		},
	}
}

var _ = json.Marshal
