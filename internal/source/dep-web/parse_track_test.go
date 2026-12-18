package depweb

// The tests of the athletics track (DEP-09) parse the committed captures of
// testdata/dep-pista (the stadium sheet, the usage protocol PDF and the
// contents page) without any network: the PDF text comes out of the repo's
// own engine (internal/pdftext), never a pdftotext binary.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// trackCapture reads one committed capture of testdata/dep-pista.
func trackCapture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "dep-pista", name))
	if err != nil {
		t.Fatalf("reading the committed capture %s: %v", name, err)
	}
	return body
}

// extractTrackProtocol reads the committed protocol PDF with the repo's
// own engine: the text the parser gets is what a fetch would give it.
func extractTrackProtocol(t *testing.T) *pdftext.Extraction {
	t.Helper()
	body := trackCapture(t, "protocolo-uso.pdf")
	ex, err := pdftext.Extract(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("pdftext.Extract on the committed protocol: %v", err)
	}
	return ex
}

// TestParseTrackFichaServesTheCapture: the sheet publishes the address, the
// general schedule with its period, the 13-7-2026 notice and the three
// links of the «Más información» field.
func TestParseTrackFichaServesTheCapture(t *testing.T) {
	ficha, err := parseTrackFicha(trackCapture(t, "ficha-estadio.html"), "estadio-atletismo-joaquin-villar")
	if err != nil {
		t.Fatalf("parseTrackFicha: %v", err)
	}
	if ficha.Title != `Estadio de Atletismo "Joaquín Villar"` {
		t.Errorf("Title = %q", ficha.Title)
	}
	if ficha.Address != "Calle Hondón de las Nieves" {
		// The sheet publishes the street type and the street, and no number
		// nor postal code: the composed line is what it publishes, nothing
		// more (P-04).
		t.Errorf("Address = %q", ficha.Address)
	}
	if len(ficha.Schedule) < 5 {
		t.Fatalf("Schedule = %d lines, want the published schedule", len(ficha.Schedule))
	}
	joined := strings.Join(ficha.Schedule, " | ")
	if !strings.Contains(joined, "De lunes a domingo de 8:15h a 14:15h") ||
		!strings.Contains(joined, "De lunes a jueves de 15:30h a 17:15h y de 18:45h a 21:45h") ||
		!strings.Contains(joined, "Viernes de 15:30h a 21:45") {
		t.Errorf("Schedule does not carry the three published ranges: %q", joined)
	}
	if ficha.Period == nil {
		t.Fatal("Period = nil, want the general period the sheet writes")
	}
	if ficha.Period.Kind != "general" {
		t.Errorf("Period.Kind = %q, want general", ficha.Period.Kind)
	}
	if ficha.Period.From != "--10-01" || ficha.Period.To != "--06-15" {
		t.Errorf("Period = %s → %s, want --10-01 → --06-15 (the sheet publishes no year)", ficha.Period.From, ficha.Period.To)
	}
	if len(ficha.Aviso) == 0 {
		t.Fatal("Aviso is empty, want the published users notice")
	}
	aviso := strings.Join(ficha.Aviso, " | ")
	if !strings.Contains(aviso, "AVISO IMPORTANTE") ||
		!strings.Contains(aviso, "Identificación a la entrada") ||
		!strings.Contains(aviso, "El aforo máximo del gimnasio será de 24 personas") {
		t.Errorf("Aviso misses the published contents: %q", aviso)
	}
	if ficha.AvisoDate != "2026-07-13" {
		t.Errorf("AvisoDate = %q, want 2026-07-13 (the date the notice itself writes)", ficha.AvisoDate)
	}
	if ficha.ProtocolURL != "https://www.alicante.es/sites/default/files/documentos/202601/protocolo_de_uso_del_estadio_de_atletismo_joaquin_villar_de_alicante.pdf" {
		t.Errorf("ProtocolURL = %q", ficha.ProtocolURL)
	}
	if ficha.SignupURL != "https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes" {
		t.Errorf("SignupURL = %q", ficha.SignupURL)
	}
	if ficha.PurchaseURL != "https://w2.alicante.es/ciudadano/home.php" {
		t.Errorf("PurchaseURL = %q", ficha.PurchaseURL)
	}
	if ficha.UpdatedAt != "2026-07-04" {
		t.Errorf("UpdatedAt = %q, want the og:updated_time day of the capture", ficha.UpdatedAt)
	}
	// The sheet carries no contact field: the package never emits one.
	if strings.Contains(aviso, "@") {
		t.Errorf("Aviso carries an e-mail address outside the capture tokens: %q", aviso)
	}
}

// TestParseTrackFichaRejectsAChangedWeb: a body that stops being a facility
// sheet is the source_changed error, never a half-filled sheet.
func TestParseTrackFichaRejectsAChangedWeb(t *testing.T) {
	if _, err := parseTrackFicha([]byte("<html><body>otra cosa</body></html>"), "estadio-atletismo-joaquin-villar"); err == nil {
		t.Fatal("a foreign body parsed without error, want source_changed")
	}
}

// TestParseTrackContentsServesTheCapture: the short contents page points at
// the sheet, the reglamento, the ordenanza and the sign-up trámite.
func TestParseTrackContentsServesTheCapture(t *testing.T) {
	c, err := parseTrackContents(trackCapture(t, "pista-contenidos.html"))
	if err != nil {
		t.Fatalf("parseTrackContents: %v", err)
	}
	if c.Title != "Pista de Atletismo" {
		t.Errorf("Title = %q", c.Title)
	}
	joined := strings.Join(c.Summary, " | ")
	if !strings.Contains(joined, "Estadio de Atletismo Joaquín villar") {
		t.Errorf("Summary misses the published body: %q", joined)
	}
	if len(c.Links) < 4 {
		t.Fatalf("Links = %d, want the published related links", len(c.Links))
	}
	want := map[string]string{
		"https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar":                            "Estadio Municipal de Atletismo Joaquín Villar",
		"https://www.alicante.es/sites/default/files/documentos/202201/reglamento-instal-deport-municip.pdf":   "Reglamento de uso de las instalaciones deportivas municipales del Ayuntamiento de Alicante",
		"https://www.alicante.es/es/normativa/precio-publico-utilizacion-instalaciones-deportivas-municipales": "Ordenanza reguladora de precios públicos",
		"https://www.alicante.es/es/tramites/tramite-alta-como-usuario-registrado-concejalia-deportes":         "Trámite de Alta como usuario registrado en la Concejalía de Deportes",
	}
	for _, l := range c.Links {
		w, ok := want[l.URL]
		if !ok {
			continue
		}
		if l.Label != w {
			t.Errorf("link %s label = %q, want %q", l.URL, l.Label, w)
		}
		delete(want, l.URL)
	}
	for url := range want {
		t.Errorf("the contents page does not carry the link %s", url)
	}
	if c.UpdatedAt != "2025-05-20" {
		t.Errorf("UpdatedAt = %q, want the og:updated_time day of the capture", c.UpdatedAt)
	}
}

// TestParseTrackProtocolServesTheCapture: the protocol PDF text read with
// the repo's own engine carries the prices, the expiry, the bonifications,
// the ten in-person sign-up points, the entities note, the rules and the
// protocol date.
func TestParseTrackProtocolServesTheCapture(t *testing.T) {
	ex := extractTrackProtocol(t)
	p, err := parseTrackProtocol(ex.Text, ex.Engine, string(ex.Quality))
	if err != nil {
		t.Fatalf("parseTrackProtocol: %v", err)
	}
	if !strings.Contains(p.Title, "PROTOCOLO DE USO DEL ESTADIO DE ATLETISMO JOAQUÍN VILLAR") {
		t.Errorf("Title = %q", p.Title)
	}
	if p.EffectiveDate != "2026-04-01" {
		t.Errorf("EffectiveDate = %q, want 2026-04-01 («a partir del 1 de abril de 2026»)", p.EffectiveDate)
	}
	if p.EntryPrice == nil || *p.EntryPrice != 2.35 {
		t.Fatalf("EntryPrice = %v, want 2.35", p.EntryPrice)
	}
	wantAbonos := []TrackAbono{{Uses: 5, Price: 9.60}, {Uses: 10, Price: 18.15}, {Uses: 20, Price: 33.40}, {Uses: 30, Price: 48.65}}
	if len(p.Abonos) != len(wantAbonos) {
		t.Fatalf("Abonos = %d, want %d", len(p.Abonos), len(wantAbonos))
	}
	for i, w := range wantAbonos {
		if p.Abonos[i] != w {
			t.Errorf("Abonos[%d] = %+v, want %+v", i, p.Abonos[i], w)
		}
	}
	if p.ExpiryMonths == nil || *p.ExpiryMonths != 9 {
		t.Fatalf("ExpiryMonths = %v, want 9", p.ExpiryMonths)
	}
	var bonus50, bonus100 *TrackBonus
	for i := range p.Bonuses {
		switch p.Bonuses[i].Percent {
		case 50:
			if bonus50 == nil || p.Bonuses[i].Who == "individuos" {
				bonus50 = &p.Bonuses[i]
			}
		case 100:
			if bonus100 == nil || p.Bonuses[i].Who == "individuos" {
				bonus100 = &p.Bonuses[i]
			}
		}
	}
	if bonus50 == nil || bonus100 == nil {
		t.Fatalf("Bonuses = %+v, want one 50%% and one 100%%", p.Bonuses)
	}
	c50 := strings.Join(bonus50.Conditions, " | ")
	for _, want := range []string{"menores de 26 años", "mayores de 63 años", "discapacidad física o psíquica superior o igual al 33%", "familias numerosas"} {
		if !strings.Contains(c50, want) {
			t.Errorf("the 50%% bonification misses %q: %q", want, c50)
		}
	}
	c100 := strings.Join(bonus100.Conditions, " | ")
	for _, want := range []string{"Deportistas de Élite", "Alto Nivel", "Plan ADO"} {
		if !strings.Contains(c100, want) {
			t.Errorf("the 100%% bonification misses %q: %q", want, c100)
		}
	}
	if len(p.SignupPoints) != 10 {
		t.Fatalf("SignupPoints = %d, want the ten in-person points of the capture", len(p.SignupPoints))
	}
	if !strings.Contains(p.SignupPoints[0], `Estadio de Atletismo "Joaquín Villar"`) {
		t.Errorf("SignupPoints[0] = %q", p.SignupPoints[0])
	}
	if !strings.Contains(p.SignupPoints[9], "Campo de Fútbol El Cabo") {
		t.Errorf("SignupPoints[9] = %q", p.SignupPoints[9])
	}
	if p.EntitiesNote == "" || !strings.Contains(p.EntitiesNote, "Las entidades no pueden utilizar la plataforma de compra de entradas en línea") {
		t.Errorf("EntitiesNote = %q", p.EntitiesNote)
	}
	if len(p.TrackRules) < 15 {
		t.Fatalf("TrackRules = %d items, want the fifteen letters of the capture", len(p.TrackRules))
	}
	joined := strings.Join(p.TrackRules, " | ")
	for _, want := range []string{"sentido contrario a las agujas del reloj", "CALLES 1 y 2: entrenamiento de velocidad", "prohibido el uso de patines, bicicletas"} {
		if !strings.Contains(joined, want) {
			t.Errorf("TrackRules miss %q", want)
		}
	}
	if len(p.GymUsers) < 5 {
		t.Fatalf("GymUsers = %d, want the five reserved profiles of the capture", len(p.GymUsers))
	}
	if len(p.GymRules) < 12 {
		t.Fatalf("GymRules = %d items, want the twelve letters of the capture", len(p.GymRules))
	}
	gym := strings.Join(p.GymRules, " | ")
	for _, want := range []string{"No se permite el acceso a menores de 16 años", "Es obligatorio traer una toalla", "El tiempo de uso individual de la sala es de dos horas"} {
		if !strings.Contains(gym, want) {
			t.Errorf("GymRules miss %q", gym)
		}
	}
	if len(p.GymNotes) < 2 {
		t.Fatalf("GymNotes = %d, want the groups-over-8 and the capacity paragraphs", len(p.GymNotes))
	}
	notes := strings.Join(p.GymNotes, " | ")
	if !strings.Contains(notes, "más de 8 personas") || !strings.Contains(notes, "El aforo máximo del gimnasio será de 24 personas") {
		t.Errorf("GymNotes miss the published limits: %q", notes)
	}
	// No e-mail of the PDF text reaches the served shape: the token of
	// scripts/scan_pii.sh replaces it.
	everywhere := p.Title + p.EntitiesNote + c50 + c100 + notes + joined + strings.Join(p.GymUsers, " ")
	if strings.Contains(everywhere, "@") {
		t.Errorf("the parsed protocol carries an e-mail address outside the capture token: %q", everywhere)
	}
}

// TestParseTrackProtocolRejectsATextlessPDF: a protocol without a text layer
// is a changed web, never an empty ticket list that looks like data.
func TestParseTrackProtocolRejectsATextlessPDF(t *testing.T) {
	if _, err := parseTrackProtocol("una foto escaneada sin capa de texto", "engine", "ok"); err == nil {
		t.Fatal("a text-less body parsed without error, want source_changed")
	}
}

// TestAvisoDateOfNeverInventsAYear: a notice that names no year gets no
// date; the day the portal last touched the page is not the day the notice
// was written (P-04).
func TestAvisoDateOfNeverInventsAYear(t *testing.T) {
	withYear := avisoDateOf("a partir del 13 de julio de 2026", "2026-07-04T11:54:27+02:00")
	if withYear != "2026-07-13" {
		t.Errorf("notice with year = %q, want 2026-07-13", withYear)
	}
	yearless := avisoDateOf("a partir del 13 de julio", "2026-07-04T11:54:27+02:00")
	if yearless != "" {
		t.Errorf("yearless notice = %q, want empty: no year is invented", yearless)
	}
}

// TestParseTrackProtocolIsLayoutIndependent: the two engines of
// internal/pdftext lay the text out differently (the external pdftotext
// keeps the lines of the PDF, the Go reader puts one token per line, and
// the Go reader also spaces the colon of the tariff). The parse must give
// the same protocol from both shapes: a machine without pdftotext serves
// the same answer, so no test of this package needs the binary (AGENTS.md
// 5.1: un test con PDF debe pasar sin pdftotext).
func TestParseTrackProtocolIsLayoutIndependent(t *testing.T) {
	ex := extractTrackProtocol(t)
	oneLine, err := parseTrackProtocol(ex.Text, ex.Engine, string(ex.Quality))
	if err != nil {
		t.Fatalf("parseTrackProtocol (engine layout): %v", err)
	}
	tokens := strings.ReplaceAll(ex.Text, " ", "\n ")
	goShape, err := parseTrackProtocol(tokens, ex.Engine, string(ex.Quality))
	if err != nil {
		t.Fatalf("parseTrackProtocol (token-per-line layout): %v", err)
	}
	if goShape.Title != oneLine.Title || goShape.EffectiveDate != oneLine.EffectiveDate {
		t.Errorf("title/date differ: %q %q vs %q %q", goShape.Title, goShape.EffectiveDate, oneLine.Title, oneLine.EffectiveDate)
	}
	if len(goShape.Uses) != len(oneLine.Uses) || len(goShape.Users) != len(oneLine.Users) ||
		len(goShape.Access) != len(oneLine.Access) || len(goShape.SignupPoints) != len(oneLine.SignupPoints) ||
		len(goShape.TrackRules) != len(oneLine.TrackRules) || len(goShape.GymRules) != len(oneLine.GymRules) {
		t.Errorf("counts differ: uses %d/%d users %d/%d access %d/%d signup %d/%d track %d/%d gym %d/%d",
			len(goShape.Uses), len(oneLine.Uses), len(goShape.Users), len(oneLine.Users),
			len(goShape.Access), len(oneLine.Access), len(goShape.SignupPoints), len(oneLine.SignupPoints),
			len(goShape.TrackRules), len(oneLine.TrackRules), len(goShape.GymRules), len(oneLine.GymRules))
	}
	if goShape.EntryPrice == nil || oneLine.EntryPrice == nil || *goShape.EntryPrice != *oneLine.EntryPrice {
		t.Errorf("entry price differs: %v vs %v", goShape.EntryPrice, oneLine.EntryPrice)
	}
	if len(goShape.Abonos) != len(oneLine.Abonos) {
		t.Errorf("abonos differ: %d vs %d", len(goShape.Abonos), len(oneLine.Abonos))
	}
}
