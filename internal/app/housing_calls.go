package app

// This file holds the use case of the calls row of the housing family
// (`housing calls`, VIV-04): the convocatorias of housing aid the
// Ayuntamiento publishes, crossing three sources (the owner's decision,
// S9): the BDNS grants the existing client returns for the Ayuntamiento as
// emisor, narrowed to the housing ones by what their titles publish; the
// municipal Bono Alquiler Joven call from the news piece, with its amount,
// its conditions and its deadline; and the DOGV references the existing
// source returns for the Ayuntamiento, narrowed the same way. Every call
// carries its status_date equivalent (the date the source publishes it)
// and at least one evidence with URL, and its `open` fact is arithmetic
// over the published dates with the house clock — a call without a
// published deadline has no computed state, never an invented one (P-04,
// L4). No output concludes eligibility and no field asks for or stores
// income, household unit or the person's situation (AGENTS §5.1, S4, S5):
// the presentation layer never talks to the source packages, and the
// eligibility is the órgano's decision.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/filter"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/bdns"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
	"github.com/aam9063/alicante-cli/internal/source/pmva"
)

// housingCallWords are the published-title words the crossing uses to
// narrow what BDNS and the DOGV return to the housing convocatorias. The
// narrowing is word matching over the published title — never a guess a
// person cannot see: meta.notice names the words and the counts of what
// was read and what entered (P-04). The words are Spanish and Valencian
// because the two sources publish in both.
var housingCallWords = []string{"vivienda", "viviendas", "alquiler", "lloguer", "habitatge", "habitatges"}

// housingCallTitleMatches reports whether a published title carries one of
// the housing words, folded.
func housingCallTitleMatches(title string) bool {
	folded := filter.Fold(title)
	for _, word := range housingCallWords {
		if strings.Contains(folded, word) {
			return true
		}
	}
	return false
}

// housingCallsWordsSentence renders the words the narrowing used, for the
// notice.
func housingCallsWordsSentence() string {
	return strings.Join(housingCallWords, ", ")
}

// The constant parts of the calls notice (P-05): what the crossing is, who
// decides, and what no source publishes (S4, L2, L4).
const (
	// HousingCallsStateNotice: the state of a call is arithmetic over the
	// published dates, declared as such.
	HousingCallsStateNotice = "El estado abierto o cerrado de una convocatoria es aritmética sobre las fechas que publica la fuente y la fecha de hoy, no una decisión: quien fija o prorroga el plazo es el órgano que convoca."
	// HousingCallsNoMunicipalListNotice: no per-municipality list exists.
	HousingCallsNoMunicipalListNotice = "No existe un listado público de convocatorias por municipio de EVha ni del Registro de Vivienda de la Comunitat Valenciana (SPIKE-14): lo de Alicante sale de BDNS y de la web municipal."
	// HousingCallsGeneralitatNotice: the Generalitat's own call is per
	// exercise, not per municipality, and this command does not serve it.
	HousingCallsGeneralitatNotice = "La Generalitat publica su propio Bono Alquiler Joven por ejercicio, no por municipio: este comando no sirve la convocatoria de la Generalitat."
)

// HousingCallsQuery is the query of `housing calls` (§5.1, §5.2). It
// carries no personal data and never will (S4): the crossing serves
// published convocatorias, not eligibility decisions.
type HousingCallsQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
	// Open is --open: only the convocatorias whose published deadline
	// covers today. A call without a published deadline cannot prove it
	// is open: it stays out and meta.notice says so, instead of inventing
	// a date (S4, L4).
	Open bool
}

// HousingEvidence is one evidence a call item carries: the date the source
// publishes it and the URL where it is published (AGENTS §5.1, the
// status_date equivalent of the calls row).
type HousingEvidence struct {
	// Date is the published date of the evidence, AAAA-MM-DD; null when
	// the source publishes none for it.
	Date *string `json:"date"`
	// URL is where the evidence is published.
	URL string `json:"url"`
	// Kind is the kind of evidence: noticia, bdns, boletin or pdf.
	Kind string `json:"kind"`
}

// HousingCallSection is one numbered point of the Bono bases, verbatim.
type HousingCallSection struct {
	// Number is the point number of the heading.
	Number string `json:"number"`
	// Heading is the heading of the point, verbatim.
	Heading string `json:"heading"`
	// Lines are the published lines of the point, verbatim.
	Lines []string `json:"lines"`
}

// HousingCallBases are the published bases of the Bono call, as the
// available engine read them. The answer carries them only when the
// engine could decode the PDF: on a machine without the external engine
// the field stays null and meta.notice says what could not be read (L5).
type HousingCallBases struct {
	// URL is the canonical URL of the bases PDF.
	URL string `json:"url"`
	// Engine is the engine identifier that produced the text.
	Engine string `json:"engine"`
	// Pages is the number of pages of the PDF.
	Pages int `json:"pages"`
	// Sections are the numbered points the answer cites, in document
	// order.
	Sections []HousingCallSection `json:"sections"`
}

// HousingCall is one published call of housing aid the answer serves: the
// kind names the source it comes from (bdns, bono or dogv), the published
// title, the organ and the evidence are the source's own, and `open` is
// only ever the arithmetic of the published dates with the house clock
// (L4) — null when the source publishes no deadline. What the source does
// not publish stays out of the item (P-04).
type HousingCall struct {
	// ID is the identifier the source publishes: the BDNS code, the news
	// title as a slug, or the DOGV signatura.
	ID string `json:"id"`
	// Kind is the kind of the call: bdns, bono or dogv.
	Kind string `json:"kind"`
	// Source, SourceURL and RetrievedAt are the provenance of the item
	// (P-05, P-08).
	Source      string `json:"source"`
	SourceURL   string `json:"source_url"`
	RetrievedAt string `json:"retrieved_at"`
	// Title is the published title, verbatim.
	Title string `json:"title"`
	// URL is the page the source itself publishes for the call.
	URL string `json:"url"`
	// Organ is the órgano the source publishes.
	Organ string `json:"organ"`
	// StatusDate is the date the source publishes the item, AAAA-MM-DD:
	// the status_date equivalent the calls row carries.
	StatusDate string `json:"status_date"`
	// OpenFrom and OpenTo are the window the source publishes, null when
	// it publishes none.
	OpenFrom *string `json:"open_from"`
	OpenTo   *string `json:"open_to"`
	// Open is the arithmetic of the published dates with the house clock
	// (L4); null when the source publishes no deadline, and never a
	// decision of this command.
	Open *bool `json:"open"`
	// Amount is the published amount line, verbatim (the Bono news).
	Amount *string `json:"amount"`
	// Budget is the published presupuesto (BDNS), null when the source
	// publishes none.
	Budget *float64 `json:"budget"`
	// Conditions are the published condition lines, verbatim (the Bono
	// news); empty for the other kinds.
	Conditions []string `json:"conditions"`
	// Deadline is the published deadline line, verbatim, with the two
	// dates and the submission channel (the Bono news); null for the
	// other kinds.
	Deadline *string `json:"deadline"`
	// Channels are the published submission links, verbatim (the Bono
	// news); empty for the other kinds.
	Channels []HousingLink `json:"channels"`
	// Evidence carries the date the source publishes the item and at
	// least one URL (AGENTS §5.1).
	Evidence []HousingEvidence `json:"evidence"`
	// Bases are the published bases of the Bono call, when the engine
	// could read them here; nil when it could not (L5), with meta.notice
	// saying what could not be read.
	Bases *HousingCallBases `json:"bases,omitempty"`
}

// HousingCallsResult holds the calls with their response meta (§6.1).
type HousingCallsResult struct {
	Calls []HousingCall
	Meta  output.Meta
}

// housingBDNSCall maps one BDNS grant onto the answer item: what the source
// publishes, its evidence, and the arithmetic `open` of the published
// window with the house clock (L4).
func housingBDNSCall(g bdns.Grant, today string) HousingCall {
	open, decidable := windowCovers(today, Grant{OpenFrom: g.OpenFrom, OpenTo: g.OpenTo})
	var openPtr *bool
	if decidable {
		openPtr = &open
	}
	evidence := []HousingEvidence{{
		Date: &g.ReceivedAt,
		URL:  g.URL,
		Kind: "bdns",
	}}
	return HousingCall{
		ID:          g.BDNSCode,
		Kind:        "bdns",
		Source:      g.Source,
		SourceURL:   g.SourceURL,
		RetrievedAt: g.RetrievedAt.Format(time.RFC3339),
		Title:       g.Title,
		URL:         g.URL,
		Organ:       g.Organ,
		StatusDate:  g.ReceivedAt,
		OpenFrom:    g.OpenFrom,
		OpenTo:      g.OpenTo,
		Open:        openPtr,
		Budget:      g.Budget,
		Conditions:  []string{},
		Channels:    []HousingLink{},
		Evidence:    evidence,
	}
}

// housingBonoCall maps the parsed news and — when the machine could read
// them — the parsed bases of the Bono call onto the answer item. The bases
// stay out when the engine could not decode the PDF (L5): the item carries
// what the news publishes and meta.notice says what could not be read.
func housingBonoCall(news pmva.BonoNews, bases *pmva.BonoBases, today string) (HousingCall, error) {
	statusDay, err := bonoNewsStatusDay(news)
	if err != nil {
		return HousingCall{}, err
	}
	open, decidable := windowCovers(today, grantWindowOf(news.OpenFrom, news.OpenTo))
	var openPtr *bool
	if decidable {
		openPtr = &open
	}
	call := HousingCall{
		ID:          pmva.SlugID(news.Title),
		Kind:        "bono",
		Source:      pmva.SourceID,
		SourceURL:   pmva.BonoNewsURL,
		RetrievedAt: news.RetrievedAt.Format(time.RFC3339),
		Title:       news.Title,
		URL:         pmva.BonoNewsURL,
		Organ:       attribution,
		StatusDate:  statusDay,
		OpenFrom:    &news.OpenFrom,
		OpenTo:      &news.OpenTo,
		Open:        openPtr,
		Amount:      &news.Amount,
		Conditions:  append([]string(nil), news.Conditions...),
		Deadline:    &news.Deadline,
		Channels:    make([]HousingLink, 0, len(news.Links)),
		Evidence: []HousingEvidence{
			{Date: &statusDay, URL: pmva.BonoNewsURL, Kind: "noticia"},
			{URL: pmva.BonoBasesURL, Kind: "pdf"},
		},
	}
	for _, link := range news.Links {
		call.Channels = append(call.Channels, HousingLink{Label: link.Label, URL: link.URL})
	}
	if bases != nil {
		call.Bases = housingCallBasesOf(bases)
	}
	return call, nil
}

// grantWindowOf builds the published window the house's own arithmetic
// (windowCovers) reads: the same pointers the source publishes.
func grantWindowOf(from, to string) Grant {
	return Grant{OpenFrom: &from, OpenTo: &to}
}

// bonoNewsStatusDay answers the AAAA-MM-DD day the news stamps the call
// with (the date the source publishes it): the article:published_time
// stamp. An absent or unparsable stamp is a changed web, never a guessed
// day (P-04).
func bonoNewsStatusDay(news pmva.BonoNews) (string, error) {
	if news.PublishedAt == "" {
		return "", errs.New(errs.TypeSourceChanged, pmva.BonoNewsChangedMessage)
	}
	when, err := time.Parse(time.RFC3339, news.PublishedAt)
	if err != nil {
		e := errs.New(errs.TypeSourceChanged, pmva.BonoNewsChangedMessage)
		e.Detail = "la fecha de publicación de la noticia no es legible: " + news.PublishedAt
		return "", e
	}
	return when.Format(dateDayLayout), nil
}

// housingCallBasesOf maps the parsed bases onto the answer block.
func housingCallBasesOf(bases *pmva.BonoBases) *HousingCallBases {
	sections := make([]HousingCallSection, 0, len(bases.Sections))
	for _, s := range bases.Sections {
		sections = append(sections, HousingCallSection{
			Number:  s.Number,
			Heading: s.Heading,
			Lines:   append([]string(nil), s.Lines...),
		})
	}
	return &HousingCallBases{
		URL:      pmva.BonoBasesURL,
		Engine:   bases.Engine,
		Pages:    bases.Pages,
		Sections: sections,
	}
}

// housingDOGVCall maps one DOGV announcement of the Ayuntamiento onto the
// answer item: what the day's number publishes. The DOGV publishes no
// deadline for its announcements, so `open` stays null and meta.notice
// says so (L4); the published title decides whether the announcement is a
// housing one, the same words the BDNS narrowing uses.
func housingDOGVCall(item dogv.Announcement, day dogv.Day) HousingCall {
	published := day.Date
	evidence := []HousingEvidence{{
		Date: &published,
		URL:  item.URL,
		Kind: "boletin",
	}}
	return HousingCall{
		ID:          item.ID,
		Kind:        "dogv",
		Source:      dogv.SourceID,
		SourceURL:   dogv.DayDateURL(day.Date),
		RetrievedAt: day.RetrievedAt.Format(time.RFC3339),
		Title:       item.Title,
		URL:         item.URL,
		Organ:       item.Issuer,
		StatusDate:  day.Date,
		Conditions:  []string{},
		Channels:    []HousingLink{},
		Evidence:    evidence,
	}
}

// HousingCalls answers the convocatorias of housing aid the Ayuntamiento
// publishes (S1, S9): one bounded read of BDNS (the pages already filtered
// by the emisor criterion, narrowed by the published title), the municipal
// Bono call from its news piece and — when the machine can read them — its
// bases, and the DOGV references of the day's number, narrowed the same
// way. A source that fails stops the answer with its typed error, never a
// shorter crossing; the bases PDF that this machine cannot read degrades
// honestly into what the news publishes (L5). The `open` fact of every
// item is arithmetic over the published dates with the house clock (L4),
// and nothing here decides who qualifies (S4, S5).
func (a *App) HousingCalls(ctx context.Context, q HousingCallsQuery) (HousingCallsResult, error) {
	if a.housing == nil {
		return HousingCallsResult{}, errs.New(errs.TypeInternal, "Falta la fuente de los documentos de vivienda: no se puede responder.")
	}
	today := calendarDay(a.now())
	feed, err := a.grants.Grants(ctx, bdns.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HousingCallsResult{}, err
	}
	news, err := a.housing.FetchBonoNews(ctx, pmva.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HousingCallsResult{}, err
	}
	var bases *pmva.BonoBases
	basesReadable := true
	parsedBases, err := a.housing.FetchBonoBases(ctx, pmva.Query{Refresh: q.Refresh, Offline: q.Offline})
	if errors.Is(err, pmva.ErrBonoBasesUnreadableHere) {
		// The bases PDF cannot be read on this machine: the answer still
		// serves the call — what the news publishes is where the deadline
		// lives — and meta.notice says what could not be read and why
		// (L5). Failing the whole answer for a PDF the engine cannot
		// decode would be failing the person twice.
		basesReadable = false
	} else if err != nil {
		return HousingCallsResult{}, err
	} else {
		bases = &parsedBases
	}
	day, err := a.dogv.Announcements(ctx, today, dogv.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return HousingCallsResult{}, err
	}
	bono, err := housingBonoCall(news, bases, today)
	if err != nil {
		return HousingCallsResult{}, err
	}
	calls := make([]HousingCall, 0, len(feed.Grants)+len(day.Items)+1)
	calls = append(calls, bono)
	bdnsRead, bdnsKept := len(feed.Grants), 0
	for _, g := range feed.Grants {
		if !housingCallTitleMatches(g.Title) {
			continue
		}
		calls = append(calls, housingBDNSCall(g, today))
		bdnsKept++
	}
	dogvRead, dogvKept := day.Total, 0
	for _, item := range day.Items {
		if !housingCallTitleMatches(item.Title) {
			continue
		}
		calls = append(calls, housingDOGVCall(item, day))
		dogvKept++
	}
	undated := 0
	served := len(calls)
	if q.Open {
		opened := make([]HousingCall, 0, len(calls))
		for _, call := range calls {
			if call.Open != nil {
				if *call.Open {
					opened = append(opened, call)
				}
				continue
			}
			undated++
		}
		served = len(opened)
		calls = opened
	}
	// news.RetrievedAt, feed.RetrievedAt and day.RetrievedAt, the freshest
	// one, is the moment the answer was assembled (P-08).
	metaRetrieved := news.RetrievedAt
	if feed.RetrievedAt.After(metaRetrieved) {
		metaRetrieved = feed.RetrievedAt
	}
	if day.RetrievedAt.After(metaRetrieved) {
		metaRetrieved = day.RetrievedAt
	}
	meta := output.Meta{
		Source:      pmva.SourceID,
		SourceURL:   pmva.BonoNewsURL,
		RetrievedAt: metaRetrieved.Format(time.RFC3339),
		Stale:       feed.Stale || news.Stale || day.Stale || (bases != nil && bases.Stale),
		Attribution: attribution,
	}
	notice := housingCallsNotice(housingCallsNoticeInput{
		open:          q.Open,
		served:        served,
		undated:       undated,
		bdnsRead:      bdnsRead,
		bdnsKept:      bdnsKept,
		dogvDay:       day.Date,
		today:         today,
		dogvNoPub:     day.NoPublication,
		dogvRead:      dogvRead,
		dogvKept:      dogvKept,
		basesReadable: basesReadable,
		feedPagesRead: feed.PagesRead,
		feedTotal:     feed.Total,
	})
	meta.Notice = &notice
	if news.PublishedAt != "" {
		published := news.PublishedAt
		meta.PublishedAt = &published
	}
	meta = meta.WithAge(a.now())
	return HousingCallsResult{Calls: calls, Meta: meta}, nil
}

// housingCallsNoticeInput carries the counts the notice composes from.
type housingCallsNoticeInput struct {
	open          bool
	served        int
	undated       int
	bdnsRead      int
	bdnsKept      int
	dogvDay       string
	today         string
	dogvNoPub     bool
	dogvRead      int
	dogvKept      int
	basesReadable bool
	feedPagesRead int
	feedTotal     int
}

// housingCallsNotice composes the notice of the response (P-05): the state
// is arithmetic over the published dates and not a decision; no
// per-municipality call list exists from EVha or the Registro de Vivienda
// (SPIKE-14); how the BDNS read was narrowed to the housing ones and why;
// and that the Generalitat publishes its own Bono per exercise, not per
// municipality. The bases this machine cannot read are said, never
// silently dropped (L5), and the reuse conditions of BDNS keep their
// dynamic-data warning on every answer.
func housingCallsNotice(in housingCallsNoticeInput) string {
	var parts []string
	parts = append(parts, HousingCallsStateNotice, HousingCallsNoMunicipalListNotice, HousingCallsGeneralitatNotice)
	var b strings.Builder
	fmt.Fprintf(&b, "El cruce con BDNS se acotó por el título publicado: solo entran las convocatorias cuyo título lleva una de estas palabras — %s — (%d %s del Ayuntamiento leídas en %d %s; %s).",
		housingCallsWordsSentence(), in.bdnsRead, housingCallsCallNoun(in.bdnsRead), in.feedPagesRead, housingCallsPageNoun(in.feedPagesRead), housingCallsKeptPhrase(in.bdnsKept))
	parts = append(parts, b.String())
	if in.dogvNoPub {
		day := in.dogvDay
		if day == "" {
			// A day without publication carries no date of its own; the day
			// the person asked for is the one that has to be named (JD-A-002).
			day = in.today
		}
		parts = append(parts, fmt.Sprintf("El DOGV no publicó número el día %s: esa parte del cruce no lleva anuncios hoy.", day))
	} else {
		parts = append(parts, fmt.Sprintf("El DOGV se consultó en el número del día %s: solo entran sus anuncios del Ayuntamiento, acotados por el mismo título publicado (%d %s leídas; %s).", in.dogvDay, in.dogvRead, housingCallsDispositionNoun(in.dogvRead), housingCallsKeptPhrase(in.dogvKept)))
	}
	if !in.basesReadable {
		parts = append(parts, fmt.Sprintf("Las bases del Bono no se han podido leer en esta máquina: el motor de extracción propio no puede decodificar el texto de ese PDF (%s). La convocatoria del Bono lleva lo que la noticia publica — la cuantía, las condiciones y el plazo —; con la herramienta pdftotext instalada, los puntos de las bases aparecen en la respuesta.", pmva.BonoBasesURL))
	}
	if in.open {
		var f strings.Builder
		fmt.Fprintf(&f, "Filtros aplicados sobre lo leído: solo las convocatorias cuyo plazo publicado cubre hoy (%d %s)", in.served, housingCallsServedNoun(in.served))
		if in.undated > 0 {
			// The dropped ones are NOT served: the notice has to say which
			// box each count belongs to (JD-A-003).
			fmt.Fprintf(&f, "; %d quedan fuera porque la fuente no publica su plazo, y no se asume ninguna apertura", in.undated)
		}
		f.WriteString(".")
		parts = append(parts, f.String())
	}
	parts = append(parts, bdnsNoticeBase)
	return strings.Join(parts, " ")
}

// housingCallsPageNoun is the page-count noun with Spanish agreement.
func housingCallsPageNoun(n int) string {
	if n == 1 {
		return "página"
	}
	return "páginas"
}

// housingCallsCallNoun and its siblings give the notice the right number
// agreement: the notice is the honesty surface, and «1 convocatorias» or
// «1 entraron» reads as a mistake (JD-A-003).
func housingCallsCallNoun(n int) string {
	if n == 1 {
		return "convocatoria"
	}
	return "convocatorias"
}

func housingCallsServedNoun(n int) string {
	if n == 1 {
		return "servida"
	}
	return "servidas"
}

func housingCallsDispositionNoun(n int) string {
	if n == 1 {
		return "disposición"
	}
	return "disposiciones"
}

func housingCallsKeptPhrase(n int) string {
	if n == 1 {
		return "1 entró"
	}
	return fmt.Sprintf("%d entraron", n)
}
