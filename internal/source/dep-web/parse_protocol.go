package depweb

// This file turns the text layer of the usage protocol PDF (DEP-09) into
// its raw shape: the prices of the entry and the abonos with their expiry,
// the bonifications with their published conditions, the ten in-person
// sign-up points, the note about the entities and the track and gym rules,
// all verbatim from the text the repo's own engine extracts
// (internal/pdftext — never a pdftotext binary). A text that stops matching
// the capture stops with the source_changed error (P-04): half a tariff is
// never an answer. The e-mail addresses the PDF text carries are replaced
// with the capture token of scripts/scan_pii.sh before anything is served:
// the package never emits a contact field (owner's decision 2026-12-15).

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TrackAbono is one abono of the protocol: its number of uses and its
// price, exactly as the tariff writes them.
type TrackAbono struct {
	Uses  int
	Price float64
}

// TrackBonus is one bonification of the protocol: its percentage, whom it
// addresses and the conditions the protocol publishes, verbatim. The
// conditions are what the source writes; eligibility is never concluded
// here (S4).
type TrackBonus struct {
	Percent    int
	Who        string
	Conditions []string
}

// TrackProtocol is the protocol PDF in its raw shape: the identity of the
// file the answer cites and the published facts. Nothing here names a
// person.
type TrackProtocol struct {
	// Title is the first line of the document, verbatim («PROTOCOLO DE
	// USO … A PARTIR DEL 1 DE ABRIL DE 2026.»).
	Title string
	// EffectiveDate is the AAAA-MM-DD day the title names.
	EffectiveDate string
	// EntryPrice is the price of the single-use entry, in euros.
	EntryPrice *float64
	// Abonos are the multi-use abonos of the tariff, ordered by uses.
	Abonos []TrackAbono
	// ExpiryMonths is the expiry the tariff gives the abonos (9), in
	// months; nil when the text names none.
	ExpiryMonths *int
	// Bonuses are the bonifications of the protocol, in page order.
	Bonuses []TrackBonus
	// SignupPoints are the ten in-person sign-up points, in page order.
	SignupPoints []string
	// EntitiesNote is the sentence about the entities: they do not use
	// the online purchase platform.
	EntitiesNote string
	// Uses are the authorized uses of §1.1, sentence by sentence.
	Uses []string
	// Users are the §1.2 user paragraphs, verbatim.
	Users []string
	// Access is §3.1: how a person enters once the entry or abono is
	// bought, verbatim.
	Access []string
	// TrackRules is §4.1: the intro and the rules of the track, one item
	// per published letter, verbatim.
	TrackRulesIntro string
	TrackRules      []string
	// GymUsers, GymNotes and GymRules are §4.2: the reserved profiles,
	// the group and capacity paragraphs, and the rules, verbatim.
	GymUsers []string
	GymNotes []string
	GymRules []string
	// Engine and Quality are the extraction marks of the PDF text the client
	// records with the fetch (the answer does not serve them).
	Engine  string
	Quality string
	// SHA256 is the identity of the PDF file the answer cites;
	// SourceURL, RetrievedAt, Stale and FromCache are the freshness data
	// of the fetch (P-08).
	SHA256      string
	SourceURL   string
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// emailLike is the shape of an e-mail address in the PDF text. It is
// replaced with the capture token before parsing, so no contact field
// reaches a struct (owner's decision 2026-12-15, scripts/scan_pii.sh).
var emailLike = regexp.MustCompile(`[\w.+-]+@[\w.-]+\.[A-Za-z]{2,}`)

// contactToken is the token the captures use for a scrubbed institutional
// e-mail (scripts/scan_pii.sh).
const contactToken = "[[CORREO_OCULTO]]"

// Zero-width and hard-space characters the PDF text layer carries.
var pdfNoise = strings.NewReplacer(
	"\u00a0", " ", // no-break space
	"\u200b", "", // zero-width space (the list markers carry it)
	"\ufeff", "", // zero-width no-break space
	"\r", " ",
)

// protocolSectionMarkers are the headings the parser anchors the sections
// on: a text that loses one of them is a changed protocol (P-04).
var protocolSectionMarkers = []string{
	"4.1 Uso de la Pista de Atletismo.",
	"4.2 Uso del Gimnasio.",
	"Puntos de Tramitación:",
	"Documentación requerida para darse de alta:",
	"Bonificación del 50% a las personas empadronadas",
	"Bonificación del 100% a las personas empadronadas",
	"La condición de la edad será acreditada",
	"Se aplicará una bonificación del 50% a los abonos adquiridos por clubes",
	"Las entidades no pueden utilizar la plataforma de compra de entradas en línea",
	"3.1 Cómo acceder a la instalación",
	"3.2 Horario de usos:",
	"El uso del gimnasio de musculación del Estadio de Atletismo Joaquín Villar tiene su uso restringido",
	"El uso del gimnasio por grupos organizados",
	"El horario autorizado para uso del gimnasio",
	"Además de las normas comunes detalladas para las instalaciones deportivas",
}

// protocolFooter is the running footer of the pages: a section that runs
// into it stops there, so the last rule never absorbs it.
var spaceRuns = regexp.MustCompile(`\s+`)

// protocolFooter is the running footer of the pages: a section that runs
// into it stops there, so the last rule never absorbs it.
var protocolFooter = regexp.MustCompile(`Protocolo de Usuarios del Estadio de Atletismo Joaquín Villar de Alicante`)

// protocolTitleLine is the shape of the title line.
var protocolTitleLine = regexp.MustCompile(`(?m)^\s*PROTOCOLO DE USO DEL ESTADIO DE ATLETISMO JOAQUÍN VILLAR`)

// effectiveDayInTitle reads «A PARTIR DEL 1 DE ABRIL DE 2026».
var effectiveDayInTitle = regexp.MustCompile(`(?i)A PARTIR DEL (\d{1,2}) DE ([A-ZÁÉÍÓÚa-záéíóú]+) DE (\d{4})`)

// entryPriceLine and abonoPriceLine read the tariff of §2.2.
var (
	entryPriceLine = regexp.MustCompile(`Entrada 1 uso\s*:\s*([0-9]+,[0-9]{2})\s*€`)
	abonoPriceLine = regexp.MustCompile(`Abono para (\d+) usos\s*:\s*([0-9]+,[0-9]{2})\s*€`)
	expiryLine     = regexp.MustCompile(`caducidad de (\d+) meses`)
)

// rulesItem is one published rule letter («A.», «B.» …): the boundary
// between two rules of a section.
var rulesItem = regexp.MustCompile(`(?:^|\s)([A-O])\. `)

// accessItem is one numbered access mode of §3.1 (the numbering of the
// document continues, so §3.1 numbers its three modes 4, 5 and 6).
var accessItem = regexp.MustCompile(`(?:^|\s)([4-6])\. `)

// bullet splits the bullet lists the PDF merges into one line.
var bullet = regexp.MustCompile(`●`)

// priceOf renders «2,35» as 2.35 euros. A price the text writes in
// another shape never parses: the caller answers the typed error.
func priceOf(s string) (float64, error) {
	return strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
}

// firstSentence is the sentence of text that starts with the marker: from
// it to the first period that closes a sentence («… .» followed by a
// space or the end). The markers come from the capture, so a reworded
// protocol stops the parse instead of serving a half sentence (P-04).
func firstSentence(text, marker string) string {
	i := strings.Index(text, marker)
	if i < 0 {
		return ""
	}
	rest := text[i:]
	if j := strings.Index(rest, ". "); j >= 0 {
		return strings.TrimSpace(rest[:j+1])
	}
	return strings.TrimSpace(rest)
}

// regionOf is the text between two markers, exclusive of the end marker.
// The end defaults to the document end.
func regionOf(text, start, end string) string {
	i := strings.Index(text, start)
	if i < 0 {
		return ""
	}
	rest := text[i+len(start):]
	if end != "" {
		if j := strings.Index(rest, end); j >= 0 {
			rest = rest[:j]
		}
	}
	return rest
}

// cutAtFooter stops a region at the running footer of the pages, so the
// last rule of a page never absorbs it.
func cutAtFooter(region string) string {
	if m := protocolFooter.FindStringIndex(region); m != nil {
		return region[:m[0]]
	}
	return region
}

// bulletsOf splits a region on the bullet markers and drops the segment
// that carries the intro (the text before the first bullet).
func bulletsOf(region string) []string {
	parts := bullet.Split(region, -1)
	out := make([]string, 0, len(parts))
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if i == 0 {
			// The segment before the first bullet carries the intro
			// sentence, not a list item.
			continue
		}
		out = append(out, p)
	}
	return out
}

// itemsOf splits a rules region on its letter markers and keeps each item
// verbatim from its letter to the next one.
func itemsOf(region string, re *regexp.Regexp) []string {
	locs := re.FindAllStringSubmatchIndex(region, -1)
	if len(locs) == 0 {
		return nil
	}
	out := make([]string, 0, len(locs))
	for i, loc := range locs {
		start := loc[0]
		if i > 0 {
			// The previous item ends where this one starts; the space
			// the marker matches belongs to the boundary, not to the
			// item.
			start++
		}
		end := len(region)
		if i+1 < len(locs) {
			end = locs[i+1][0]
			if region[end-1] == ' ' {
				end--
			}
		}
		out = append(out, strings.TrimSpace(region[start:end]))
	}
	return out
}

// parseTrackProtocol parses the extracted text of the protocol PDF into
// its raw shape. engine and quality are the extraction marks the answer
// carries (P-05: the reader knows how the text was read).
func parseTrackProtocol(text, engine, quality string) (TrackProtocol, error) {
	if strings.TrimSpace(text) == "" {
		return TrackProtocol{}, changed("el protocolo de uso no lleva capa de texto: el PDF ya no se puede leer")
	}
	// The two engines of internal/pdftext lay the text out differently: the
	// external pdftotext keeps the lines of the PDF and the Go reader puts
	// one token per line. Everything the parser reads is the flow of the
	// document, so the whitespace runs collapse to one space and both
	// readings give the same text (a machine without pdftotext serves the
	// same answer).
	clean := spaceRuns.ReplaceAllString(pdfNoise.Replace(text), " ")
	clean = strings.TrimSpace(clean)
	clean = emailLike.ReplaceAllString(clean, contactToken)
	title := protocolTitle(clean)
	if title == "" {
		return TrackProtocol{}, changed("el PDF ya no lleva el título del protocolo de uso del estadio")
	}
	p := TrackProtocol{Title: title, Engine: engine, Quality: quality}
	for _, marker := range protocolSectionMarkers {
		if !strings.Contains(clean, marker) {
			return TrackProtocol{}, changed("el protocolo de uso ya no lleva la sección «" + marker + "»: la web del Ayuntamiento ha cambiado")
		}
	}
	p.EffectiveDate = effectiveDateOf(title)
	price, err := entryPriceOf(clean)
	if err != nil {
		return TrackProtocol{}, changed("el protocolo de uso ya no lleva la tarifa de entrada en la forma de la captura (" + err.Error() + ")")
	}
	p.EntryPrice = &price
	abonos, err := abonosOf(clean)
	if err != nil {
		return TrackProtocol{}, changed("el protocolo de uso ya no lleva la tarifa de abonos en la forma de la captura (" + err.Error() + ")")
	}
	p.Abonos = abonos
	if m := expiryLine.FindStringSubmatch(clean); m != nil {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			p.ExpiryMonths = &n
		}
	}
	p.Bonuses = bonusesOf(clean)
	p.SignupPoints = bulletsOf(regionOf(clean, "Puntos de Tramitación:", "Documentación requerida para darse de alta:"))
	if len(p.SignupPoints) == 0 {
		return TrackProtocol{}, changed("el protocolo de uso ya no lleva los puntos de tramitación del registro de usuarios")
	}
	p.EntitiesNote = firstSentence(clean, "Las entidades no pueden utilizar la plataforma de compra de entradas en línea")
	p.Uses = usesOf(clean)
	p.Users = usersOf(clean)
	p.Access = accessOf(clean)
	trackIntro, trackRules, err := rulesOf(clean, "4.1 Uso de la Pista de Atletismo.", "4.2 Uso del Gimnasio.")
	if err != nil {
		return TrackProtocol{}, err
	}
	p.TrackRulesIntro = trackIntro
	p.TrackRules = trackRules
	_, gymRules, err := rulesOf(clean, "4.2 Uso del Gimnasio.", "")
	if err != nil {
		return TrackProtocol{}, err
	}
	p.GymUsers = bulletsOf(regionOf(clean, "tiene su uso restringido y reservado a los siguientes usuarios:", "El uso del gimnasio por grupos organizados"))
	p.GymNotes = gymNotesOf(clean)
	p.GymRules = gymRules
	if len(p.TrackRules) == 0 || len(p.GymRules) == 0 {
		return TrackProtocol{}, changed("el protocolo de uso ya no lleva las normas de pista y de gimnasio")
	}
	return p, nil
}

// protocolTitle is the first line of the document.
func protocolTitle(text string) string {
	rest := strings.TrimSpace(text)
	if rest == "" || !protocolTitleLine.MatchString(rest) {
		return "" // the first line of the document is its title
	}
	// The title is its first sentence: with the Go reader the whole
	// document can come joined, and the title still ends at its period.
	if j := strings.Index(rest, ". "); j >= 0 {
		return strings.TrimSpace(rest[:j+1])
	}
	return rest
}

// effectiveDateOf reads the day the title names («a partir del 1 de abril
// de 2026»): the day, month and year the document itself writes.
func effectiveDateOf(title string) string {
	m := effectiveDayInTitle.FindStringSubmatch(title)
	if m == nil {
		return ""
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 1 || n > 31 {
		return ""
	}
	month, ok := months[strings.ToLower(m[2])]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s-%02d-%02d", m[3], month, n)
}

// entryPriceOf reads the price of the single-use entry.
func entryPriceOf(text string) (float64, error) {
	m := entryPriceLine.FindStringSubmatch(text)
	if m == nil {
		return 0, fmt.Errorf("no hay «Entrada 1 uso: … €»")
	}
	return priceOf(m[1])
}

// abonosOf reads the abonos of the tariff and orders them by uses. A use
// repeated with another price is a contradiction the parser answers as a
// changed web, never as a guess.
func abonosOf(text string) ([]TrackAbono, error) {
	matches := abonoPriceLine.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("no hay «Abono para N usos: … €»")
	}
	seen := map[int]float64{}
	for _, m := range matches {
		uses, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		price, err := priceOf(m[2])
		if err != nil {
			return nil, err
		}
		if old, ok := seen[uses]; ok && old != price {
			return nil, fmt.Errorf("el abono de %d usos aparece con dos precios", uses)
		}
		seen[uses] = price
	}
	out := make([]TrackAbono, 0, len(seen))
	for uses, price := range seen {
		out = append(out, TrackAbono{Uses: uses, Price: price})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Uses < out[j].Uses })
	return out, nil
}

// bonusesOf reads the bonifications of the protocol: the two of
// individuals (50 % and 100 %) with their published conditions, and the
// one of clubs, verbatim.
func bonusesOf(text string) []TrackBonus {
	out := make([]TrackBonus, 0, 3)
	if c := bulletsOf(regionOf(text, "Bonificación del 50% a las personas empadronadas", "Bonificación del 100% a las personas empadronadas")); len(c) > 0 {
		out = append(out, TrackBonus{Percent: 50, Who: "individuos", Conditions: c})
	}
	if c := bulletsOf(regionOf(text, "Bonificación del 100% a las personas empadronadas", "La condición de la edad será acreditada")); len(c) > 0 {
		out = append(out, TrackBonus{Percent: 100, Who: "individuos", Conditions: c})
	}
	if sentence := firstSentence(text, "Se aplicará una bonificación del 50% a los abonos adquiridos por clubes"); sentence != "" {
		out = append(out, TrackBonus{Percent: 50, Who: "clubes", Conditions: []string{sentence}})
	}
	return out
}

// usesOf reads §1.1 sentence by sentence: what the installation is for,
// what it is not for and the entry obligation.
func usesOf(text string) []string {
	out := make([]string, 0, 4)
	for _, marker := range []string{
		"El uso de las instalaciones y equipamiento del Estadio de Atletismo",
		"De manera secundaria, se podrá hacer uso para otras actividades",
		"Queda expresamente prohibido utilizar las instalaciones",
		"Para poder entrar a la instalación municipal es obligatorio",
	} {
		if s := firstSentence(text, marker); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// usersOf reads §1.2: the three user paragraphs, verbatim, each ending
// where the next one starts (and never absorbing the running footer).
func usersOf(text string) []string {
	markers := []string{
		"Personas usuarias: se considera persona usuaria",
		"Entidades usuarias: se considera entidad usuaria",
		"Otros colectivos de personas usuarias:",
	}
	out := make([]string, 0, len(markers))
	for i, marker := range markers {
		end := ""
		if i+1 < len(markers) {
			end = markers[i+1]
		}
		region := regionOf(text, marker, end)
		region = cutAtFooter(region)
		if strings.TrimSpace(region) == "" {
			continue
		}
		out = append(out, strings.TrimSpace(marker+" "+strings.TrimSpace(region)))
	}
	return out
}

// accessOf reads §3.1: how a person enters once the entry or the abono is
// bought. The three published modes stay verbatim, sub-items inline.
func accessOf(text string) []string {
	region := regionOf(text, "3.1 Cómo acceder a la instalación", "3.2 Horario de usos:")
	region = cutAtFooter(region)
	if strings.TrimSpace(region) == "" {
		return nil
	}
	out := make([]string, 0, 4)
	if s := firstSentence(region, "La entrada de los usuarios a las instalaciones"); s != "" {
		out = append(out, s)
	}
	if items := itemsOf(region, accessItem); len(items) > 0 {
		out = append(out, items...)
	}
	return out
}

// rulesOf reads one rules section (§4.1, §4.2): the intro paragraph
// between the heading and the first letter marker, and the rules, one
// item per published letter. A section that runs into the running footer
// stops there, so the last rule never absorbs it.
func rulesOf(text, heading, next string) (string, []string, error) {
	region := regionOf(text, heading, next)
	region = cutAtFooter(region)
	if strings.TrimSpace(region) == "" {
		return "", nil, changed("el protocolo de uso ya no lleva la sección «" + heading + "»")
	}
	// The intro is the text between the heading and the first rule
	// letter; the rules are the letter items.
	locs := rulesItem.FindAllStringSubmatchIndex(region, -1)
	if len(locs) == 0 {
		return "", nil, changed("el protocolo de uso ya no lleva las normas con letra de la sección «" + heading + "»")
	}
	intro := strings.TrimSpace(region[:locs[0][0]])
	items := itemsOf(region, rulesItem)
	return intro, items, nil
}

// gymNotesOf reads the two paragraphs of §4.2 about the groups and the
// capacity of the gym: they sit between the reserved profiles and the
// rules with letter, verbatim and whole (the limits of the group are the
// end of the first paragraph, not its first sentence).
func gymNotesOf(text string) []string {
	out := make([]string, 0, 2)
	first := strings.TrimSpace(regionOf(text, "El uso del gimnasio por grupos organizados", "El horario autorizado para uso del gimnasio"))
	if first != "" {
		out = append(out, first)
	}
	second := strings.TrimSpace(regionOf(text, "El horario autorizado para uso del gimnasio", "Además de las normas comunes detalladas para las instalaciones deportivas"))
	if second != "" {
		out = append(out, "El horario autorizado para uso del gimnasio "+second)
	}
	return out
}
