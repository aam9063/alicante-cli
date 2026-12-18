package oposiciones

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/model"
)

// The shape of one card of the listing (SPIKE-04 §2): a link that carries
// the triple anyo/nconv/idconv of the call, a title in <h3> and five
// labelled spans inside. The page is machine-generated and stable; the
// parser matches this shape and stops with source_changed when it drifts.
var (
	cardSplit  = regexp.MustCompile(`<div class="convocatoria`)
	linkTriple = regexp.MustCompile(`href="oposicion\.php\?anyo=(\d+)&nconv=(\d+)&idconv=(\d+)"`)
	titleRe    = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`)
)

// fieldRe builds the extractor of one labelled span value: the text that
// follows the <strong>Label:</strong> of the card, up to the next tag.
func fieldRe(label string) *regexp.Regexp {
	return regexp.MustCompile(`<strong>` + label + `:</strong>([^<]*)`)
}

// rawCard holds the verbatim text of one card while it is being read,
// before any normalization. The section header is deliberately absent: it
// does not match its entries and is truncated at 60 characters, so it is
// never a truth about the card (SPIKE-04 §5).
type rawCard struct {
	year   int
	nconv  string
	idconv string
	title  string
	group  string
	shift  string
	seats  string
	access string
	status string
}

// extractCards walks the listing and returns the verbatim text of every
// card, in document order. A card without its link triple or missing one of
// its labelled fields stops the extraction: a half card is a shape change,
// never a call with invented fields (P-04).
func extractCards(body []byte) ([]rawCard, error) {
	if !utf8.Valid(body) {
		return nil, changed("la lista de oposiciones trae bytes que no son UTF-8")
	}
	// The separator loses its first segment: everything before the first
	// card, which is where the section headers live.
	segments := cardSplit.Split(string(body), -1)
	cards := make([]rawCard, 0, len(segments)-1)
	for _, segment := range segments[1:] {
		card, err := extractCard(segment)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	// The split is only as good as the container class it matches on: if
	// one card's opening tag stops matching, its content merges into the
	// previous segment, the broken card never becomes a segment, and the
	// split alone would return N-1 calls with exit 0 (review round of
	// OPO-01). The listing carries exactly one link triple per card, so
	// the counts must agree; any other balance is a shape change, never a
	// silently shorter list.
	links := len(linkTriple.FindAllString(string(body), -1))
	if links != len(cards) {
		return nil, changed(fmt.Sprintf("la lista de oposiciones contiene %d enlaces de convocatoria pero %d tarjetas: una tarjeta cambió de forma", links, len(cards)))
	}
	if len(cards) == 0 {
		return nil, changed("la lista de oposiciones no contiene ninguna convocatoria")
	}
	return cards, nil
}

// extractCard reads the verbatim fields of one card segment.
func extractCard(segment string) (rawCard, error) {
	card := rawCard{}
	link := linkTriple.FindStringSubmatch(segment)
	if link == nil {
		return card, changed("una tarjeta de la lista no lleva el enlace con la terna anyo/nconv/idconv")
	}
	card.year, _ = strconv.Atoi(link[1])
	card.nconv = link[2]
	card.idconv = link[3]
	title := titleRe.FindStringSubmatch(segment)
	if title == nil {
		return card, changed("una tarjeta de la lista no lleva su título en el h3")
	}
	card.title = collapseWhitespace(title[1])
	for _, field := range []struct {
		re      *regexp.Regexp
		target  *string
		missing string
	}{
		{fieldRe("Grupo"), &card.group, "grupo"},
		{fieldRe("Turno"), &card.shift, "turno"},
		{fieldRe("Plazas"), &card.seats, "plazas"},
		{fieldRe("Acceso"), &card.access, "acceso"},
		{fieldRe("Estado"), &card.status, "estado"},
	} {
		match := field.re.FindStringSubmatch(segment)
		if match == nil {
			return card, changed(fmt.Sprintf("una tarjeta de la lista no lleva su campo %s", field.missing))
		}
		*field.target = strings.TrimSpace(match[1])
	}
	return card, nil
}

// collapseWhitespace reads the title as one line: the card titles carry
// padding whitespace, and a title broken across lines reads as one.
func collapseWhitespace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// statusTokens is the closed vocabulary of the eight states the source
// publishes (SPIKE-04 §4), misspelling «exámen» included, onto the
// normalized tokens of the model.
var statusTokens = map[string]string{
	"Publicación bases":      model.JobCallStatePublicacionBases,
	"Plazo instancias":       model.JobCallStatePlazoInstancias,
	"Fin plazo instancias":   model.JobCallStateFinPlazoInstancias,
	"Listas provisionales":   model.JobCallStateListasProvisionales,
	"Listas definitivas":     model.JobCallStateListasDefinitivas,
	"Fecha primer exámen":    model.JobCallStateFechaPrimerExamen,
	"Calificación oposición": model.JobCallStateCalificacionOposicion,
	"Calificación global":    model.JobCallStateCalificacionGlobal,
}

// shiftTokens is the closed vocabulary of the seven shifts the source
// publishes (SPIKE-04 §7), compounds included, onto the tokens of the model.
var shiftTokens = map[string]model.JobCallShift{
	"Libre":                          model.ShiftLibre,
	"Libre-diversidad funcional":     model.ShiftLibreDiversidadFuncional,
	"Promoción Interna":              model.ShiftPromocionInterna,
	"Promoción Interadministrativa":  model.ShiftPromocionInteradministrativa,
	"Movilidad":                      model.ShiftMovilidad,
	"Estabilización":                 model.ShiftEstabilizacion,
	"Estabilización-diver.funcional": model.ShiftEstabilizacionDiversidadFuncional,
}

// accessTokens is the closed vocabulary of the three access types (§4).
var accessTokens = map[string]model.JobCallAccess{
	"Oposición":          model.AccessOposicion,
	"Concurso":           model.AccessConcurso,
	"Concurso-Oposición": model.AccessConcursoOposicion,
}

// mapStatus maps one verbatim state label onto the model token; any other
// value means the web changed shape and stops the parse.
func mapStatus(text string) (string, error) {
	token, ok := statusTokens[text]
	if !ok {
		return "", changed(fmt.Sprintf("la lista de oposiciones publica un estado desconocido: %q", text))
	}
	return token, nil
}

// mapShift maps one verbatim shift label onto the model token; any other
// value stops the parse.
func mapShift(text string) (model.JobCallShift, error) {
	token, ok := shiftTokens[text]
	if !ok {
		return "", changed(fmt.Sprintf("la lista de oposiciones publica un turno desconocido: %q", text))
	}
	return token, nil
}

// mapAccess maps one verbatim access label onto the model token; any other
// value stops the parse.
func mapAccess(text string) (model.JobCallAccess, error) {
	token, ok := accessTokens[text]
	if !ok {
		return "", changed(fmt.Sprintf("la lista de oposiciones publica un acceso desconocido: %q", text))
	}
	return token, nil
}

// parseListing normalizes the verbatim cards of the listing into the
// model.JobCall entities of §4: the identity is the triple
// (anyo, nconv, idconv) of the card link, and every closed vocabulary value
// comes from the card alone, never from the section header. retrievedAt
// stamps every call and sourceURL is the canonical list URL for attribution
// (P-05). The listing order is the document order: the source puts the
// newest cards first.
func parseListing(body []byte, retrievedAt time.Time, sourceURL string) ([]model.JobCall, error) {
	cards, err := extractCards(body)
	if err != nil {
		return nil, err
	}
	calls := make([]model.JobCall, 0, len(cards))
	seen := map[string]bool{}
	for _, card := range cards {
		status, err := mapStatus(card.status)
		if err != nil {
			return nil, err
		}
		shift, err := mapShift(card.shift)
		if err != nil {
			return nil, err
		}
		access, err := mapAccess(card.access)
		if err != nil {
			return nil, err
		}
		seats, err := strconv.Atoi(card.seats)
		if err != nil {
			return nil, changed(fmt.Sprintf("una tarjeta de la lista lleva unas plazas ilegibles: %q", card.seats))
		}
		id := fmt.Sprintf("%d/%s/%s", card.year, card.nconv, card.idconv)
		if seen[id] {
			return nil, changed(fmt.Sprintf("la lista de oposiciones repite la convocatoria %s", id))
		}
		seen[id] = true
		calls = append(calls, model.JobCall{
			Base: model.Base{
				ID:          id,
				Source:      SourceID,
				SourceURL:   sourceURL,
				RetrievedAt: retrievedAt,
			},
			Year:   card.year,
			NConv:  &card.nconv,
			IDConv: &card.idconv,
			Title:  card.title,
			Group:  &card.group,
			Shift:  &shift,
			Seats:  &seats,
			Access: &access,
			Status: status,
		})
	}
	return calls, nil
}
