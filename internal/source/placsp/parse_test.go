package placsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureBytes is the derived capture the repository keeps
// (testdata/publicaciones/placsp/licitaciones.fixture.atom.txt): the channel
// header plus six real entries — five of other órganos from the truncated
// copy the owner provided on 2026-12-12, and the real entry of the
// Ayuntamiento de Alicante (69/26) from the complete copy of the same
// channel snapshot he downloaded afterwards. Nothing is derived any more:
// the emisor criterion is pinned by the real entry (the provenance comment
// inside the file says what came from each copy).
func fixtureBytes(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "publicaciones", "placsp", "licitaciones.fixture.atom.txt"))
	if err != nil {
		t.Fatalf("reading the derived capture: %v", err)
	}
	return body
}

// TestFixtureIsACaptureNotAHandWrittenFeed pins the derivation rule (CONT-01
// hard constraint): the fixture carries the real feed namespaces, the real
// channel header and six entries, and its comment says what came from each
// copy of the feed.
func TestFixtureIsACaptureNotAHandWrittenFeed(t *testing.T) {
	body := string(fixtureBytes(t))
	for _, want := range []string{
		`xmlns="http://www.w3.org/2005/Atom"`,
		`xmlns:cac-place-ext="urn:dgpe:names:draft:codice-place-ext:schema:xsd:CommonAggregateComponents-2"`,
		`<link href="https://contrataciondelestado.es/sindicacion/sindicacion_643/licitacionesPerfilesContratanteCompleto3.atom" rel="self"/>`,
		`rel="next"`,
		`<at:deleted-entry `,
		"Captura derivada (CONT-01 T1/T2, 2026-12-12)",
		"entrada real del Ayuntamiento de Alicante (69/26",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the derived capture misses %q", want)
		}
	}
	if got := strings.Count(body, "<entry>"); got != 6 {
		t.Errorf("the derived capture carries %d entries, want 6 (5 foreign + the real Alicante one)", got)
	}
}

// TestParseFeedReadsTheRealShape parses the derived capture: six entries are
// read, each with the fields §6 (S6) normalizes, byte for byte what the feed
// publishes.
func TestParseFeedReadsTheRealShape(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(parsed.entries) != 6 {
		t.Fatalf("entries %d, want 6", len(parsed.entries))
	}
	if parsed.channelUpdated == "" || parsed.nextURL == "" {
		t.Fatalf("channel header incomplete: updated %q next %q", parsed.channelUpdated, parsed.nextURL)
	}
	// The first real entry of the capture: Pleno del Ayuntamiento de Chillón.
	e := parsed.entries[0]
	if e.id != "https://contrataciondelestado.es/sindicacion/licitacionesPerfilContratante/21097736" {
		t.Errorf("id %q", e.id)
	}
	if e.expediente != "349/2026-2" {
		t.Errorf("expediente %q", e.expediente)
	}
	if e.status != "PUB" {
		t.Errorf("status %q", e.status)
	}
	if e.typeCode != "50" {
		t.Errorf("typeCode %q, want the TypeCode the feed publishes", e.typeCode)
	}
	if e.budgetAmount != "37290" || e.currency != "EUR" {
		t.Errorf("budget %q %q, want the TaxExclusiveAmount, the presupuesto base de licitación the source itself summarises", e.budgetAmount, e.currency)
	}
	if e.url != "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=N38uqWP0pBri0Kd8%2Brcp6w%3D%3D" {
		t.Errorf("url %q", e.url)
	}
	if !strings.HasPrefix(e.publishedAt, "2026-12-11T19:50:09") {
		t.Errorf("publishedAt %q", e.publishedAt)
	}
	if e.deadlineDate == nil || *e.deadlineDate != "2026-12-18" || e.deadlineTime == nil || *e.deadlineTime != "13:00:00" {
		t.Fatalf("deadline %v/%v, want the TenderSubmissionDeadlinePeriod of the capture", e.deadlineDate, e.deadlineTime)
	}
	if !strings.HasPrefix(e.title, "el arrendamiento") {
		t.Errorf("title %q is not the entry title trimmed", e.title)
	}
	if e.organ != "Pleno del Ayuntamiento de Chill\u00c3\u00b3n" { // la captura lleva el texto del canal con la codificación doble de la página servida
		t.Errorf("organ %q", e.organ)
	}
	if e.dir3 != "L01130381" {
		t.Errorf("dir3 %q, want the órgano's own DIR3, not its parents'", e.dir3)
	}
}

// TestParseFeedPinsTheRealAlicanteEntry (S5): the emisor criterion is no
// longer pinned by a derivation — the capture carries the real entry of the
// Ayuntamiento, byte for byte as the complete copy of the channel publishes
// it. Its DIR3 is the órgano's own, never a parent's, and its fields are the
// ones the feed really carries (69/26, RES, type 2, 42510.69 EUR).
func TestParseFeedPinsTheRealAlicanteEntry(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	for _, e := range parsed.entries {
		if e.expediente != "69/26" {
			continue
		}
		if e.id != "https://contrataciondelestado.es/sindicacion/licitacionesPerfilContratante/20067846" {
			t.Errorf("id %q", e.id)
		}
		if e.status != "RES" {
			t.Errorf("status %q, want RES as the feed publishes", e.status)
		}
		if e.typeCode != "2" {
			t.Errorf("typeCode %q, want the TypeCode the feed publishes", e.typeCode)
		}
		if e.budgetAmount != "42510.69" || e.currency != "EUR" {
			t.Errorf("budget %q %q, want the TaxExclusiveAmount, the presupuesto base de licitación the source itself summarises", e.budgetAmount, e.currency)
		}
		if e.organ != "Junta de Gobierno Local del Ayuntamiento de Alicante" {
			t.Errorf("organ %q, want the published name untouched", e.organ)
		}
		if e.dir3 != "L01030149" {
			t.Errorf("dir3 %q, want the órgano's own DIR3, not a parent's", e.dir3)
		}
		if !strings.HasPrefix(e.publishedAt, "2026-12-11T14:10:14") {
			t.Errorf("publishedAt %q", e.publishedAt)
		}
		if e.deadlineDate == nil || *e.deadlineDate != "2026-08-31" || e.deadlineTime == nil || *e.deadlineTime != "13:00:00" {
			t.Fatalf("deadline %v/%v, want the TenderSubmissionDeadlinePeriod of the entry", e.deadlineDate, e.deadlineTime)
		}
		if e.url != "https://contrataciondelestado.es/wps/poc?uri=deeplink:detalle_licitacion&idEvl=Ylxvkifs5wQ4NavIWzMcHA%3D%3D" {
			t.Errorf("url %q", e.url)
		}
		if !strings.HasPrefix(e.title, "Servicio transporte discrecional de autobús") {
			t.Errorf("title %q is not the entry title trimmed", e.title)
		}
		return
	}
	t.Fatal("the real Alicante entry 69/26 is not in the parsed capture")
}

// TestParseFeedKeepsEveryStateAndTypeInTheCapture: the six real entries
// cover the states (PUB, EV, ADJ, RES) and types (1, 2, 3, 50) the page of
// 2026-12-12 really shows (L5); none is invented.
func TestParseFeedKeepsEveryStateAndTypeInTheCapture(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	states := map[string]bool{}
	types := map[string]bool{}
	for _, e := range parsed.entries {
		states[e.status] = true
		types[e.typeCode] = true
	}
	for _, want := range []string{"PUB", "EV", "ADJ", "RES"} {
		if !states[want] {
			t.Errorf("state %s is not in the parsed capture", want)
		}
	}
	for _, want := range []string{"1", "2", "3", "50"} {
		if !types[want] {
			t.Errorf("type %s is not in the parsed capture", want)
		}
	}
}

// TestParseFeedRejectsAnUnexpectedShape: a body that is not the documented
// feed stops with source_changed, never a guess (S11).
func TestParseFeedRejectsAnUnexpectedShape(t *testing.T) {
	for _, body := range []string{"", "<html>anti-bot</html>", "<?xml version=\"1.0\"?><otro/>"} {
		if _, err := parseFeed([]byte(body)); err == nil {
			t.Errorf("parseFeed(%q) answered without error", body)
		}
	}
}

// TestParseFeedRequiresTheEntryFields (S6): an entry without id, title,
// expediente, status or link is a shape the source no longer documents.
func TestParseFeedRequiresTheEntryFields(t *testing.T) {
	base := `<feed xmlns="http://www.w3.org/2005/Atom"><updated>2026-12-11T20:25:53.571+01:00</updated>
	<entry><id>https://x/1</id><link href="https://x/a"/><title>t</title><updated>2026-12-11T19:50:09.841+01:00</updated>
	<ContractFolderStatus><ContractFolderID>349/2026-2</ContractFolderID><ContractFolderStatusCode>PUB</ContractFolderStatusCode></ContractFolderStatus></entry></feed>`
	if _, err := parseFeed([]byte(base)); err != nil {
		t.Fatalf("the complete entry must parse: %v", err)
	}
	for _, cut := range []string{"<id>https://x/1</id>", "<title>t</title>", "<updated>2026-12-11T19:50:09.841+01:00</updated>", "<ContractFolderID>349/2026-2</ContractFolderID>", "<ContractFolderStatusCode>PUB</ContractFolderStatusCode>", "<link href=\"https://x/a\"/>"} {
		body := strings.Replace(base, cut, "", 1)
		if _, err := parseFeed([]byte(body)); err == nil {
			t.Errorf("the entry without %s parsed without error", cut)
		}
	}
}

// TestParseFeedSkipsTheTombstone: the channel header carries at:deleted-entry
// elements (the ANUL shape of the capture); they are not entries and never
// become tenders.
func TestParseFeedSkipsTheTombstone(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if len(parsed.entries) != 6 {
		t.Fatalf("the tombstone became an entry: %d entries", len(parsed.entries))
	}
}

// TestDeadlineComesOnlyFromTheSubmissionPeriod: the entries carry several
// periods (DocumentAvailabilityPeriod, ParticipationRequestReceptionPeriod);
// the deadline of the licitación is only TenderSubmissionDeadlinePeriod.
func TestDeadlineComesOnlyFromTheSubmissionPeriod(t *testing.T) {
	parsed, err := parseFeed(fixtureBytes(t))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	// First entry: DocumentAvailabilityPeriod and
	// TenderSubmissionDeadlinePeriod both end 2026-12-18 13:00:00 — equal in
	// the capture. Third real entry (13831/2026): the submission period ends
	// 2026-12-28, the availability period 2026-12-28 too; the EV entry
	// (2026/ETSAE0921/00001111E) ends its submission period 2026-12-21, so a
	// wrong element would answer 2026-10-30.
	for _, e := range parsed.entries {
		if e.expediente == "2026/ETSAE0921/00001111E" {
			if e.deadlineDate == nil || *e.deadlineDate != "2026-12-21" || e.deadlineTime == nil || *e.deadlineTime != "09:00:00" {
				t.Fatalf("deadline %v/%v, want the submission period 2026-12-21 09:00:00", e.deadlineDate, e.deadlineTime)
			}
		}
	}
}
