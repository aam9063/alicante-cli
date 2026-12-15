package depweb

import (
	"strings"
	"testing"
)

// TestParseFichaMonteTossal pins the fields the Monte Tossal capture
// publishes (P-04): title, published type, address parts, the schedule
// field with its link to the hours news, and the coordinates the Guía
// Urbana link carries. The capture publishes no «Lugar y forma de reserva»
// sentence, so the online flag stays null.
func TestParseFichaMonteTossal(t *testing.T) {
	ficha, err := parseFicha(capture(t, "complejo-piscinas-monte-tossal-jose-antonio-chicoy.html"),
		"complejo-piscinas-monte-tossal-jose-antonio-chicoy")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Title != `Complejo de Piscinas Monte Tossal "José Antonio Chicoy"` {
		t.Errorf("title %q", ficha.Title)
	}
	if ficha.Kind != "Piscinas" {
		t.Errorf("kind %q, want Piscinas", ficha.Kind)
	}
	if ficha.KindPath != "Instalaciones deportivas › Piscinas" {
		t.Errorf("kind path %q", ficha.KindPath)
	}
	if ficha.StreetType != "Calle" || ficha.Street != "Foguerer Romeu Zarandieta" || ficha.Number != "2" || ficha.PostalCode != "03005" {
		t.Errorf("address %q %q %q %q", ficha.StreetType, ficha.Street, ficha.Number, ficha.PostalCode)
	}
	if ficha.Address != "Calle Foguerer Romeu Zarandieta 2, 03005" {
		t.Errorf("address %q", ficha.Address)
	}
	if ficha.GuideURL != "https://guiaurbana.alicante.es?lat=38.3555228183233&lon=-0.493429899215698&z=8" {
		t.Errorf("guide url %q", ficha.GuideURL)
	}
	if ficha.Latitude == nil || *ficha.Latitude != 38.3555228183233 {
		t.Errorf("latitude %v", ficha.Latitude)
	}
	if ficha.Longitude == nil || *ficha.Longitude != -0.493429899215698 {
		t.Errorf("longitude %v", ficha.Longitude)
	}
	wantSchedule := []string{
		"El horario de baño libre se indica en el siguiente enlace: Horario Baño Libre Piscinas Municipales de Alicante",
	}
	if len(ficha.Schedule) != len(wantSchedule) || ficha.Schedule[0] != wantSchedule[0] {
		t.Errorf("schedule %q, want %q", ficha.Schedule, wantSchedule)
	}
	if ficha.ScheduleURL != "https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4" {
		t.Errorf("schedule url %q", ficha.ScheduleURL)
	}
	if ficha.ReservableOnline != nil {
		t.Errorf("reservable online %v, want nil (the capture says nothing about reservations)", *ficha.ReservableOnline)
	}
	if ficha.ReservationText != "" {
		t.Errorf("reservation text %q, want empty", ficha.ReservationText)
	}
}

// TestParseFichaElCabo pins the reservation sentence the El Cabo capture
// publishes: reservations happen at the offices of the Concejalía, so the
// page itself answers that there is no online reservation.
func TestParseFichaElCabo(t *testing.T) {
	ficha, err := parseFicha(capture(t, "campo-futbol-cabo.html"), "campo-futbol-cabo")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Title != "Campo de Fútbol El Cabo" {
		t.Errorf("title %q", ficha.Title)
	}
	if ficha.Kind != "Campos de fútbol" {
		t.Errorf("kind %q", ficha.Kind)
	}
	if ficha.Street != "Palangre" || ficha.Number != "11" || ficha.PostalCode != "03540" || ficha.StreetType != "Calle" {
		t.Errorf("address %q %q %q %q", ficha.StreetType, ficha.Street, ficha.Number, ficha.PostalCode)
	}
	want := "Lugar y forma de reserva: En las Oficinas de la Concejalía de Deportes de Alicante."
	if ficha.ReservationText != want {
		t.Errorf("reservation text %q, want %q", ficha.ReservationText, want)
	}
	if ficha.ReservableOnline == nil || *ficha.ReservableOnline {
		t.Errorf("reservable online %v, want false (the page says the offices)", ficha.ReservableOnline)
	}
}

// TestParseFichaCarolinas pins a polideportivo: address with street and
// postal code and no number quirk, reservation at the offices too.
func TestParseFichaCarolinas(t *testing.T) {
	ficha, err := parseFicha(capture(t, "polideportivo-carolinas.html"), "polideportivo-carolinas")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Title != "Polideportivo Carolinas" {
		t.Errorf("title %q", ficha.Title)
	}
	if ficha.Kind != "Polideportivos" {
		t.Errorf("kind %q", ficha.Kind)
	}
	if ficha.Address != "Calle Pascual de la Mata 1, 03012" {
		t.Errorf("address %q", ficha.Address)
	}
	if ficha.ReservableOnline == nil || *ficha.ReservableOnline {
		t.Errorf("reservable online %v, want false", ficha.ReservableOnline)
	}
	if len(ficha.Schedule) != 1 || ficha.Schedule[0] != "A consultar en la instalación o en las oficinas de la Concejalía." {
		t.Errorf("schedule %q", ficha.Schedule)
	}
}

// TestParseFichaFortuny pins the s/n street: the capture carries no number
// field and the street already says «s/n», so the composed address keeps
// the parts the page publishes, verbatim (P-04).
func TestParseFichaFortuny(t *testing.T) {
	ficha, err := parseFicha(capture(t, "campo-futbol-divina-pastora-sandra-panos.html"),
		"campo-futbol-divina-pastora-sandra-panos")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Street != "Fortuny, s/n" || ficha.Number != "" {
		t.Errorf("street %q number %q", ficha.Street, ficha.Number)
	}
	if ficha.Address != "Calle Fortuny, s/n, 03009" {
		t.Errorf("address %q", ficha.Address)
	}
}

// TestParseFichaTecnificacion pins the multi-lineage type field: the page
// publishes several taxonomy paths and the kind is the most specific leaf
// of the last path, with the full last path beside it. This sheet carries
// no schedule field and no reservation sentence.
func TestParseFichaTecnificacion(t *testing.T) {
	ficha, err := parseFicha(capture(t, "centro-tecnificacion-alicante.html"), "centro-tecnificacion-alicante")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Kind != "Pabellones deportivos" {
		t.Errorf("kind %q", ficha.Kind)
	}
	if ficha.KindPath != "Instalaciones deportivas › Pabellones deportivos" {
		t.Errorf("kind path %q", ficha.KindPath)
	}
	if ficha.Street != "C/ Foguerer Gilabert Davó. S/N" || ficha.PostalCode != "03005" {
		t.Errorf("street %q cp %q", ficha.Street, ficha.PostalCode)
	}
	if len(ficha.Schedule) != 0 {
		t.Errorf("schedule %q, want none (the capture has no horario field)", ficha.Schedule)
	}
	if ficha.ReservableOnline != nil {
		t.Errorf("reservable online %v, want nil", *ficha.ReservableOnline)
	}
}

// TestParseFichaZonaPlaya pins the zona deportiva of the beach: type
// «Equipamientos singulares», no schedule field, no reservation sentence.
func TestParseFichaZonaPlaya(t *testing.T) {
	ficha, err := parseFicha(capture(t, "zona-deportiva-playa-san-juan.html"), "zona-deportiva-playa-san-juan")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Kind != "Equipamientos singulares" {
		t.Errorf("kind %q", ficha.Kind)
	}
	if ficha.Address != "Avenida Av. de Niza 25, 03540" {
		t.Errorf("address %q", ficha.Address)
	}
	if len(ficha.Schedule) != 0 {
		t.Errorf("schedule %q, want none", ficha.Schedule)
	}
	if ficha.ReservableOnline != nil {
		t.Errorf("reservable online %v, want nil", *ficha.ReservableOnline)
	}
}

// TestParseFichaViaParque pins the pool whose horario field links the news
// piece with a relative link shape and whose street has no number.
func TestParseFichaViaParque(t *testing.T) {
	ficha, err := parseFicha(capture(t, "piscina-municipal-parque.html"), "piscina-municipal-parque")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Title != "Piscina Municipal Vía Parque" {
		t.Errorf("title %q", ficha.Title)
	}
	if ficha.Address != "Avenida Unicef, 03009" {
		t.Errorf("address %q", ficha.Address)
	}
	if ficha.ScheduleURL != "https://www.alicante.es/es/noticias/horario-bano-libre-piscinas-municipales-4" {
		t.Errorf("schedule url %q", ficha.ScheduleURL)
	}
}

// TestParseFichaEstadio pins the estadio sheet: the schedule field carries
// the season text with the effective period the page writes.
func TestParseFichaEstadio(t *testing.T) {
	ficha, err := parseFicha(capture(t, "estadio-atletismo-joaquin-villar.html"), "estadio-atletismo-joaquin-villar")
	if err != nil {
		t.Fatalf("parseFicha: %v", err)
	}
	if ficha.Kind != "Estadios de atletismo" {
		t.Errorf("kind %q", ficha.Kind)
	}
	if len(ficha.Schedule) == 0 {
		t.Fatal("the estadio capture carries a schedule field")
	}
	if !strings.Contains(ficha.Schedule[0], "1 de octubre") && !strings.Contains(strings.Join(ficha.Schedule, " "), "1 de octubre") {
		t.Errorf("schedule %q does not carry the published season period", ficha.Schedule)
	}
}

// TestParseEveryCommittedFicha parses the 27 committed facility sheets: a
// capture that stops parsing is a shape change this package must know
// about, not a silent hole in the inventory.
func TestParseEveryCommittedFicha(t *testing.T) {
	for _, slug := range []string{
		"campo-futbol-cabo",
		"campo-futbol-divina-pastora-sandra-panos",
		"campo-futbol-virgen-del-remedio-luis-gomez",
		"centro-tecnificacion-alicante",
		"ciudad-deportiva-antonio-solana",
		"ciudad-deportiva-antonio-valls",
		"complejo-piscinas-monte-tossal-jose-antonio-chicoy",
		"dependencia-atencion-al-publico-actividades-municipales-y-deporte-escolar",
		"estadio-atletismo-joaquin-villar",
		"oficina-central-concejalia-deportes",
		"pabellon-ciudad-jardin-nacho-novoa",
		"pabellon-municipal-central-pitiu-rochel",
		"pabellon-municipal-florida-babel-vicente-crespo",
		"pabellon-municipal-rafael-pastor-mico",
		"piscina-municipal-luis-asensi-antigua-cochera-tranvias",
		"piscina-municipal-parque",
		"polideportivo-carolinas",
		"polideportivo-del-garbinet",
		"polideportivo-florida-babel",
		"polideportivo-juan-antonio-samaranch-cross",
		"polideportivo-monte-tossal-antiguo-hipodromo",
		"polideportivo-parque",
		"polideportivo-ruben-berenguer-ayala-albufereta",
		"polideportivo-san-blas",
		"polideportivo-tombola",
		"polideportivo-virgen-del-carmen-justo-hidalgo",
		"zona-deportiva-playa-san-juan",
	} {
		ficha, err := parseFicha(capture(t, slug+".html"), slug)
		if err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if ficha.Title == "" || ficha.Kind == "" {
			t.Errorf("%s: parsed without title or kind (%q, %q)", slug, ficha.Title, ficha.Kind)
		}
		if ficha.Address == "" {
			t.Errorf("%s: parsed without an address", slug)
		}
	}
}

// TestParseFichaNeverCarriesContactTokens pins the no-contact-fields rule:
// the captures keep the institutional phones and e-mails scrubbed, and the
// fields this package composes itself carry no scrub token. The verbatim
// schedule lines are the exception the page itself writes: the offices
// publish their request e-mail inside the horario text, and P-04 keeps the
// line as the capture carries it.
func TestParseFichaNeverCarriesContactTokens(t *testing.T) {
	for _, name := range []string{
		"complejo-piscinas-monte-tossal-jose-antonio-chicoy.html",
		"campo-futbol-cabo.html",
		"oficina-central-concejalia-deportes.html",
		"dependencia-atencion-al-publico-actividades-municipales-y-deporte-escolar.html",
		"estadio-atletismo-joaquin-villar.html",
	} {
		ficha, err := parseFicha(capture(t, name), strings.TrimSuffix(name, ".html"))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if strings.Contains(ficha.ReservationText, "[[") {
			t.Errorf("%s: reservation text carries a scrub token: %q", name, ficha.ReservationText)
		}
		if ficha.GuideURL != "" && strings.Contains(ficha.GuideURL, "[[") {
			t.Errorf("%s: guide url carries a scrub token", name)
		}
	}
}

// TestParseFichaChangedShape stops with source_changed when the body is no
// longer a facility sheet: a changed web is a finding, never a shorter
// answer (P-04).
func TestParseFichaChangedShape(t *testing.T) {
	if _, err := parseFicha([]byte("<html><body>otra cosa</body></html>"), "campo-futbol-cabo"); err == nil {
		t.Fatal("a foreign body must stop with source_changed")
	}
}

// TestParseGuide pins the listing: the 27 facility sheets the guide links,
// with the titles the rows publish, the guide itself never among them.
func TestParseGuide(t *testing.T) {
	guide, err := parseGuide(capture(t, "guia-deportes.html"))
	if err != nil {
		t.Fatalf("parseGuide: %v", err)
	}
	if len(guide) != 27 {
		t.Fatalf("the guide lists %d fichas, want 27", len(guide))
	}
	bySlug := map[string]GuideEntry{}
	for _, e := range guide {
		if e.Slug == "deportes" {
			t.Errorf("the guide lists itself: %v", e)
		}
		bySlug[e.Slug] = e
	}
	if got := bySlug["campo-futbol-cabo"].Title; got != "Campo de Fútbol El Cabo" {
		t.Errorf("el cabo title %q", got)
	}
	if got := bySlug["polideportivo-carolinas"].Title; got != "Polideportivo Carolinas" {
		t.Errorf("carolinas title %q", got)
	}
	if _, ok := bySlug["complejo-piscinas-monte-tossal-jose-antonio-chicoy"]; !ok {
		t.Error("the guide does not list the Monte Tossal complex")
	}
}

// TestParseGuideChangedShape stops with source_changed when the listing is
// gone.
func TestParseGuideChangedShape(t *testing.T) {
	if _, err := parseGuide([]byte("<html><body>sin listado</body></html>")); err == nil {
		t.Fatal("a foreign body must stop with source_changed")
	}
}
