package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/transparencia"
)

// BudgetSource is the fetch interface of the portal of open government the
// use case needs; the real implementation lives in
// internal/source/transparencia.
type BudgetSource interface {
	Fetch(ctx context.Context, q transparencia.Query) (transparencia.Budget, error)
}

// transparenciaBaseEnv is the environment variable the fetch harness uses to
// point the transparencia source at a local fixture server (AGENTS.md §2).
const transparenciaBaseEnv = "ALICANTE_BASE_URL_TRANSPARENCIA"

// budgetNoticePrefix is the first sentence of every `budget` answer: what
// the command serves, whatever the chapter amounts read or not.
const budgetNoticePrefix = "El comando sirve la documentación del ejercicio y las modificaciones de crédito tal como las publica el portal, cada una con su enlace. "

// budgetNoticeAmounts is the amounts sentence when the chapter summaries
// read: where the amounts come from, and the published total.
const budgetNoticeAmounts = "Los importes por capítulo son los que publican los PDF «resumen por capítulos» del presupuesto municipal, con el total que la fuente publica. "

// budgetNoticeTail is the last sentence of every `budget` answer: the rule
// it never breaks — the portal publishes, the command cites (S6: nothing is
// computed).
const budgetNoticeTail = "No se calcula nada: ni desviaciones, ni porcentajes de ejecución."

// budgetNotice is the meta notice of a `budget` answer whose chapter
// summaries read.
const budgetNotice = budgetNoticePrefix + budgetNoticeAmounts + budgetNoticeTail

// budgetChaptersUnreadableFmt is the amounts sentence when the chapter
// summaries could not be read (no pdftotext, an engine that lays their table
// out differently, or a scanned PDF): the documents of the exercise
// still serve, the amounts do not, and the reasons say why — the same
// degradation rule the rest of the repository follows: one part that cannot
// be read does not sink the answer.
const budgetChaptersUnreadableFmt = "No se han podido leer todos los importes por capítulo: %s. "

// budgetDocumentsStill follows that sentence in the notice.
const budgetDocumentsStill = "Los documentos del ejercicio se sirven igualmente, sin esos importes. "

// budgetNoAmounts is the amounts sentence of an exercise whose page links no
// chapter summary of the municipal budget (2018, 2023 and 2026).
const budgetNoAmounts = "La página del ejercicio no enlaza los PDF «resumen por capítulos» del presupuesto municipal: la respuesta no lleva importes. "

// budgetDefaultYearPrefixFmt is the note prepended when no year is asked:
// the exercise served is the newest one the portal publishes.
const budgetDefaultYearPrefixFmt = "Sin --year se sirve el ejercicio %d, el más reciente que el portal publica. "

// WithBudgetSource replaces the transparencia source (tests).
func WithBudgetSource(s BudgetSource) Option {
	return func(a *App) { a.budget = s }
}

// BudgetQuery is the query of the `budget` command (§5.1, §5.2).
type BudgetQuery struct {
	// Year is --year: the exercise to serve. Zero means the newest exercise
	// the portal publishes.
	Year int
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of documents returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// Kind values of a served document: what the portal publishes it as.
const (
	KindPresupuesto  = "presupuesto"
	KindModificacion = "modificacion"
	KindLiquidacion  = "liquidacion"
)

// budgetKind maps the kind the source read from the page onto the contract
// vocabulary; an unknown kind is a changed source and never reaches here.
func budgetKind(kind string) string {
	switch kind {
	case transparencia.KindModificacion:
		return KindModificacion
	case transparencia.KindLiquidacion:
		return KindLiquidacion
	default:
		return KindPresupuesto
	}
}

// BudgetChapter is one chapter row of a chapter-summary PDF, as the source
// publishes it.
type BudgetChapter struct {
	// Budget is the side the document names: ingresos or gastos.
	Budget string `json:"budget"`
	// Chapter is the chapter number the PDF publishes.
	Chapter int `json:"chapter"`
	// Name is the chapter name the PDF publishes, verbatim.
	Name string `json:"name"`
	// Amount is the amount the PDF publishes, verbatim with its Spanish
	// decimal notation («133.176.863,60»); never computed.
	Amount string `json:"amount"`
}

// BudgetItem is one document the portal publishes for an exercise: a
// document of the exercise page (budget or liquidation) or one
// credit-modification document. Every field is what the portal publishes;
// a date it does not publish stays null (P-04).
type BudgetItem struct {
	// ID is the stable identifier of the document.
	ID string `json:"id"`
	// Kind is presupuesto, modificacion or liquidacion.
	Kind string `json:"kind"`
	// Year is the exercise the document belongs to.
	Year int `json:"year"`
	// Organism is the section heading of the documentation page; empty on
	// modification documents.
	Organism string `json:"organism"`
	// Title is the link text the page publishes, verbatim.
	Title string `json:"title"`
	// URL is the link the page publishes, canonical.
	URL string `json:"url"`
	// ApprovedOn is the approval date the exercise page publishes in its
	// introduction; only the documents of the municipal section carry it.
	ApprovedOn *string `json:"approved_on"`
	// PublishedOn is the BOP publication date the page publishes for the
	// exercise, or the date a modification title carries; null when the
	// portal publishes none.
	PublishedOn *string `json:"published_on"`
	// Currency is the currency the PDF names for the amounts («Euros»),
	// served as EUR; null when the document publishes no amounts.
	Currency *string `json:"currency"`
	// Chapters are the chapter rows of a chapter-summary PDF of the
	// municipal budget; null on every other document.
	Chapters []BudgetChapter `json:"chapters"`
	// Total is the total the PDF publishes, verbatim; null on every other
	// document. The source publishes it; this command never derives one.
	Total *string `json:"total"`
}

// BudgetResult holds the documents of the exercise with their response meta
// (§6.1).
type BudgetResult struct {
	// Year is the exercise served: the query year, or the newest the portal
	// publishes when none was asked.
	Year  int
	Items []BudgetItem
	// Note is the part of the notice that only some exercises have: a
	// prórroga, an initial approval, no legible date, or amounts that could
	// not be read. The readable render shows it on its own. Usually empty.
	Note string
	Meta output.Meta
}

// Budget lists what the portal publishes of the budget of one exercise: the
// documents of the exercise page, the credit-modification documents of the
// year, and the chapter amounts of the municipal budget as their PDFs state
// them (S5). One polite fetch per page at most (P-06). A year the portal
// does not publish is an empty list with its meta, never an error (S5), and
// nothing is ever computed (S6): no totals beyond the published one, no
// deviations, no execution percentages.
func (a *App) Budget(ctx context.Context, q BudgetQuery) (BudgetResult, error) {
	if q.Year < 0 || q.Year > 2999 {
		return BudgetResult{}, errs.Newf(errs.TypeUsage,
			"La opción --year espera un año de cuatro cifras (AAAA): %d no lo es.",
			q.Year)
	}
	b, err := a.budget.Fetch(ctx, transparencia.Query{Year: q.Year, Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return BudgetResult{}, err
	}
	items := make([]BudgetItem, 0, len(b.Items))
	for _, d := range b.Items {
		if !containsFold(d.Title, q.Grep) {
			continue
		}
		item := BudgetItem{
			ID:       d.ID,
			Kind:     budgetKind(d.Kind),
			Year:     d.Year,
			Organism: d.Organism,
			Title:    d.Title,
			URL:      d.URL,
			Currency: currencyPtr(d.Currency),
			Total:    d.Total,
		}
		if d.ApprovedOn != nil {
			approved := d.ApprovedOn.String()
			item.ApprovedOn = &approved
		}
		if d.PublishedOn != nil {
			published := d.PublishedOn.String()
			item.PublishedOn = &published
		}
		if len(d.Chapters) > 0 {
			item.Chapters = make([]BudgetChapter, 0, len(d.Chapters))
			for _, c := range d.Chapters {
				item.Chapters = append(item.Chapters, BudgetChapter{
					Budget:  c.Side,
					Chapter: c.Number,
					Name:    c.Name,
					Amount:  c.Amount,
				})
			}
		}
		items = append(items, item)
		if q.Limit > 0 && len(items) >= q.Limit {
			break
		}
	}
	meta := output.Meta{
		Source:      transparencia.SourceID,
		SourceURL:   transparencia.PortalURL,
		RetrievedAt: b.RetrievedAt.Format(time.RFC3339),
		Stale:       b.Stale,
		Attribution: attribution,
		Notice:      budgetNoticePtr(q.Year, b),
	}
	if b.UpdatedAt != nil {
		published := b.UpdatedAt.Format(time.RFC3339)
		meta.PublishedAt = &published
	}
	return BudgetResult{Year: b.Year, Items: items, Note: budgetNote(b), Meta: meta.WithAge(a.now())}, nil
}

// budgetNoticePtr addresses the meta notice: the amounts sentence follows
// what the machine could read — the published ones, or the reasons the
// chapter summaries did not, or that the page links none —, the exercise note
// of the source goes before it, and the default-year note rides when no year
// was asked.
func budgetNoticePtr(asked int, b transparencia.Budget) *string {
	n := budgetNotice
	switch {
	case len(b.ChapterNotes) > 0:
		n = budgetNoticePrefix + fmt.Sprintf(budgetChaptersUnreadableFmt, strings.Join(b.ChapterNotes, "; ")) + budgetDocumentsStill + budgetNoticeTail
	case len(b.Items) > 0 && !carriesAmounts(b.Items):
		n = budgetNoticePrefix + budgetNoAmounts + budgetNoticeTail
	}
	if b.ExerciseNote != "" {
		n = b.ExerciseNote + " " + n
	}
	if asked <= 0 {
		n = fmt.Sprintf(budgetDefaultYearPrefixFmt, b.Year) + n
	}
	return &n
}

// budgetNote joins what is particular of this exercise.
func budgetNote(b transparencia.Budget) string {
	note := b.ExerciseNote
	if len(b.ChapterNotes) > 0 {
		note += " " + fmt.Sprintf(budgetChaptersUnreadableFmt, strings.Join(b.ChapterNotes, "; "))
	}
	return strings.TrimSpace(note)
}

// carriesAmounts reports whether any document brought its chapter amounts.
func carriesAmounts(docs []transparencia.Document) bool {
	for _, d := range docs {
		if len(d.Chapters) > 0 {
			return true
		}
	}
	return false
}

// currencyPtr maps the source currency onto the contract pointer; an empty
// currency is null in the contract, never an empty string (P-04).
func currencyPtr(c string) *string {
	if c == "" {
		return nil
	}
	return &c
}
