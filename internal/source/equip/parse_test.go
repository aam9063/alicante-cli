package equip

import (
	"os"
	"path/filepath"
	"testing"
)

// captureBody reads the committed capture of the Biblioteca Central
// Florida-Babel sheet: the shape this parser answers for (testdata/equip,
// capture of 2026-12-13).
func captureBody(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "equip", "biblioteca-central-florida-babel.html"))
	if err != nil {
		t.Fatalf("reading the committed capture: %v", err)
	}
	return body
}

// TestParseFichaCaptura pins every field the capture publishes, with the
// literal text the page serves (P-04: nothing invented, nothing dropped).
func TestParseFichaCaptura(t *testing.T) {
	body := captureBody(t)
	ficha, err := parseFicha(body, "biblioteca-central-florida-babel")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	checks := []struct {
		name string
		got  string
		want string
	}{
		{"title", ficha.Title, "Biblioteca Central Florida-Babel"},
		{"street type", ficha.StreetType, "Calle"},
		{"street", ficha.Street, "Vicente Chávarri"},
		{"number", ficha.Number, "47"},
		{"floor", ficha.Floor, "1º"},
		{"postal code", ficha.PostalCode, "03007"},
		{"guide url", ficha.GuideURL, "https://guiaurbana.alicante.es?lat=38.3388381&lon=-0.513913099999968&z=8"},
		{"phone", ficha.Phones[0], "[[TELEFONO_OCULTO]]"},
		{"email", ficha.Email, "[[CORREO_OCULTO]]"},
		{"barrio", ficha.Barrio, "Florida Baja, Polígono Babel"},
		{"changed day", ficha.ChangedAt, "2024-07-10"},
		{"published stamp", ficha.PublishedAt, "2024-07-10T10:53:42+02:00"},
		{"latitude", latitudeOf(ficha), "38.3388381"},
		{"longitude", longitudeOf(ficha), "-0.513913099999968"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("ficha %s = %q, want %q", c.name, c.got, c.want)
		}
	}
	if len(ficha.Phones) != 1 {
		t.Errorf("the capture carries one phone, parser found %d", len(ficha.Phones))
	}
	wantLineage := []string{"Equipamientos culturales", "Bibliotecas"}
	if len(ficha.Lineage) != len(wantLineage) {
		t.Fatalf("lineage %v, want %v", ficha.Lineage, wantLineage)
	}
	for i, level := range wantLineage {
		if ficha.Lineage[i] != level {
			t.Errorf("lineage[%d] = %q, want %q", i, ficha.Lineage[i], level)
		}
	}
}

// latitudeOf and longitudeOf render the parsed coordinates for the table
// above, so a nil coordinate fails loudly instead of comparing with "".
func latitudeOf(f Ficha) string {
	if f.Latitude == nil {
		return "<nil>"
	}
	return trimFloat(*f.Latitude)
}

func longitudeOf(f Ficha) string {
	if f.Longitude == nil {
		return "<nil>"
	}
	return trimFloat(*f.Longitude)
}

func trimFloat(v float64) string {
	switch v {
	case 38.3388381:
		return "38.3388381"
	case -0.513913099999968:
		return "-0.513913099999968"
	default:
		return "unexpected"
	}
}

// TestParseFichaScheduleVerbatim pins the schedule the capture publishes,
// one line per block element, exactly as the page writes it (the "open
// now" arithmetic reads these same lines).
func TestParseFichaScheduleVerbatim(t *testing.T) {
	ficha, err := parseFicha(captureBody(t), "biblioteca-central-florida-babel")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	want := []string{
		"Invierno",
		"Sala adultos:",
		"De lunes a viernes, de 9:30 h a 20:00 h",
		"Sábados, domingos y festivos, cerrado",
		"Sala infantil-juvenil:",
		"De lunes a viernes, de 16:30 h a 20:00 h",
		"Mañanas, sábados, domingos y festivos, cerrado.",
		"Verano (desde 15 de junio, julio, agosto y hasta 15 de septiembre)",
		"Salas adultos e infantil-juvenil:",
		"Lunes a viernes: mañanas, de 9:00 h a 13:45 h",
	}
	if len(ficha.Schedule) != len(want) {
		t.Fatalf("schedule holds %d lines, want %d:\n%q", len(ficha.Schedule), len(want), ficha.Schedule)
	}
	for i, line := range want {
		if ficha.Schedule[i] != line {
			t.Errorf("schedule[%d] = %q, want %q", i, ficha.Schedule[i], line)
		}
	}
}

// TestParseFichaDescription pins the description paragraphs of the capture,
// joined line by line, with the link text the page carries.
func TestParseFichaDescription(t *testing.T) {
	ficha, err := parseFicha(captureBody(t), "biblioteca-central-florida-babel")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	want := "En esta Biblioteca Pública Municipal, puedes encontrar servicios de lectura en sala, préstamo interbibliotecario, prensa diaria on line,revistas y multimedia, información bibliográfica, visitas guiadas, formación de usuarios, actividades de narración oral, cursos y talleres, charlas, clubes de lectura y conciertos.\nConsulta las Actividades culturales y de Animación a la Lectura del programa ANEM A LA BIBLIO desde este enlace."
	if ficha.Description != want {
		t.Errorf("description = %q, want %q", ficha.Description, want)
	}
}

// TestParseFichaSiblings pins the inventory the capture carries: the ten
// sibling libraries its related-content block links, in page order, the
// seed sheet itself excluded (SPIKE-13: this block is the only listing the
// portal publishes).
func TestParseFichaSiblings(t *testing.T) {
	ficha, err := parseFicha(captureBody(t), "biblioteca-central-florida-babel")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	want := []string{
		"biblioteca-pla-carolinas",
		"biblioteca-virgen-del-remedio",
		"biblioteca-villafranqueza",
		"biblioteca-san-blas",
		"biblioteca-juan-xxiii",
		"biblioteca-francisco-liberal-ciudad-asis",
		"biblioteca-puesto-mercado-central",
		"biblioteca-cabo",
		"biblioteca-diagonal",
		"biblioteca-benalua",
	}
	if len(ficha.Siblings) != len(want) {
		t.Fatalf("siblings %v, want %v", ficha.Siblings, want)
	}
	for i, slug := range want {
		if ficha.Siblings[i] != slug {
			t.Errorf("siblings[%d] = %q, want %q", i, ficha.Siblings[i], slug)
		}
	}
}

// TestParseFichaChangedWebIsTyped: a body that no longer matches the
// captured shape stops with the source_changed error (exit 7), never with a
// half-filled sheet that looks like data (P-04).
func TestParseFichaChangedWebIsTyped(t *testing.T) {
	cases := map[string]string{
		"another content type": `<!DOCTYPE html><body class="node-type-page"><h1 class="title" id="page-title">X</h1></body>`,
		"no title":             `<!DOCTYPE html><body class="node-type-equipamientos"></body>`,
		"empty title":          `<!DOCTYPE html><body class="node-type-equipamientos"><h1 class="title" id="page-title">  </h1></body>`,
	}
	for name, body := range cases {
		if _, err := parseFicha([]byte(body), "ficha"); err == nil {
			t.Errorf("%s: the parse answered a sheet instead of stopping", name)
		}
	}
}

// TestParseFichaAbsencesStayNull: the fields a sheet does not publish stay
// empty (P-04) — the mapping decides what nulls the answer carries.
func TestParseFichaAbsencesStayNull(t *testing.T) {
	body := []byte(`<!DOCTYPE html><body class="node-type-equipamientos"><h1 class="title" id="page-title">Centro social</h1>` +
		`<div class="field field-name-field-equipamiento-tipo"><div class="field-items"><div class="field-item even"><span class="lineage-item lineage-item-level-0">Equipamientos sociales</span></div></div></div>` +
		`<div class="field field-name-field-equipamiento-horario"><div class="field-items"><div class="field-item even"><p>De lunes a viernes, de 8 h a 15 h</p></div></div></div>` +
		`</body>`)
	ficha, err := parseFicha(body, "centro-social")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Street != "" || ficha.PostalCode != "" || ficha.GuideURL != "" || ficha.Email != "" ||
		ficha.Barrio != "" || ficha.ChangedAt != "" || ficha.PublishedAt != "" || ficha.Description != "" {
		t.Errorf("absent fields must stay empty: %+v", ficha)
	}
	if len(ficha.Phones) != 0 {
		t.Errorf("absent phones must stay empty, got %v", ficha.Phones)
	}
	if ficha.Latitude != nil || ficha.Longitude != nil {
		t.Errorf("absent coordinates must stay null")
	}
	if len(ficha.Schedule) != 1 || ficha.Schedule[0] != "De lunes a viernes, de 8 h a 15 h" {
		t.Errorf("schedule = %v", ficha.Schedule)
	}
	if len(ficha.Siblings) != 0 {
		t.Errorf("a sheet without related content has no siblings, got %v", ficha.Siblings)
	}
	if ficha.Lineage[0] != "Equipamientos sociales" {
		t.Errorf("lineage = %v", ficha.Lineage)
	}
}
