package app

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/sede"
)

// CarpetaSource is the fetch interface of the carpeta ciudadana landing the
// use case needs; the real implementation lives in internal/source/sede.
type CarpetaSource interface {
	FetchCarpeta(ctx context.Context, q sede.Query) (sede.Carpeta, error)
}

// carpetaNotice is the warning every `access` answer carries (P-10, P-08):
// the entry link travels as data for the person, and no code of this
// program ever follows the identification it points at.
var carpetaNotice = "La identificación en la carpeta ciudadana es de la persona: este programa nunca la sigue (P-10)."

var carpetaNoticePtr = &carpetaNotice

// AccessQuery is the query of the `access SECTION` command (§5.1, SEDE-04).
type AccessQuery struct {
	// Section is the section of the carpeta ciudadana the person asked for,
	// matched with case and accents folded against the contents the page
	// publishes.
	Section string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// AccessResult holds the answer of the use case: the entity the JSON
// contract carries (the section, the literal contents of the page and the
// handoff of §6.4) and the response meta (§6.1).
type AccessResult struct {
	Link model.AccessLink
	Meta output.Meta
}

// WithCarpetaSource replaces the carpeta source (tests).
func WithCarpetaSource(s CarpetaSource) Option {
	return func(a *App) { a.carpeta = s }
}

// Access answers the entry link of the carpeta ciudadana for one section.
// The landing is informative: it publishes four contents and exactly one
// entry link (SPIKE-02 §6, SEDE-04 S6), so SECTION is validated against
// those four contents with case and accents folded, and the answer is the
// handoff of §6.4 — level high, both methods the page names, clave_status
// unknown and checked_at null, because this program never consults Cl@ve —
// plus the section asked for and the literal contents of the page. The
// identification the handoff points at is never followed (P-10, L3).
func (a *App) Access(ctx context.Context, q AccessQuery) (AccessResult, error) {
	// The use-case vocabulary answers before the network: `notificaciones`
	// is a known input the page does not publish, so it never fetches.
	if _, err := matchCarpetaSection(q.Section, nil); err != nil {
		return AccessResult{}, err
	}
	carpeta, err := a.carpeta.FetchCarpeta(ctx, sede.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return AccessResult{}, err
	}
	section, err := matchCarpetaSection(q.Section, carpeta.Contents)
	if err != nil {
		return AccessResult{}, err
	}
	h := output.NewHandoff(carpeta.AccessURL, handoffInstructions,
		[]string{output.MethodClave, output.MethodCertificate}, output.LevelHigh, output.ClaveUnknown)
	link := model.AccessLink{
		Base: model.Base{
			ID:          "carpeta-ciudadana",
			Source:      sede.SourceID,
			SourceURL:   sede.CarpetaURL,
			RetrievedAt: carpeta.RetrievedAt,
		},
		Section:  section,
		Contents: carpeta.Contents,
		Handoff:  h,
	}
	meta := output.Meta{
		Source:      sede.SourceID,
		SourceURL:   sede.CarpetaURL,
		RetrievedAt: carpeta.RetrievedAt.Format(time.RFC3339),
		Stale:       carpeta.Stale,
		Attribution: attribution,
		Notice:      carpetaNoticePtr,
	}
	return AccessResult{Link: link, Meta: meta.WithAge(a.now())}, nil
}

// matchCarpetaSection matches the section asked for against the contents the
// page publishes, with case and accents folded. A token that fits exactly
// one content is the section; a token that fits none is a usage error that
// lists the published contents; a token that fits several names the
// candidates instead of picking one silently. `notificaciones` is answered
// with what the page says: nothing — it publishes no notifications section,
// and no URL is invented for it (SEDE-04 S6, T2). With no contents the
// matching waits for the page: only the vocabulary of the use case answers
// before the fetch.
func matchCarpetaSection(input string, contents []string) (string, error) {
	normalized := foldSection(input)
	if normalized == "notificaciones" {
		return "", errs.New(errs.TypeUsage,
			"La página de la carpeta ciudadana no publica un apartado de notificaciones: solo enumera los cuatro contenidos que lista `alicante access` en su ayuda. No se inventa un enlace que la página no da.")
	}
	if len([]rune(normalized)) < minSectionToken {
		return "", errs.Newf(errs.TypeUsage,
			"«%s» es demasiado corto para identificar una sección: escribe una palabra del contenido (por ejemplo `acceder padron`). Los contenidos de la carpeta ciudadana son: %s.",
			input, carpetaVocabulary(nil))
	}
	if contents == nil {
		return "", nil
	}
	var matches []string
	for _, c := range contents {
		if strings.Contains(foldSection(c), normalized) {
			matches = append(matches, c)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0], nil
	case 0:
		return "", errs.Newf(errs.TypeUsage,
			"La página de la carpeta ciudadana no nombra ninguna sección «%s». Los contenidos que publica son: %s.",
			input, carpetaVocabulary(contents))
	default:
		return "", errs.Newf(errs.TypeUsage,
			"La sección «%s» encaja con varios contenidos de la página (%s): usa una palabra que identifique un solo contenido.",
			input, strings.Join(matches, ", "))
	}
}

// minSectionToken is the shortest token that can identify a section. A
// shorter one is a usage error before the fetch: `y`, `tra` or `io` are
// substrings of the contents the page publishes and would otherwise answer as
// if the command had understood a question nobody asked. The token is folded
// (case and accents) before its length is measured.
const minSectionToken = 4

// carpetaVocabulary phrases the published contents for the error messages:
// one line, joined with «; », so both the readable stderr and the JSON error
// envelope carry the same list.
func carpetaVocabulary(contents []string) string {
	if len(contents) == 0 {
		// Before the fetch the vocabulary is the one the source documents
		// (SEDE-04 S6), so a too-short token can name the valid ones without
		// spending a request on an input that is already wrong.
		return strings.Join(sede.CarpetaContents(), "; ")
	}
	return strings.Join(contents, "; ")
}

// foldSection folds case, accents and outer space of a section token, so
// `padron`, `PADRON` and `padrón` are the same word (SEDE-04 T2).
func foldSection(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'á':
			b.WriteRune('a')
		case 'é':
			b.WriteRune('e')
		case 'í':
			b.WriteRune('i')
		case 'ó':
			b.WriteRune('o')
		case 'ú', 'ü':
			b.WriteRune('u')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
