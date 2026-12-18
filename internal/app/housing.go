package app

// This file holds the use cases of the housing row implemented so far
// (VIV-01, Ola 5B): the listing of the municipal rental programmes
// (`housing programs`) and the cited requirements of one programme
// (`housing requirements PROGRAMA`). Both serve what the Patronato's
// documents publish, cited, and never decide who qualifies: the
// eligibility is the Patronato's or the Generalitat's decision
// (ARRANQUE §5, S2), the command neither asks for nor stores income,
// household composition or the person's situation (AGENTS.md §5.1, S3),
// and what the source does not publish goes to meta.notice (S4, P-04).
// The presentation layer never talks to internal/source/pmva
// (AGENTS.md §5.1).

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
)

// HousingSource is the fetch interface of the Patronato documents the use
// cases need; the real implementation lives in internal/source/pmva. The
// two Bono fetches (VIV-04) cross the news and the bases of the municipal
// call.
type HousingSource interface {
	FetchProgrammes(ctx context.Context, q pmva.Query) (pmva.ProgrammesPage, error)
	FetchBases(ctx context.Context, q pmva.Query) (pmva.Bases, error)
	FetchCensusProcedures(ctx context.Context, q pmva.Query) ([]pmva.CensusProcedure, error)
	FetchBonoNews(ctx context.Context, q pmva.Query) (pmva.BonoNews, error)
	FetchBonoBases(ctx context.Context, q pmva.Query) (pmva.BonoBases, error)
}

// housingBaseURLEnv is the environment variable the fetch harness uses to
// point the housing source at a local fixture server (AGENTS.md §2:
// `make e2e`).
const housingBaseURLEnv = "ALICANTE_BASE_URL_PMVA"

// The notices of the answers (P-05): what the source does not publish is
// said, never guessed in (S2, S4, P-04), and the eligibility is never
// decided here.
var (
	// HousingProgramsNotice: what the programmes page does not publish,
	// and the handoff of the inscription.
	HousingProgramsNotice = "El portal no publica viviendas disponibles, número de viviendas libres ni resultados de adjudicación: solo los programas y sus requisitos publicados. La inscripción es un handoff: este comando no presenta nada, y la presentación electrónica pide identificación en la Sede. La elegibilidad la decide el Patronato o la Generalitat: este comando solo sirve los requisitos publicados, con su cita. Los programas que publica la Generalitat no salen de esta página y este comando no los sirve: aquí solo están los municipales del Patronato."
	// HousingRequirementsNotice: what the bases and the page do not
	// publish, and where the baremo lives.
	HousingRequirementsNotice = "El estado del expediente no se publica, y el baremo vive en el PDF de las bases, no en HTML: este comando cita las cláusulas del PDF. El portal no publica viviendas libres ni resultados de adjudicación. La elegibilidad la decide el Patronato o la Generalitat: este comando solo sirve los requisitos publicados, con su cita."
)

// HousingCitation is the citation of one published requirement: where it
// comes from, how it is cited and at which URL the document lives.
type HousingCitation struct {
	// Origin is the document the requirement is published in:
	// «pagina_programas» or «bases_generales».
	Origin string `json:"origin"`
	// Citation is the human-readable citation: the published line for the
	// page, the clause number for the bases.
	Citation string `json:"citation"`
	// URL is the canonical URL of the document the citation names.
	URL string `json:"url"`
}

// HousingRequirementGroup is one group of published requirements with the
// citation that names them: the page's own apartado, or one clause of the
// bases. Every line is the source's own wording, verbatim (P-04): the
// requirements are cited, never summarized, and never turned into a
// decision (S2).
type HousingRequirementGroup struct {
	// Citation carries the origin, the citation and the URL of the group.
	Citation HousingCitation `json:"citation"`
	// Lines are the published lines of the group, verbatim.
	Lines []string `json:"lines"`
}

// HousingLink is one published channel of the handoff, verbatim.
type HousingLink struct {
	// Label is the anchor text of the channel, verbatim.
	Label string `json:"label"`
	// URL is the link target exactly as the page publishes it.
	URL string `json:"url"`
}

// HousingRegistration is the how-to-register handoff of the listing: the
// published channels, verbatim, and the notice that says this program
// presents nothing.
type HousingRegistration struct {
	// Notice is the handoff sentence of the answer.
	Notice string `json:"notice"`
	// Electronic are the published electronic channels, verbatim.
	Electronic []HousingLink `json:"electronic"`
	// InPerson are the published in-person lines, verbatim.
	InPerson []string `json:"in_person"`
}

// HousingProgram is one published programme of the Patronato: its h4
// heading verbatim, its published requirements with their citation, and
// the published channels to register. What the page does not publish
// stays out of the item (P-04).
type HousingProgram struct {
	// ID is the stable identifier of the programme: the folded published
	// name as a slug.
	ID string `json:"id"`
	// Source, SourceURL and RetrievedAt are the provenance of the item
	// (P-05, P-08).
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	RetrievedAt string `json:"retrieved_at"`
	// Name is the h4 heading of the programme, verbatim.
	Name string `json:"name"`
	// Owner is the body that decides over the programme. This source
	// serves the Patronato's own programmes; the decision of eligibility
	// is never this command's.
	Owner string `json:"owner"`
	// Requirements are the published requirements of the programme, cited
	// to the page.
	Requirements []HousingRequirementGroup `json:"requirements"`
	// HowToRegister is the published handoff to register.
	HowToRegister HousingRegistration `json:"how_to_register"`
}

// housingPageCitation is the citation of the requirements the programmes
// page publishes for one programme: the page's own apartado, the
// published line as the human-readable citation.
func housingPageCitation(name string) HousingCitation {
	return HousingCitation{
		Origin:   "pagina_programas",
		Citation: "Página «Alquiler de viviendas sociales» del Ayuntamiento, apartado «" + name + "»",
		URL:      pmva.ProgrammesURL,
	}
}

// housingGroupCount is the count phrase of the degraded notice with
// Spanish agreement.
func housingGroupCount(n int) string {
	if n == 1 {
		return "1 grupo"
	}
	return fmt.Sprintf("%d grupos", n)
}

// housingUnreadableBasesNotice composes the notice of the degraded
// answer, the one that carries the bases PDF unreadable on this machine:
// what could be read (the page's requirements, cited), what could not be
// read and why (the built-in engine cannot decode that PDF's text, with
// the published link), how the clause citations come back (pdftotext
// installed), and how many citations the answer carries — the bases add
// none here, none is invented and none is silently dropped (P-04). The
// eligibility is never decided here (S2).
func housingUnreadableBasesNotice(pageGroups int) string {
	return fmt.Sprintf(
		"Las cláusulas de las bases generales del censo no se han podido leer en esta máquina: el motor de extracción propio no puede decodificar el texto de ese PDF (%s). Esta respuesta lleva solo los requisitos que la página de programas publica, con su cita: %s de la página y 0 de las bases; no se cita ninguna cláusula de ellas y no se inventa ninguna. Con la herramienta pdftotext instalada, las citas de las cláusulas de las bases aparecen en la respuesta. La elegibilidad la decide el Patronato o la Generalitat: este comando solo sirve los requisitos publicados, con su cita.",
		pmva.BasesURL, housingGroupCount(pageGroups))
}

// HousingProgramsQuery is the query of `housing programs` (§5.1, §5.2).
// It carries no personal data and never will (S3): the source publishes
// programmes, not eligibility decisions.
type HousingProgramsQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// Limit caps the number of programmes; zero means no cap.
	Limit int
}

// HousingProgramsResult holds the programmes with their response meta
// (§6.1).
type HousingProgramsResult struct {
	Programs []HousingProgram
	Meta     output.Meta
}

// HousingRequirementsQuery is the query of `housing requirements
// PROGRAMA`. Programme takes the published name of a programme or its
// identifier. It carries no personal data (S3).
type HousingRequirementsQuery struct {
	// Programme is the programme asked for.
	Programme string
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// HousingRequirementsAnswer is the single data item of the requirements
// answer: the programme asked for, its requirements grouped by the
// document and the citation that names them.
type HousingRequirementsAnswer struct {
	// ID is the identifier of the programme asked for.
	ID string `json:"id"`
	// Programme is the published name of the programme, verbatim.
	Programme string `json:"programme"`
	// Source, SourceURL and RetrievedAt are the provenance of the item
	// (P-05, P-08): the bases PDF is the document the answer cites.
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	RetrievedAt string `json:"retrieved_at"`
	// Owner is the body that decides over the programme.
	Owner string `json:"owner"`
	// Requirements are the published requirements, grouped and cited:
	// the page's own apartado, the common requirements of clause 9ª, the
	// programme's specific apartado of clause 9ª, and the clauses the
	// bases publish around them (8ª, 12ª, 13ª, 19ª, 20ª).
	Requirements []HousingRequirementGroup `json:"requirements"`
}

// HousingRequirementsResult holds the answer with its response meta
// (§6.1).
type HousingRequirementsResult struct {
	Answer HousingRequirementsAnswer
	Meta   output.Meta
}

// WithHousingSource replaces the housing source (tests).
func WithHousingSource(s HousingSource) Option {
	return func(a *App) { a.housing = s }
}

// housingBasesCitation is the prefix of every bases citation: the
// document the bases clauses live in, the one the capture documents
// (SPIKE-14).
func housingBasesCitation(what string) string {
	return "Bases generales del censo del Patronato (Junta General de 6-8-2024), " + what
}

// HousingPrograms answers the listing of the municipal rental programmes
// (S1): one polite fetch of the programmes page (P-06), the programmes
// with their published requirements verbatim and their citation, the
// published channels to register, and the meta block with source,
// freshness and notice (P-05, P-08).
func (a *App) HousingPrograms(ctx context.Context, q HousingProgramsQuery) (HousingProgramsResult, error) {
	if a.housing == nil {
		return HousingProgramsResult{}, errs.New(errs.TypeInternal, "Falta la fuente de los documentos de vivienda: no se puede responder.")
	}
	page, err := a.housing.FetchProgrammes(ctx, pmva.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HousingProgramsResult{}, err
	}
	programs := make([]HousingProgram, 0, len(page.Programmes))
	for _, published := range page.Programmes {
		programs = append(programs, housingProgramOf(published, page.Presentation, page.RetrievedAt))
	}
	if q.Limit > 0 && len(programs) > q.Limit {
		programs = programs[:q.Limit]
	}
	meta := output.Meta{
		Source:      pmva.SourceID,
		SourceURL:   pmva.ProgrammesURL,
		RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
		Stale:       page.Stale,
		Attribution: attribution,
		Notice:      &HousingProgramsNotice,
	}
	if page.PublishedAt != "" {
		published := page.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return HousingProgramsResult{Programs: programs, Meta: meta}, nil
}

// housingProgramOf maps one published programme onto the answer entity:
// its requirements cited to the page's own apartado, and the published
// channels of the handoff.
func housingProgramOf(published pmva.Programme, presentation pmva.Presentation, retrievedAt time.Time) HousingProgram {
	return HousingProgram{
		ID:            published.ID,
		Source:        pmva.SourceID,
		SourceURL:     pmva.ProgrammesURL,
		RetrievedAt:   retrievedAt.Format(time.RFC3339),
		Name:          published.Name,
		Owner:         "PMVA",
		Requirements:  []HousingRequirementGroup{{Citation: housingPageCitation(published.Name), Lines: published.Lines}},
		HowToRegister: housingRegistrationOf(presentation),
	}
}

// housingProgramMatch answers the published programme a query names: the
// published name or the identifier, folded, exact first and then as a
// substring. Zero matches answer a not_found that lists the published
// names (S2: no guessing); several matches answer a usage error with the
// candidates, never a silent pick.
func (a *App) housingProgramMatch(published []pmva.Programme, query string) (pmva.Programme, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return pmva.Programme{}, errs.New(errs.TypeUsage, "Falta el programa: ejecuta `alicante housing requirements <PROGRAMA>`. Los programas publicados salen en `alicante housing programs`.")
	}
	folded := filter.Fold(query)
	var exact, contains []pmva.Programme
	for _, p := range published {
		switch name := filter.Fold(p.Name); {
		case name == folded || p.ID == folded:
			exact = append(exact, p)
		case strings.Contains(name, folded) || strings.Contains(p.ID, folded):
			contains = append(contains, p)
		}
	}
	switch {
	case len(exact) == 1:
		return exact[0], nil
	case len(exact) > 1:
		return pmva.Programme{}, errs.Newf(errs.TypeUsage, "El programa %q encaja con varios publicados: %s. Nombra uno concreto.", query, publishedNames(exact))
	case len(contains) == 1:
		return contains[0], nil
	case len(contains) > 1:
		return pmva.Programme{}, errs.Newf(errs.TypeUsage, "El programa %q encaja con varios publicados: %s. Nombra uno concreto.", query, publishedNames(contains))
	}
	return pmva.Programme{}, errs.Newf(errs.TypeNotFound, "No hay ningún programa %q en lo que el Patronato publica: los programas publicados son %s. Este comando no adivina programas.", query, publishedNames(published))
}

// publishedNames renders the published programme names for an honest
// error message.
func publishedNames(programs []pmva.Programme) string {
	names := make([]string, 0, len(programs))
	for _, p := range programs {
		names = append(names, "«"+p.Name+"»")
	}
	return strings.Join(names, ", ")
}

// housingRegistrationOf maps the published presentation block onto the
// handoff: the published channels verbatim, and the notice that says this
// program presents nothing (P-03).
func housingRegistrationOf(presentation pmva.Presentation) HousingRegistration {
	electronic := make([]HousingLink, 0, len(presentation.Electronic))
	for _, link := range presentation.Electronic {
		electronic = append(electronic, HousingLink{Label: link.Label, URL: link.URL})
	}
	inPerson := make([]string, 0, len(presentation.InPerson))
	inPerson = append(inPerson, presentation.InPerson...)
	return HousingRegistration{
		Notice:     "La inscripción se presenta en los canales que la página publica: este comando no presenta nada. La presentación electrónica se hace en la Sede del Ayuntamiento con identificación; la tramitación es del Patronato (pmvalicante.org), donde prestan asistencia personalizada.",
		Electronic: electronic,
		InPerson:   inPerson,
	}
}

// HousingRequirements answers the cited requirements of one programme
// (S1): the page's own apartado, the common requirements of clause 9ª,
// the programme's specific apartado of clause 9ª and the clauses the
// bases publish around them, each with its citation (the clause number
// for the bases, the published line for the page), plus the source, the
// date and the URL. The eligibility is never decided here (S2, S3).
func (a *App) HousingRequirements(ctx context.Context, q HousingRequirementsQuery) (HousingRequirementsResult, error) {
	if a.housing == nil {
		return HousingRequirementsResult{}, errs.New(errs.TypeInternal, "Falta la fuente de los documentos de vivienda: no se puede responder.")
	}
	fetch := pmva.Query{Refresh: q.Refresh, Offline: q.Offline}
	page, err := a.housing.FetchProgrammes(ctx, fetch)
	if err != nil {
		return HousingRequirementsResult{}, err
	}
	published, err := a.housingProgramMatch(page.Programmes, q.Programme)
	if err != nil {
		return HousingRequirementsResult{}, err
	}
	bases, err := a.housing.FetchBases(ctx, fetch)
	if errors.Is(err, pmva.ErrBasesUnreadableHere) {
		// The bases PDF cannot be read on this machine: the available
		// engine cannot decode its text, and pdftotext is not installed.
		// The answer composes what could be read — the requirements the
		// programmes page publishes, with their apartado citation — and
		// meta.notice says, in Spanish, what could not be read, why, and
		// that installing pdftotext brings the clause citations back
		// (P-04: no clause is invented and none is silently dropped; the
		// provenance of the degraded answer is the page, the only
		// document it cites). Nothing stops unless nothing at all is
		// readable: a lost page is still a changed web.
		answer := HousingRequirementsAnswer{
			ID:          published.ID,
			Programme:   published.Name,
			Source:      pmva.SourceID,
			SourceURL:   pmva.ProgrammesURL,
			RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
			Owner:       "PMVA",
			Requirements: []HousingRequirementGroup{
				{Citation: housingPageCitation(published.Name), Lines: published.Lines},
			},
		}
		meta := output.Meta{
			Source:      pmva.SourceID,
			SourceURL:   pmva.ProgrammesURL,
			RetrievedAt: page.RetrievedAt.Format(time.RFC3339),
			Stale:       page.Stale,
			Attribution: attribution,
		}
		notice := housingUnreadableBasesNotice(len(answer.Requirements))
		meta.Notice = &notice
		if page.PublishedAt != "" {
			published := page.PublishedAt
			meta.PublishedAt = &published
		}
		meta = meta.WithAge(a.now())
		return HousingRequirementsResult{Answer: answer, Meta: meta}, nil
	}
	if err != nil {
		return HousingRequirementsResult{}, err
	}
	answer := HousingRequirementsAnswer{
		ID:          published.ID,
		Programme:   published.Name,
		Source:      pmva.SourceID,
		SourceURL:   pmva.BasesURL,
		RetrievedAt: bases.RetrievedAt.Format(time.RFC3339),
		Owner:       "PMVA",
	}
	// The page's own apartado, verbatim, with the published line as the
	// citation.
	answer.Requirements = append(answer.Requirements, HousingRequirementGroup{
		Citation: housingPageCitation(published.Name),
		Lines:    published.Lines,
	})
	// The bases clauses, cited clause by clause (L3).
	var clauseNine *pmva.Clause
	var clauseEight, clauseTwelve, clauseThirteen, clauseNineteen, clauseTwenty *pmva.Clause
	for i, clause := range bases.Clauses {
		c := &bases.Clauses[i]
		switch clause.Number {
		case "8":
			clauseEight = c
		case "9":
			clauseNine = c
		case "12":
			clauseTwelve = c
		case "13":
			clauseThirteen = c
		case "19":
			clauseNineteen = c
		case "20":
			clauseTwenty = c
		}
	}
	if clauseNine != nil {
		access, err := pmva.ClauseNine(clauseNine.Text)
		if err != nil {
			return HousingRequirementsResult{}, err
		}
		answer.Requirements = append(answer.Requirements, HousingRequirementGroup{
			Citation: HousingCitation{
				Origin:   "bases_generales",
				Citation: housingBasesCitation("cláusula 9ª, requisitos comunes"),
				URL:      pmva.BasesURL,
			},
			Lines: access.Common,
		})
		section, found := sectionOf(access.Sections, published.Name)
		if !found && len(access.Sections) > 0 {
			// The bases publish specific sections and none of them folds into
			// the programme the person asked for: the PDF changed its shape,
			// and serving the common requirements as if they were the whole
			// answer would be the shorter answer P-04 forbids (JD-A-001).
			e := errs.New(errs.TypeSourceChanged, "Las bases generales del censo ya no llevan el apartado del programa «"+published.Name+"» con la forma que la captura documenta.")
			e.Detail = "apartados publicados en la cláusula 9ª: " + housingSectionHeadings(access.Sections)
			return HousingRequirementsResult{}, e
		}
		if found {
			answer.Requirements = append(answer.Requirements, HousingRequirementGroup{
				Citation: HousingCitation{
					Origin:   "bases_generales",
					Citation: housingBasesCitation("cláusula 9ª, apartado " + section.Letter + " («" + section.Heading + "»)"),
					URL:      pmva.BasesURL,
				},
				Lines: section.Lines,
			})
		}
	}
	for _, clause := range []*pmva.Clause{clauseEight, clauseTwelve, clauseThirteen, clauseNineteen, clauseTwenty} {
		if clause == nil {
			continue
		}
		answer.Requirements = append(answer.Requirements, HousingRequirementGroup{
			Citation: HousingCitation{
				Origin:   "bases_generales",
				Citation: housingBasesCitation("cláusula " + clause.Number + "ª («" + clause.Heading + "»)"),
				URL:      pmva.BasesURL,
			},
			Lines: linesOf(clause.Text),
		})
	}
	meta := output.Meta{
		Source:      pmva.SourceID,
		SourceURL:   pmva.BasesURL,
		RetrievedAt: bases.RetrievedAt.Format(time.RFC3339),
		Stale:       bases.Stale,
		Attribution: attribution,
		Notice:      &HousingRequirementsNotice,
	}
	if page.PublishedAt != "" {
		published := page.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return HousingRequirementsResult{Answer: answer, Meta: meta}, nil
}

// housingSectionHeadings names the specific sections the bases publish, for
// the detail of a shape failure.
func housingSectionHeadings(sections []pmva.SpecificSection) string {
	parts := make([]string, 0, len(sections))
	for _, s := range sections {
		parts = append(parts, s.Letter+". "+s.Heading)
	}
	return strings.Join(parts, " · ")
}

// sectionOf answers the specific section of clause 9ª the bases give a
// published programme: the section whose folded heading the published
// programme name contains, folded. No match answers found=false, and the
// caller answers source_changed when the bases do publish sections: a
// programme without its section would be a shorter answer served in silence.
func sectionOf(sections []pmva.SpecificSection, programme string) (pmva.SpecificSection, bool) {
	folded := filter.Fold(programme)
	for _, s := range sections {
		if strings.Contains(folded, filter.Fold(s.Heading)) {
			return s, true
		}
	}
	return pmva.SpecificSection{}, false
}

// linesOf splits a published region into its lines, without the empty
// ones.
func linesOf(text string) []string {
	lines := make([]string, 0, 8)
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
