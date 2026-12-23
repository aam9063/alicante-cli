package app

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/zbe"
	"github.com/aam9063/alicante-cli/internal/store"
)

// This file answers `zbe` (DIA-05): what the ordenanza of the Zona de Bajas
// Emisiones and the FAQ page the Ayuntamiento publishes say, cited, plus the
// handoff of the alta. The command never interprets (ARRANQUE §5: cita el
// artículo, no dice "puedes entrar"): the selection by --label and
// --resident is literal over the published text, never a verdict. The
// ordenanza is not fetched here: it lives in the local norm index (SRC-NORMA)
// that `regs sync` fills; what the FAQ page does not publish goes into
// meta.notice, nothing is invented (P-04). The presentation layer never
// talks to the source package (AGENTS.md §5.1).

// ZbeSource is the fetch interface of the FAQ page the use case needs; the
// real implementation lives in internal/source/zbe.
type ZbeSource interface {
	Fetch(ctx context.Context, q zbe.Query) (zbe.Page, error)
}

// zbeBaseURLEnv is the environment variable the fetch harness uses to point
// the zbe source at a local fixture server (AGENTS.md §2: `make e2e`).
const zbeBaseURLEnv = "ALICANTE_BASE_URL_ZBE"

// zbeHandoffURL is the URL of the handoff: the FAQ page itself, the only
// place the source publishes. The plataforma de control of the ZBE is not
// published yet (the page itself says it will "se dispondrá"), so no
// platform URL is invented here (P-04).
const zbeHandoffURL = zbe.PageURL

// zbeHandoffInstructions is the instruction of the alta handoff: the
// channels the FAQ page itself names (question 11: the OAC in Plaza del
// Ayuntamiento, nº 5, 1º piso, and the municipal web) and the one thing this
// program never does (P-03).
const ZbeHandoffInstructions = "El alta y la consulta de la ZBE se hacen en los canales del Ayuntamiento: en persona en el OAC (Plaza del Ayuntamiento, nº 5, 1º piso) o en la web municipal que la propia página enlaza. La solicitud es tuya: este programa no envía nada."

// ZbeQuery is the query of the `zbe` command (§5.1, §5.2).
type ZbeQuery struct {
	// Label filters the passages by the DGT environmental label they
	// mention, literally: "" (no filter), "0" (CERO), "ECO", "C", "B" or
	// "NONE" («sin etiqueta» / «sin distintivo»). Input is
	// case-insensitive; the canonical value is uppercase.
	Label string
	// Resident keeps the passages that mention the resident condition, as
	// the sources publish it: «residente», «empadronado», «propietario»,
	// «garaje». It is a literal selection, never a verdict.
	Resident bool
	// Grep is a plain-text filter over the reference, the heading and the
	// text of the passages, never a regex (§5.2).
	Grep string
	// Limit caps the number of passages returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// ZbePassage is one cited passage as the `zbe` command serves it (DIA-05):
// what the source publishes, with the reference that names where it comes
// from, and nothing computed or guessed in (P-04).
type ZbePassage struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// Kind discriminates the items of the answer: "faq" or "article".
	Kind string `json:"kind"`
	// Reference names the passage as the source numbers it: «Pregunta 4»
	// for the FAQ, «Artículo 9 · <ordenanza>, BOP nº 5, 9-1-2025» for the
	// ordenanza, with the publication data the stored row carries — only
	// from stored values, never hardcoded.
	Reference string `json:"reference"`
	// Heading is the question of the FAQ or the rubric of the article.
	Heading string `json:"heading"`
	// Text is the published text, verbatim (P-04).
	Text string `json:"text"`
	// Links are the links the passage publishes (the FAQ answers); null
	// when the passage publishes none.
	Links []string `json:"links"`
}

// ZbeResult holds the answer of the use case: the cited passages, the alta
// handoff, and the response meta (§6.1).
type ZbeResult struct {
	Passages []ZbePassage
	Handoff  output.Handoff
	Meta     output.Meta
}

// ZbeHandoffItem is the alta handoff as one §6.1 data item, the shape the
// CLI, its JSONL lines and the MCP tool all serve: the official channels as
// data, never an action the program takes (P-03).
type ZbeHandoffItem struct {
	ID          string         `json:"id"`
	Source      string         `json:"source"`
	SourceURL   string         `json:"source_url"`
	RetrievedAt time.Time      `json:"retrieved_at"`
	Kind        string         `json:"kind"`
	Handoff     output.Handoff `json:"handoff"`
}

// ZbeHandoffItemOf renders the handoff of one answer as its data item. The
// stamp is the one the meta already carries: the item invents no date of its
// own (P-04).
func ZbeHandoffItemOf(res ZbeResult) ZbeHandoffItem {
	stamp, err := time.Parse(time.RFC3339, res.Meta.RetrievedAt)
	if err != nil {
		stamp = time.Time{}
	}
	return ZbeHandoffItem{
		ID:          "handoff-alta-zbe",
		Source:      zbe.SourceID,
		SourceURL:   zbe.PageURL,
		RetrievedAt: stamp,
		Kind:        "handoff",
		Handoff:     res.Handoff,
	}
}

// WithZbeSource replaces the FAQ page source (tests).
func WithZbeSource(s ZbeSource) Option {
	return func(a *App) { a.zbe = s }
}

// canonicalZbeLabel normalizes the --label value: input is
// case-insensitive, the canonical value is uppercase, and anything outside
// the six accepted values is a usage error (§5.2). The empty label means no
// filter.
func canonicalZbeLabel(raw string) (string, error) {
	switch label := strings.ToUpper(strings.TrimSpace(raw)); label {
	case "", "0", "ECO", "C", "B", "NONE":
		return label, nil
	default:
		return "", errs.New(errs.TypeUsage, "La opción --label solo admite 0, ECO, C, B o none (sin --label se sirven todos los pasajes).")
	}
}

// Zbe answers `zbe` (DIA-05): one polite fetch of the FAQ page (P-06), the
// articles of the ordenanza from the local norm index (SRC-NORMA), the
// literal selection of the query, the alta handoff, and the meta block with
// source, freshness and notice (P-05, P-08). An empty result after
// filtering is a success with its meta, never an error: when the ordenanza
// is not in the index the FAQ is served anyway and the cause goes into
// meta.notice — never an invented article (P-04).
func (a *App) Zbe(ctx context.Context, q ZbeQuery) (ZbeResult, error) {
	label, err := canonicalZbeLabel(q.Label)
	if err != nil {
		return ZbeResult{}, err
	}
	if q.Limit < 0 {
		return ZbeResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	page, err := a.zbe.Fetch(ctx, zbe.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ZbeResult{}, err
	}
	passages := zbeFAQPassages(page)
	identity, articlePassages, articleCause := a.zbeOrdinance(page)
	passages = append(passages, articlePassages...)
	selected := make([]ZbePassage, 0, len(passages))
	for _, p := range passages {
		if !zbePassageMatches(p, label, q.Resident) || !zbeGrepMatches(p, q.Grep) {
			continue
		}
		selected = append(selected, p)
	}
	truncated := false
	if q.Limit > 0 && len(selected) > q.Limit {
		selected = selected[:q.Limit]
		truncated = true
	}
	handoff := output.NewHandoff(zbeHandoffURL, ZbeHandoffInstructions,
		[]string{"web", "in-person"}, output.LevelHigh, output.ClaveUnknown)
	meta := output.Meta{
		Source:      zbe.SourceID,
		SourceURL:   zbe.PageURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: attribution,
		Notice:      zbeNotice(q, label, identity, articleCause, page, slices.ContainsFunc(selected, zbeOldTownMatches), truncated),
	}
	if page.UpdatedAt != nil {
		published := page.UpdatedAt.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return ZbeResult{Passages: selected, Handoff: handoff, Meta: meta}, nil
}

// zbeFAQPassages maps the numbered questions of the page onto the passages
// of the answer: the source stamps the identity and the reference is the
// number the page itself writes (P-04).
func zbeFAQPassages(page zbe.Page) []ZbePassage {
	out := make([]ZbePassage, 0, len(page.FAQs))
	for _, faq := range page.FAQs {
		out = append(out, ZbePassage{
			ID:          "pregunta-" + strconv.Itoa(faq.Number),
			Source:      zbe.SourceID,
			SourceURL:   zbe.PageURL,
			RetrievedAt: page.RetrievedAt,
			Kind:        "faq",
			Reference:   "Pregunta " + strconv.Itoa(faq.Number),
			Heading:     faq.Question,
			Text:        faq.Answer,
			Links:       faq.Links,
		})
	}
	return out
}

// zbeOrdinance reads the articles of the ordenanza from the local norm index
// (SRC-NORMA), the same index `regs show` serves. It answers the identity of
// the stored norm (title, approval and BOP, only from stored values), the
// article passages, and the cause to serve in meta.notice when the index is
// empty, the norm is not stored or the stored row is unusable — the FAQ is
// served anyway and no article is ever invented (P-04).
func (a *App) zbeOrdinance(page zbe.Page) (identity string, passages []ZbePassage, cause string) {
	index, err := a.localIndex()
	if err != nil {
		return "", nil, "El índice local de normativa no está disponible: ejecuta `regs sync` para descargar la ordenanza. No se inventa ningún artículo."
	}
	rows, err := index.Regulations()
	if err != nil {
		return "", nil, "El índice local de normativa no respondió: ejecuta `regs sync` para descargar la ordenanza. No se inventa ningún artículo."
	}
	row, found := zbeOrdinanceRow(rows)
	if !found {
		return "", nil, "La ordenanza de la ZBE no está en el índice local de normativa: ejecuta `regs sync` y vuelve a ejecutar el comando. No se inventa ningún artículo."
	}
	stored, found, err := index.Regulation(row.ID)
	if err != nil || !found {
		return "", nil, "La ordenanza de la ZBE está en el índice local pero no se pudo leer completa: ejecuta `regs sync` de nuevo. No se inventa ningún artículo."
	}
	retrievedAt, err := time.Parse(time.RFC3339, stored.RetrievedAt)
	if err != nil {
		return "", nil, "La ordenanza guardada no lleva una fecha de consulta legible: ejecuta `regs sync` de nuevo. No se inventa ningún artículo."
	}
	identity = zbeOrdinanceIdentity(stored.Title, stored.ApprovedBy, stored.ApprovedAt, stored.Bulletin, stored.BulletinNum, stored.BulletinDay)
	if len(stored.Articles) == 0 {
		// The row is stored but its PDF produced no numbered articles: the
		// answer cites the norm and serves no article, and it says so instead
		// of looking complete (JD-A-002, S8).
		return identity, nil, "La ordenanza está en el índice local pero no tiene ningún artículo indexado: ejecuta `regs sync` de nuevo. No se inventa ningún artículo."
	}
	for _, art := range stored.Articles {
		passages = append(passages, ZbePassage{
			ID:          "articulo-" + art.Number,
			Source:      row.Source,
			SourceURL:   row.SourceURL,
			RetrievedAt: retrievedAt,
			Kind:        "article",
			Reference:   zbeArticleReference(art.Number, stored.Title, stored.Bulletin, stored.BulletinNum, stored.BulletinDay),
			Heading:     art.Heading,
			Text:        art.Text,
		})
	}
	return identity, passages, ""
}

// zbeOrdinanceRow picks the stored norm of the ZBE: the one whose stored
// title mentions "Bajas Emisiones". The first match in stored order wins, so
// two runs of the same index answer the same norm.
func zbeOrdinanceRow(rows []store.RegulationRow) (store.RegulationRow, bool) {
	for _, row := range rows {
		if strings.Contains(strings.ToLower(row.Title), "bajas emisiones") {
			return row, true
		}
	}
	return store.RegulationRow{}, false
}

// zbeOrdinanceIdentity composes the identity of the ordenanza for
// meta.notice: the stored title plus, when the stored row carries them, the
// approval and the BOP reference — never a hardcoded date (P-04).
func zbeOrdinanceIdentity(title, approvedBy, approvedAt, bulletin, bulletinNum, bulletinDay string) string {
	identity := title
	var parts []string
	if approvedBy != "" {
		approval := approvedBy
		if day := zbeDayLabel(approvedAt); day != "" {
			approval += " de " + day
		}
		parts = append(parts, approval)
	}
	if reference := zbeBulletinLabel(bulletin, bulletinNum, bulletinDay); reference != "" {
		parts = append(parts, reference)
	}
	if len(parts) == 0 {
		return identity
	}
	return identity + " (" + strings.Join(parts, ", ") + ")"
}

// zbeArticleReference composes the reference of one article: «Artículo N ·
// <title>, BOP nº 5, 9-1-2025». Every piece comes from the stored row; when
// the BOP reference is missing the reference stops after the title and
// nothing is filled in (P-04).
func zbeArticleReference(number, title, bulletin, bulletinNum, bulletinDay string) string {
	reference := "Artículo " + number
	if title != "" {
		reference += " · " + title
	}
	if bulletinLabel := zbeBulletinLabel(bulletin, bulletinNum, bulletinDay); bulletinLabel != "" {
		reference += ", " + bulletinLabel
	}
	return reference
}

// zbeBulletinLabel composes the BOP reference of the stored row: «BOP nº 5
// de 9-1-2025». Empty unless the row carries every piece (P-04).
func zbeBulletinLabel(bulletin, bulletinNum, bulletinDay string) string {
	if bulletin == "" || bulletinNum == "" || bulletinDay == "" {
		return ""
	}
	day := zbeDayLabel(bulletinDay)
	if day == "" {
		return ""
	}
	return bulletin + " nº " + bulletinNum + " de " + day
}

// zbeDayLabel renders a stored AAAA-MM-DD stamp the way the capture writes
// it («9-1-2025»); a stamp that is not a date comes back verbatim.
func zbeDayLabel(stamp string) string {
	day, err := time.Parse("2006-01-02", stamp)
	if err != nil {
		return stamp
	}
	return day.Format("2-1-2006")
}

// zbePassageMatches applies --label and --resident literally: a passage
// stays when its heading or its text mentions the asked label and, when
// --resident is set, the resident condition. Neither flag is a verdict over
// the passage (DIA-05 S2, S3); with neither flag set every passage passes.
// --label also keeps the passages of the Casco Antiguo, whose restriction
// names no label because it applies to all of them.
func zbePassageMatches(p ZbePassage, label string, resident bool) bool {
	haystack := strings.ToLower(p.Heading + "\n" + p.Text)
	if label != "" && !zbeLabelMatches(haystack, label) && !zbeOldTownMatches(p) {
		return false
	}
	if !resident {
		return true
	}
	for _, term := range []string{"residente", "empadronad", "propietari", "garaje"} {
		if strings.Contains(haystack, term) {
			return true
		}
	}
	return false
}

// zbeOldTownMatches reports whether the passage mentions the Casco Antiguo,
// the access restriction the sources keep in force whatever the label is.
func zbeOldTownMatches(p ZbePassage) bool {
	return strings.Contains(strings.ToLower(p.Heading+"\n"+p.Text), "casco antiguo")
}

// zbeLabelMatches reports whether the text mentions the asked label the way
// the sources publish it: the letters B, C and ECO and the word CERO as
// whole words (the letters alone would match every «económico»), and
// «sin etiqueta» / «sin distintivo» for the no-label case.
func zbeLabelMatches(haystack, label string) bool {
	switch label {
	case "0":
		return zbeWordMatches(haystack, "cero")
	case "ECO":
		return zbeWordMatches(haystack, "eco")
	case "C":
		return zbeWordMatches(haystack, "c")
	case "B":
		return zbeWordMatches(haystack, "b")
	case "NONE":
		return zbeNoLabelMatches(haystack)
	}
	return false
}

// zbeNoLabelMatches reports whether the text mentions the case of a vehicle
// without a label the way the sources write it. The page writes both the
// bare form («sin etiqueta», «sin distintivo») and the negative sentence of
// the question itself («mi vehículo no tiene etiqueta ambiental»), so both
// shapes count; the letters of a label never do.
func zbeNoLabelMatches(haystack string) bool {
	for _, form := range []string{"sin etiqueta", "sin distintivo", "no tiene etiqueta", "no lleva etiqueta"} {
		if strings.Contains(haystack, form) {
			return true
		}
	}
	return false
}

// zbeWordMatches reports whether term appears in text as a whole word: the
// characters on both sides must not be letters, so the letter of a label
// matches «B, C, ECO» but not the «c» of «casa». A letter that belongs to an
// enumerator is not a label either: the real ordenanza numbers its points
// «2.b)», «2.c)», and reading those as the labels B and C would serve an
// article that mentions no label with a notice that says it does (JD-A-001).
func zbeWordMatches(text, term string) bool {
	runes := []rune(text)
	target := []rune(term)
	for i := 0; i+len(target) <= len(runes); i++ {
		if string(runes[i:i+len(target)]) != term {
			continue
		}
		before := i == 0 || !unicode.IsLetter(runes[i-1])
		after := i+len(target) == len(runes) || !unicode.IsLetter(runes[i+len(target)])
		if before && after && !zbeEnumerator(runes, i, len(target)) {
			return true
		}
	}
	return false
}

// zbeEnumerator reports whether the run at runes[i:i+size] closes an
// enumerator of the text: a letter followed by «)» («2.b)», «2.c)»), or one
// that comes right after the point of an enumeration («a.c)»). The labels of
// the DGT are published as a list — «B, C, ECO y CERO» — and never in that
// shape.
func zbeEnumerator(runes []rune, i, size int) bool {
	if i+size < len(runes) && runes[i+size] == ')' {
		return true
	}
	return i >= 2 && runes[i-1] == '.' && (unicode.IsDigit(runes[i-2]) || runes[i-2] == ')')
}

// zbeGrepMatches is a plain-text contains over the reference, the heading
// and the text of a passage, insensitive to case; it is never a regular
// expression (§5.2).
func zbeGrepMatches(p ZbePassage, grep string) bool {
	if grep == "" {
		return true
	}
	haystack := strings.ToLower(p.Reference + "\n" + p.Heading + "\n" + p.Text)
	return strings.Contains(haystack, strings.ToLower(grep))
}

// zbeNotice composes the notice of the response (DIA-05 S2, S3, S8): the
// standing warning that the passages are citations and this program does
// not decide the access, the identity of the ordenanza and its BOP when the
// index serves them, the `regs sync` cause when they are missing, what the
// page does not publish, and the filters applied over what was read. The
// notice is always present: the absences of this source are part of the
// answer.
func zbeNotice(q ZbeQuery, label, identity, articleCause string, page zbe.Page, oldTown, truncated bool) *string {
	parts := []string{
		"Los pasajes se citan tal como los escriben sus fuentes (las preguntas frecuentes del portal y la ordenanza publicada en el BOP): esta cita no es un permiso ni una prohibición, este programa no decide el acceso y el alta la hace la persona.",
	}
	if identity != "" {
		parts = append(parts, "Ordenanza: "+identity+".")
	}
	if articleCause != "" {
		parts = append(parts, articleCause)
	}
	parts = append(parts, "Esta página no publica todavía la URL de la plataforma de control de la ZBE: el alta se hace por los canales del handoff (OAC del Ayuntamiento, Plaza del Ayuntamiento, nº 5, 1º piso).")
	if label != "" {
		parts = append(parts, "Filtro aplicado sobre lo leído: "+zbeLabelPhrase(label)+", selección literal del texto publicado, nunca un veredicto.")
		if oldTown {
			parts = append(parts, "Se añade lo publicado sobre la restricción de acceso al casco antiguo aunque no nombre esa etiqueta.")
		}
	}
	if q.Resident {
		parts = append(parts, "Filtro aplicado sobre lo leído: pasajes que mencionan la condición de residente tal como la publican las fuentes («residente», «empadronado», «propietario», «garaje»), nunca un veredicto.")
	}
	if q.Grep != "" {
		parts = append(parts, "Filtro aplicado sobre lo leído: texto «"+q.Grep+"» en la referencia, el encabezamiento o el texto del pasaje.")
	}
	if truncated {
		parts = append(parts, "El límite pedido cortó la lista (--limit "+strconv.Itoa(q.Limit)+"): hay más pasajes publicados que los servidos.")
	}
	notice := strings.Join(parts, " ")
	return &notice
}

// zbeLabelPhrase is the phrase of the notice that names the label filter as
// the sources publish it.
func zbeLabelPhrase(label string) string {
	switch label {
	case "0":
		return "pasajes que mencionan la etiqueta CERO"
	case "ECO":
		return "pasajes que mencionan la etiqueta ECO"
	case "C":
		return "pasajes que mencionan la etiqueta C"
	case "B":
		return "pasajes que mencionan la etiqueta B"
	case "NONE":
		return "pasajes que mencionan «sin etiqueta» o «sin distintivo»"
	}
	return label
}
