package app

// The use case of `sports track` (DEP-09): the athletics track of the
// Estadio Joaquín Villar, out of the sheet of the facility, the short
// contents page and the protocol PDF the sheet links. It answers five
// sections (status, hours, rules, tickets, closures) and never invents
// what the source does not publish: open_now is null, closures is empty
// while the source publishes none, and the bonifications of the tariff are
// cited verbatim without concluding anyone's eligibility (S4).

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsTrackQuery is the query of the `sports track` row (§5.1): the
// section to answer and the cache policy flags. Mode is one of the five
// sections the row names; anything else is a usage error that names them.
type SportsTrackQuery struct {
	// Mode is status, hours, rules, tickets or closures.
	Mode string
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsTrackPeriod is the period the published schedule applies to, as
// the sheet writes it: the recurring dates carry no year in the source, so
// From and To are the reduced month-day form («--10-01»), never a year
// this program invented (P-04).
type SportsTrackPeriod struct {
	Kind string `json:"kind"`
	From string `json:"from"`
	To   string `json:"to"`
}

// SportsTrackNotice is the users notice the sheet publishes with the
// schedule: its blocks verbatim and the day the notice names, when it
// names one.
type SportsTrackNotice struct {
	Date  *string  `json:"date"`
	Lines []string `json:"lines"`
}

// SportsTrackAbono is one multi-use abono of the tariff: its uses and its
// price in euros, exactly as the protocol writes them.
type SportsTrackAbono struct {
	Uses  int     `json:"uses"`
	Price float64 `json:"price_eur"`
}

// SportsTrackBonus is one bonification of the protocol: percentage, whom it
// addresses and the conditions the protocol publishes, verbatim. Nothing
// here concludes eligibility (S4).
type SportsTrackBonus struct {
	Percent    int      `json:"percent"`
	Who        string   `json:"who"`
	Conditions []string `json:"conditions"`
}

// SportsTrackTickets is the tariff of the protocol: the single-use entry
// price, the abonos, their expiry, the bonifications and the sentence about
// the entities.
type SportsTrackTickets struct {
	Entry        *float64           `json:"entry_eur"`
	Abonos       []SportsTrackAbono `json:"abonos"`
	ExpiryMonths *int               `json:"expiry_months"`
	Bonuses      []SportsTrackBonus `json:"bonuses"`
	EntitiesNote *string            `json:"entities_note"`
}

// SportsTrackItem is the item of the `sports track` answer: the sheet facts
// every section carries plus the fields of the section asked. The fields
// the source does not publish stay null or empty and say so in the notice,
// never a guess.
type SportsTrackItem struct {
	ID           string              `json:"id"`
	Source       string              `json:"source"`
	SourceURL    string              `json:"source_url"`
	RetrievedAt  string              `json:"retrieved_at"`
	View         string              `json:"view"`
	Name         string              `json:"name"`
	Address      *string             `json:"address"`
	OpenNow      *bool               `json:"open_now"`
	Period       *SportsTrackPeriod  `json:"period"`
	Schedule     []string            `json:"schedule"`
	Notice       *SportsTrackNotice  `json:"notice"`
	Closures     []string            `json:"closures"`
	ProtocolURL  *string             `json:"protocol_url"`
	ProtocolDate *string             `json:"protocol_date"`
	Uses         []string            `json:"uses"`
	Users        []string            `json:"users"`
	Access       []string            `json:"access"`
	SignupPoints []string            `json:"signup_points"`
	TrackRules   []string            `json:"track_rules"`
	GymUsers     []string            `json:"gym_users"`
	GymRules     []string            `json:"gym_rules"`
	GymNotes     []string            `json:"gym_notes"`
	Tickets      *SportsTrackTickets `json:"tickets"`
	SignupURL    *string             `json:"signup_url"`
	PurchaseURL  *string             `json:"purchase_url"`
	Links        []SportsTrackLink   `json:"links,omitempty"`
}

// SportsTrackLink is one named link of the contents page (the reglamento,
// the ordenanza, the sign-up trámite).
type SportsTrackLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// SportsTrackResult is the answer of `sports track`: the single item and the
// meta block.
type SportsTrackResult struct {
	Track SportsTrackItem
	Meta  output.Meta
}

// The notices of the sections: each one says what the source does not
// publish, with the link to what it does.
const (
	sportsTrackOpenNowNotice  = "La fuente no publica el estado de apertura en vivo de la pista: open_now es null y no se calcula. Lo que publica es el horario de la ficha con su periodo y el protocolo de uso: https://www.alicante.es/es/equipamientos/" + depweb.TrackFichaSlug
	sportsTrackClosuresNotice = "La fuente no publica cierres de la pista por competición u obras: closures va vacío y no se inventa. Los eventos de la ciudad salen en el calendario anual de eventos deportivos del portal."
	sportsTrackTicketsNotice  = "Los precios y las bonificaciones se citan tal cual el protocolo de uso vigente, con su fecha: el programa no concluye elegibilidad."
)

// sportsTrackModes are the five sections of the row, in the order the help
// names them.
var sportsTrackModes = []string{"status", "hours", "rules", "tickets", "closures"}

// SportsTrack answers `sports track` (DEP-09): one polite fetch of the
// sheet, the contents page and — for the rules and tickets sections — the
// protocol PDF the sheet links.
func (a *App) SportsTrack(ctx context.Context, q SportsTrackQuery) (SportsTrackResult, error) {
	if !sportsTrackModeKnown(q.Mode) {
		return SportsTrackResult{}, errs.New(errs.TypeUsage, "El modo de `sports track` debe ser uno de: "+strings.Join(sportsTrackModes, ", ")+".")
	}
	src := newSportsSource(a.version)
	ficha, err := src.FetchTrackFicha(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsTrackResult{}, err
	}
	item := SportsTrackItem{
		ID:          depweb.TrackFichaSlug,
		Source:      depweb.SourceID,
		SourceURL:   ficha.SourceURL,
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		View:        q.Mode,
		Name:        ficha.Title,
		Address:     strOf(ficha.Address),
		// open_now is never calculated: the source publishes no live state.
		OpenNow:      nil,
		Schedule:     nonNilLines(ficha.Schedule),
		Closures:     []string{},
		Uses:         []string{},
		Users:        []string{},
		Access:       []string{},
		SignupPoints: []string{},
		TrackRules:   []string{},
		GymUsers:     []string{},
		GymRules:     []string{},
		GymNotes:     []string{},
	}
	if ficha.Period != nil {
		item.Period = &SportsTrackPeriod{Kind: ficha.Period.Kind, From: ficha.Period.From, To: ficha.Period.To}
	}
	if len(ficha.Aviso) > 0 {
		notice := &SportsTrackNotice{Date: optionalOf(ficha.AvisoDate), Lines: nonNilLines(ficha.Aviso)}
		item.Notice = notice
	}
	item.ProtocolURL = optionalOf(ficha.ProtocolURL)
	item.SignupURL = optionalOf(ficha.SignupURL)
	item.PurchaseURL = optionalOf(ficha.PurchaseURL)

	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.TrackFichaURL,
		RetrievedAt: ficha.RetrievedAt.Format(time.RFC3339),
		Stale:       ficha.Stale,
		Attribution: sportsAttribution,
	}

	switch q.Mode {
	case "status":
		meta.Notice = strPtr(sportsTrackOpenNowNotice)
	case "hours":
		// The schedule with its period and the link to the protocol: no
		// summer schedule is served while the source does not publish one.
		meta.Notice = strPtr("El horario es el que la ficha publica con su periodo; la fuente no publica un horario de verano propio ni el estado de apertura en vivo.")
	case "closures":
		meta.Notice = strPtr(sportsTrackClosuresNotice)
	case "rules", "tickets":
		protocols, perr := src.FetchTrackProtocol(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
		if perr != nil {
			return SportsTrackResult{}, perr
		}
		item.ProtocolDate = optionalOf(protocols.EffectiveDate)
		if item.ProtocolURL == nil && protocols.SourceURL != "" {
			item.ProtocolURL = strPtr(protocols.SourceURL)
		}
		if meta.RetrievedAt == "" {
			meta.RetrievedAt = protocols.RetrievedAt.Format(time.RFC3339)
		}
		if q.Mode == "rules" {
			item.Uses = nonNilLines(protocols.Uses)
			item.Users = nonNilLines(protocols.Users)
			item.Access = nonNilLines(protocols.Access)
			item.SignupPoints = nonNilLines(protocols.SignupPoints)
			item.TrackRules = nonNilLines(protocols.TrackRules)
			item.GymUsers = nonNilLines(protocols.GymUsers)
			item.GymRules = nonNilLines(protocols.GymRules)
			item.GymNotes = nonNilLines(protocols.GymNotes)
			meta.Notice = strPtr("Las normas y el registro se citan del protocolo de uso vigente con su fecha (" + protocolDateLabel(protocols.EffectiveDate) + "). El alta es presencial: este programa no se identifica en nombre de nadie.")
		} else {
			tickets := &SportsTrackTickets{
				Entry:        protocols.EntryPrice,
				Abonos:       []SportsTrackAbono{},
				ExpiryMonths: protocols.ExpiryMonths,
				Bonuses:      []SportsTrackBonus{},
			}
			for _, ab := range protocols.Abonos {
				tickets.Abonos = append(tickets.Abonos, SportsTrackAbono{Uses: ab.Uses, Price: ab.Price})
			}
			for _, b := range protocols.Bonuses {
				tickets.Bonuses = append(tickets.Bonuses, SportsTrackBonus{Percent: b.Percent, Who: b.Who, Conditions: nonNilLines(b.Conditions)})
			}
			tickets.EntitiesNote = optionalOf(protocols.EntitiesNote)
			item.Tickets = tickets
			meta.Notice = strPtr(sportsTrackTicketsNotice)
		}
	}
	meta = meta.WithAge(a.now())
	return SportsTrackResult{Track: item, Meta: meta}, nil
}

// sportsTrackModeKnown answers whether the mode is one of the five the row
// names.
func sportsTrackModeKnown(mode string) bool {
	for _, m := range sportsTrackModes {
		if m == mode {
			return true
		}
	}
	return false
}

// protocolDateLabel renders the protocol day for the notice: the day itself
// when the title names one, a plain sentence when it does not.
func protocolDateLabel(day string) string {
	if day == "" {
		return "el protocolo no publica su fecha"
	}
	return "a partir del " + day
}

// optionalOf is strOf for an optional value: an empty value stays nil.
func optionalOf(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nonNilLines returns the lines the source publishes, never a nil slice: an
// empty section marshals as [] and not as null.
func nonNilLines(lines []string) []string {
	if lines == nil {
		return []string{}
	}
	return lines
}
