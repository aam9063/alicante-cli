package app

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/boe"
	"github.com/aam9063/alicante-cli/internal/source/dogv"
)

// This file holds the use case of the `bulletin` row: the Ayuntamiento's
// announcements in each official bulletin. The BOE branch (PUB-03) talks to
// internal/source/boe and the DOGV branch (PUB-04) to internal/source/dogv,
// each filtered by its own emisor criterion inside its source (S5). The
// presentation layer never talks to the source packages (AGENTS.md §5.1),
// and the use case keeps nothing beyond the returned structs: no database,
// no persistent cache (S7), the in-process TTL cache of each source is all
// there is.

// BOESource is the fetch interface of the BOE source the use case needs; the
// real implementation lives in internal/source/boe.
type BOESource interface {
	Announcements(ctx context.Context, date string, q boe.Query) (boe.Day, error)
}

// boeBaseURLEnv is the environment variable the fetch harness uses to point
// the BOE source at a local fixture server (AGENTS.md §2: `make e2e`).
const boeBaseURLEnv = "ALICANTE_BASE_URL_BOE"

// dogvBaseURLEnv is the environment variable the fetch harness uses to point
// the DOGV source at a local fixture server (AGENTS.md §2: `make e2e`).
const dogvBaseURLEnv = "ALICANTE_BASE_URL_DOGV"

// boeAttribution is the attribution the reuse conditions of the AEBOE demand:
// the citation of the data source (docs/legal.md EXT-BOE, aviso legal leído
// el 2026-12-10).
const boeAttribution = "Agencia Estatal Boletín Oficial del Estado"

// bulletinMaxRangeDays bounds the --since walk (S8): the API serves the
// sumario of one day per request, so a range walks at most one week and the
// notice says when the cap applied. The most recent days are the ones kept.
const bulletinMaxRangeDays = 7

// boeCitationNotice is the part of meta.notice the reuse conditions and P-07
// demand: the citation of the source and the on-the-fly rule.
const boeCitationNotice = "Fuente de los datos: Agencia Estatal Boletín Oficial del Estado. Los anuncios se muestran al vuelo y no se guardan en el equipo."

// DOGVSource is the fetch interface of the DOGV source the use case needs;
// the real implementation lives in internal/source/dogv.
type DOGVSource interface {
	Announcements(ctx context.Context, date string, q dogv.Query) (dogv.Day, error)
}

// dogvAttribution is the attribution the aviso legal of the DOGV and P-05
// demand: the official journal the data comes from (docs/legal.md EXT-DOGV,
// aviso legal leído el 2026-12-10).
const dogvAttribution = "Diari Oficial de la Generalitat Valenciana"

// dogvLangNotice is the sentence of meta.notice the single-language rule
// demands (S6): which edition is served and that nothing is translated or
// merged.
const dogvLangNotice = "Se sirve la edición en castellano (lang=es): el DOGV publica cada anuncio también en valenciano y aquí no se traduce ni se fusiona."

// dogvOnTheFlyNotice is the P-07 sentence of meta.notice: the DOGV publishes
// edictos of third parties, so nothing of the announcements is kept.
const dogvOnTheFlyNotice = "Los anuncios se muestran al vuelo y no se guardan en el equipo."

// BulletinQuery is the query of the `bulletin boe` command (§5.1, §5.2).
type BulletinQuery struct {
	// Since is --since: the first day of the walk, which ends today. The
	// walk is bounded (S8).
	Since *model.Date
	// Grep is a plain-text filter over the title, never a regex (§5.2).
	Grep string
	// Limit caps the number of entries returned (§5.2); zero means no cap.
	Limit int
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BulletinResult holds the entries with their response meta (§6.1).
type BulletinResult struct {
	Entries []model.BulletinEntry
	Meta    output.Meta
}

// WithBOESource replaces the BOE source (tests).
func WithBOESource(s BOESource) Option {
	return func(a *App) { a.boe = s }
}

// BulletinBOE answers `bulletin boe` (PUB-03): one polite fetch per day of
// the walk (P-06), the day filtered by the emisor criterion of the source,
// the query filters applied over the titles, and the meta block with source,
// freshness and the consulted range (P-05, P-08, S8). A day where the
// Ayuntamiento publishes nothing is an empty list with its meta, never an
// error (S5); the failure of a day is the failure of the answer (S11).
func (a *App) BulletinBOE(ctx context.Context, q BulletinQuery) (BulletinResult, error) {
	if q.Limit < 0 {
		return BulletinResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	first, last, capped, err := a.bulletinRange(q.Since)
	if err != nil {
		return BulletinResult{}, err
	}
	var (
		entries   []model.BulletinEntry
		retrieved time.Time
		stale     bool
		missing   []string
	)
	for day := first; !day.Time().After(last.Time()); {
		d, err := a.boe.Announcements(ctx, day.Time().Format(boe.DayLayout), boe.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return BulletinResult{}, err
		}
		if d.NoPublication {
			missing = append(missing, day.String())
		}
		dayEntries, err := bulletinEntries(d)
		if err != nil {
			return BulletinResult{}, err
		}
		entries = append(entries, dayEntries...)
		if d.RetrievedAt.After(retrieved) {
			retrieved = d.RetrievedAt
		}
		stale = stale || d.Stale
		next := day.Time().AddDate(0, 0, 1)
		day = model.NewDate(next.Year(), next.Month(), next.Day())
	}
	meta := output.Meta{
		Source:      boe.SourceID,
		SourceURL:   boe.SumarioURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       stale,
		Attribution: boeAttribution,
		Notice:      ptrNotice(boeRangeNotice(first, last, capped, missing)),
	}
	meta = meta.WithAge(a.now())
	return BulletinResult{Entries: filterBulletin(entries, q), Meta: meta}, nil
}

// bulletinRange turns --since into the bounded range of days the walk asks
// (S8): today's sumario alone by default, from --since to today otherwise,
// capped at the last bulletinMaxRangeDays days.
func (a *App) bulletinRange(since *model.Date) (model.Date, model.Date, bool, error) {
	today := a.todayMadrid()
	if since == nil {
		return today, today, false, nil
	}
	if since.Time().After(today.Time()) {
		return model.Date{}, model.Date{}, false, errs.New(errs.TypeUsage, "La fecha --since no puede ser posterior a hoy: los sumarios del BOE se consultan del pasado hacia hoy.")
	}
	first := *since
	cutoff := today.Time().AddDate(0, 0, -(bulletinMaxRangeDays - 1))
	if since.Time().Before(cutoff) {
		return model.NewDate(cutoff.Year(), cutoff.Month(), cutoff.Day()), today, true, nil
	}
	return first, today, false, nil
}

// todayMadrid is today in the zone the BOE publishes in (ARRANQUE §4).
func (a *App) todayMadrid() model.Date {
	y, m, d := a.now().In(model.Madrid()).Date()
	return model.NewDate(y, m, d)
}

// BulletinDOGV answers `bulletin dogv` (PUB-04): one polite fetch per day of
// the walk (P-06), the day filtered by the emisor criterion of the source,
// the query filters applied over the titles, and the meta block with source,
// freshness and the consulted range (P-05, P-08, S8). A day where the
// Ayuntamiento publishes nothing is an empty list with its meta, never an
// error (S5); the failure of a day is the failure of the answer (S11).
func (a *App) BulletinDOGV(ctx context.Context, q BulletinQuery) (BulletinResult, error) {
	if q.Limit < 0 {
		return BulletinResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	first, last, capped, err := a.bulletinRange(q.Since)
	if err != nil {
		return BulletinResult{}, err
	}
	var (
		entries   []model.BulletinEntry
		retrieved time.Time
		stale     bool
		noNumber  int
	)
	for day := first; !day.Time().After(last.Time()); {
		d, err := a.dogv.Announcements(ctx, day.Time().Format(dogv.DayLayout), dogv.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return BulletinResult{}, err
		}
		if d.NoPublication {
			noNumber++
		}
		dayEntries, err := dogvEntries(d)
		if err != nil {
			return BulletinResult{}, err
		}
		entries = append(entries, dayEntries...)
		if d.RetrievedAt.After(retrieved) {
			retrieved = d.RetrievedAt
		}
		stale = stale || d.Stale
		next := day.Time().AddDate(0, 0, 1)
		day = model.NewDate(next.Year(), next.Month(), next.Day())
	}
	meta := output.Meta{
		Source:      dogv.SourceID,
		SourceURL:   dogv.DayURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Stale:       stale,
		Attribution: dogvAttribution,
		Notice:      ptrNotice(dogvRangeNotice(first, last, capped, noNumber)),
	}
	meta = meta.WithAge(a.now())
	return BulletinResult{Entries: filterBulletin(entries, q), Meta: meta}, nil
}

// bulletinEntries maps one day's announcements onto §4 BulletinEntry. The
// date the API stamps is the entry's date (P-04); the day endpoint consulted
// is the entry's provenance.
func bulletinEntries(d boe.Day) ([]model.BulletinEntry, error) {
	if d.NoPublication {
		// A day without BOE carries no entries and is no error (PUB-07).
		return nil, nil
	}
	t, err := time.Parse(boe.DayLayout, d.Date)
	if err != nil {
		return nil, errs.Newf(errs.TypeSourceChanged,
			"La API del BOE ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+API+del+BOE+ha+cambiado")
	}
	stamped := model.NewDate(t.Year(), t.Month(), t.Day())
	entries := make([]model.BulletinEntry, 0, len(d.Items))
	for _, item := range d.Items {
		kind := item.Section
		if item.Epigraph != "" {
			kind = item.Section + " · " + item.Epigraph
		}
		entry := model.BulletinEntry{
			Base: model.Base{
				ID:          item.ID,
				Source:      boe.SourceID,
				SourceURL:   boe.SumarioDayURL(d.Date),
				RetrievedAt: d.RetrievedAt,
			},
			Bulletin: model.BulletinBOE,
			Date:     stamped,
			Title:    item.Title,
			Kind:     &kind,
			URL:      item.URL,
		}
		if d.Number != "" {
			number := d.Number
			entry.Number = &number
		}
		if item.Issuer != "" {
			issuer := item.Issuer
			entry.Issuer = &issuer
		}
		if item.PDFURL != "" {
			pdf := item.PDFURL
			entry.PDFURL = &pdf
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// dogvEntries maps one day's DOGV announcements onto §4 BulletinEntry. The
// date the API stamps (fechaSumario) is the entry's date (P-04) and the day
// endpoint consulted is the entry's provenance. There is no PDFURL: the
// DOGV serves none through this source (robots.txt forbids /datos/).
func dogvEntries(d dogv.Day) ([]model.BulletinEntry, error) {
	if d.NoPublication {
		// A weekend or a holiday: the API answers an empty document and the
		// day simply has no DOGV. No entries, no error (PUB-06).
		return nil, nil
	}
	t, err := time.Parse(dogv.DayLayout, d.Date)
	if err != nil {
		return nil, errs.Newf(errs.TypeSourceChanged,
			"La API del DOGV ha cambiado de forma. Repórtalo aquí: https://github.com/aam9063/alicante-cli/issues/new?title=La+API+del+DOGV+ha+cambiado")
	}
	stamped := model.NewDate(t.Year(), t.Month(), t.Day())
	entries := make([]model.BulletinEntry, 0, len(d.Items))
	for _, item := range d.Items {
		kind := item.Kind
		entry := model.BulletinEntry{
			Base: model.Base{
				ID:          item.ID,
				Source:      dogv.SourceID,
				SourceURL:   dogv.DayDateURL(d.Date),
				RetrievedAt: d.RetrievedAt,
			},
			Bulletin: model.BulletinDOGV,
			Date:     stamped,
			Title:    item.Title,
			URL:      item.URL,
		}
		if d.Number != "" {
			number := d.Number
			entry.Number = &number
		}
		if item.Issuer != "" {
			issuer := item.Issuer
			entry.Issuer = &issuer
		}
		if kind != "" {
			entry.Kind = &kind
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// ptrNotice addresses a notice for the meta pointer.
func ptrNotice(text string) *string { return &text }

// boeRangeNotice is the honest range sentence of meta.notice (S8): what was
// consulted, the cap when it applied, the days without BOE by their date
// (PUB-07), and the citation and P-07 sentences the reuse conditions and the
// edicto rule demand.
func boeRangeNotice(first, last model.Date, capped bool, missing []string) string {
	var b strings.Builder
	if first == last {
		b.WriteString("Se consultó el sumario del BOE del " + first.String() + ". ")
	} else {
		b.WriteString("Se consultaron los sumarios del BOE del " + first.String() + " al " + last.String() + ". ")
	}
	if capped {
		b.WriteString("El rango --since se acota a 7 días: la API del BOE sirve el sumario de un día por petición. ")
	}
	switch len(missing) {
	case 0:
	case 1:
		b.WriteString("El BOE no tiene sumario del " + missing[0] + ": no hay anuncios que leer de ese día. ")
	default:
		b.WriteString("El BOE no tiene sumario de estos días: " + strings.Join(missing, ", ") + ". No hay anuncios que leer de ellos. ")
	}
	b.WriteString(boeCitationNotice)
	return b.String()
}

// dogvRangeNotice is the honest range sentence of meta.notice for the DOGV
// (S8, S6, P-07): what was consulted, the cap when it applied, which edition
// is served, and the on-the-fly rule the notification edicts demand.
func dogvRangeNotice(first, last model.Date, capped bool, noNumber int) string {
	var b strings.Builder
	if first == last {
		b.WriteString("Se consultó el DOGV del " + first.String() + ". ")
	} else {
		b.WriteString("Se consultaron los números del DOGV del " + first.String() + " al " + last.String() + ". ")
	}
	if capped {
		b.WriteString("El rango --since se acota a 7 días: la API del DOGV sirve un número por día. ")
	}
	if noNumber > 0 {
		b.WriteString("El DOGV no publicó número en " + strconv.Itoa(noNumber) + " de esos días (fin de semana o festivo): no hay anuncios que leer de ellos. ")
	}
	b.WriteString(dogvLangNotice + " ")
	b.WriteString(dogvOnTheFlyNotice)
	return b.String()
}

// filterBulletin applies the query to the source order: plain-text grep and
// then the limit (§5.2).
func filterBulletin(entries []model.BulletinEntry, q BulletinQuery) []model.BulletinEntry {
	out := make([]model.BulletinEntry, 0, len(entries))
	for _, entry := range entries {
		if !bulletinMatches(entry.Title, q.Grep) {
			continue
		}
		out = append(out, entry)
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
	}
	return out
}

// bulletinMatches is a plain-text contains over the title, insensitive to
// case; it is never a regular expression (§5.2).
func bulletinMatches(title, grep string) bool {
	if grep == "" {
		return true
	}
	return strings.Contains(strings.ToLower(title), strings.ToLower(grep))
}

// BulletinBOP answers `bulletin bop`: the references to the BOP that the
// Ayuntamiento publishes in its own pages, never a listing of the BOP itself.
//
// The Diputación's robots.txt forbids the seven BOP routes and /bop2/ answers
// 403 without identification (SPIKE-05, review PUB-02), and the owner decided
// on 2026-12-11 to allow only «peticiones puntuales a URLs conocidas». So this
// row reads what the Ayuntamiento links: the normativa, where each norm carries
// its BOP reference (number and date) once `regs sync` has parsed the PDF. The
// issuer filter is satisfied by construction and no request goes to the BOP.
//
// There is no network fallback: the portal's listing carries no bulletin at all
// (Regulation.Bulletin is filled only by the PDF parse), so asking it would be a
// request that can never answer — and with `--offline` it could not even be
// made. Without the index the row says so and proposes `alicante regs sync`
// (review JD-A-004).
func (a *App) BulletinBOP(ctx context.Context, q BulletinQuery) (BulletinResult, error) {
	if q.Limit < 0 {
		return BulletinResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Since != nil && q.Since.Time().After(a.now()) {
		return BulletinResult{}, errs.Newf(errs.TypeUsage, "La fecha --since %s está en el futuro: filtra por una fecha ya pasada, como las demás ramas del boletín.", q.Since.String())
	}
	index, err := a.localIndex()
	if err != nil || index == nil {
		e := errs.New(errs.TypeUsage, "El índice local de normativa no está disponible, y es lo único que sirve las referencias al BOP: ejecuta `alicante regs sync` y vuelve a intentarlo.")
		if err != nil {
			e.Detail = err.Error()
		}
		return BulletinResult{}, e
	}
	rows, err := index.Regulations()
	if err != nil {
		return BulletinResult{}, err
	}
	issuer := "Ayuntamiento de Alicante"
	const sourceURL = "https://www.alicante.es/es/normativa"
	entries := make([]model.BulletinEntry, 0, len(rows))
	for _, r := range rows {
		if r.BulletinName != string(model.BulletinBOP) || r.BulletinDate == "" || r.BulletinNumber == "" {
			// S6: a norm without neither the number nor the day of its BOP
			// reference does not enter, so the row never serves a null
			// «number» that its schema forbids (JD-A-005).
			continue
		}
		day, err := model.ParseDate(r.BulletinDate)
		if err != nil {
			continue
		}
		if q.Since != nil && day.Time().Before(q.Since.Time()) {
			continue
		}
		number := r.BulletinNumber
		url := sourceURL
		if r.PDFURL != "" {
			url = r.PDFURL
		} else if r.SourceURL != "" {
			url = r.SourceURL
		}
		kind := r.Kind
		entries = append(entries, model.BulletinEntry{
			Base: model.Base{
				ID:          "bop-" + r.ID,
				Source:      r.Source,
				SourceURL:   r.SourceURL,
				RetrievedAt: parseInstant(r.RetrievedAt),
			},
			Bulletin: model.BulletinBOP,
			Number:   &number,
			Date:     day,
			Issuer:   &issuer,
			Title:    r.Title,
			Kind:     &kind,
			URL:      url,
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Date.Time().After(entries[j].Date.Time())
	})
	meta := output.Meta{
		Source:      "SRC-NORMA",
		SourceURL:   sourceURL,
		RetrievedAt: a.now().Format(time.RFC3339),
		Attribution: attribution,
		Notice:      ptrNotice(bopNotice(len(entries))),
	}.WithAge(a.now())
	return BulletinResult{Entries: filterBulletin(entries, q), Meta: meta}, nil
}

// bopNotice says what this row reads and what it refuses to do, so nobody
// mistakes it for a listing of the BOP.
func bopNotice(n int) string {
	const rule = "El BOP no se lista en origen: su robots.txt prohíbe las rutas del BOP y el portal responde 403 sin identificación. "
	if n == 0 {
		return rule + "Este comando sirve las referencias al BOP que el propio Ayuntamiento publica en su normativa; en el índice local no hay ninguna con número y fecha del BOP (rellénalo con `alicante regs sync`)."
	}
	return rule + "Este comando sirve las referencias al BOP que el propio Ayuntamiento publica en su normativa (número y fecha de cada norma). Los anuncios completos se consultan en el portal del BOP."
}

// parseInstant reads the RFC3339 timestamp a stored row carries; an unreadable
// one leaves the zero instant, and the caller falls back to its clock.
func parseInstant(raw string) time.Time {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return t
}
