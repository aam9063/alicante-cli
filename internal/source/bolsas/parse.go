package bolsas

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/model"
)

// The shape of one card of the listing (SPIKE-04 §6): a link that carries
// the triple anyo/nconv/idconv of the bolsa, a title in <h3> and four
// labelled spans inside (Grupo, Turno, Acceso, Estado; the bolsas cards
// carry no «Plazas» span). The page is machine-generated and stable; the
// parser matches this shape and stops with source_changed when it drifts.
var (
	cardSplit  = regexp.MustCompile(`<div class="convocatoria`)
	linkTriple = regexp.MustCompile(`href="bolsa\.php\?anyo=(\d+)&nconv=(\d+)&idconv=(\d+)"`)
	titleRe    = regexp.MustCompile(`(?s)<h3[^>]*>(.*?)</h3>`)
	pageRe     = regexp.MustCompile(`<main\b`)
)

// fieldRe builds the extractor of one labelled span value: the text that
// follows the <strong>Label:</strong> of the card, up to the next tag.
func fieldRe(label string) *regexp.Regexp {
	return regexp.MustCompile(`<strong>` + label + `:</strong>([^<]*)`)
}

// rawCard holds the verbatim text of one card while it is being read,
// before any normalization. The section header (<h2>) that precedes a card
// is deliberately absent: as in the oposiciones listing it is decorative
// and truncated, and it is never a truth about the card (SPIKE-04 §5).
type rawCard struct {
	year   int
	nconv  string
	idconv string
	title  string
	group  string
	shift  string
	access string
	status string
}

// extractCards walks the listing and returns the verbatim text of every
// card, in document order. A card without its link triple or missing one of
// its labelled fields stops the extraction: a half card is a shape change,
// never a bolsa with invented fields (P-04). A page with the container and
// no card is the listing the source serves when no bolsa is active: an
// empty list, not an error (S8).
func extractCards(body []byte) ([]rawCard, error) {
	if !utf8.Valid(body) {
		return nil, changed("la lista de bolsas trae bytes que no son UTF-8")
	}
	if pageRe.Find(body) == nil {
		return nil, changed("la lista de bolsas ya no lleva el contenedor de la página")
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
	// split alone would return N-1 bolsas with exit 0. The listing carries
	// exactly one link triple per card, so the counts must agree; any other
	// balance is a shape change, never a silently shorter list.
	links := len(linkTriple.FindAllString(string(body), -1))
	if links != len(cards) {
		return nil, changed(fmt.Sprintf("la lista de bolsas contiene %d enlaces de bolsa pero %d tarjetas: una tarjeta cambió de forma", links, len(cards)))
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
	if card.title == "" {
		return card, changed("una tarjeta de la lista lleva un título vacío")
	}
	for _, field := range []struct {
		re      *regexp.Regexp
		target  *string
		missing string
	}{
		{fieldRe("Grupo"), &card.group, "grupo"},
		{fieldRe("Turno"), &card.shift, "turno"},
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

// statusTokens is the closed vocabulary of the states the source publishes
// on the cards (SPIKE-04 §6, the same vocabulary as the oposiciones
// listing), onto the normalized tokens of the model.
var statusTokens = map[string]string{
	"Publicación bases":    model.JobCallStatePublicacionBases,
	"Plazo instancias":     model.JobCallStatePlazoInstancias,
	"Fin plazo instancias": model.JobCallStateFinPlazoInstancias,
}

// shiftTokens is the closed vocabulary of the shifts the card publishes,
// onto the tokens of the model. The token diversidad_funcional exists in
// the model for this source (review round of OPO-01); the capture carries
// only «Libre», and any other label stops the parse.
var shiftTokens = map[string]model.JobCallShift{
	"Libre": model.ShiftLibre,
}

// accessTokens is the closed vocabulary of the access types of the card.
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
		return "", changed(fmt.Sprintf("la lista de bolsas publica un estado desconocido: %q", text))
	}
	return token, nil
}

// mapShift maps one verbatim shift label onto the model token; any other
// value stops the parse.
func mapShift(text string) (model.JobCallShift, error) {
	token, ok := shiftTokens[text]
	if !ok {
		return "", changed(fmt.Sprintf("la lista de bolsas publica un turno desconocido: %q", text))
	}
	return token, nil
}

// mapAccess maps one verbatim access label onto the model token; any other
// value stops the parse.
func mapAccess(text string) (model.JobCallAccess, error) {
	token, ok := accessTokens[text]
	if !ok {
		return "", changed(fmt.Sprintf("la lista de bolsas publica un acceso desconocido: %q", text))
	}
	return token, nil
}

// parseListing normalizes the verbatim cards of the listing into the
// model.JobCall entities: the identity is the triple (anyo, nconv, idconv)
// of the card link, and every closed vocabulary value comes from the card
// alone, never from the section header. retrievedAt stamps every bolsa and
// sourceURL is the canonical list URL for attribution (P-05). The listing
// order is the document order.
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
		id := fmt.Sprintf("%d/%s/%s", card.year, card.nconv, card.idconv)
		if seen[id] {
			return nil, changed(fmt.Sprintf("la lista de bolsas repite la bolsa %s", id))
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
			Access: &access,
			Status: status,
		})
	}
	return calls, nil
}
