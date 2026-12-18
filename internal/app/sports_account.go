package app

// This file holds the `sports account` use case (DEP-03): how a person
// signs up as a registered user of the Concejalía de Deportes — the
// in-person points, the documentation, the exclusion of entities — and the
// handoff of the gestiones platform. The entry into the platform is the
// person's (S3): the identification domain of w2.alicante.es/ciudadano/ is
// dominio de identificación in internal/tramitar, this program never
// opens it, and the answer serves the published facts and the handoff URL,
// never a credential (AGENTS.md §2).

import (
	"context"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsAccount is the parsed sign-up trámite in the served shape: the
// facts of the handoff, verbatim (P-04). Nothing here names a person
// (owner's decision 2026-12-15): the documentation lines name document
// types, never holders.
type SportsAccount struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	// PlatformURL is the gestiones platform the trámite links: the handoff
	// URL of the answer. Entering it is the person's step, never this
	// program's.
	PlatformURL string `json:"platform_url"`
	// Allows are the gestiones the platform allows, as the trámite lists
	// them.
	Allows []string `json:"allows"`
	// EntitiesExcluded is the published sentence: the platform is not
	// enabled for sport entities.
	EntitiesExcluded *string `json:"entities_excluded"`
	// Points are the ten in-person sign-up points, in page order.
	Points []string `json:"points_of_service"`
	// Documentation is the block «Documentación a presentar» line by line,
	// as the trámite writes it.
	Documentation []string `json:"documentation"`
	// ClubsNote is what the trámite tells clubs and entities: ask the
	// central offices.
	ClubsNote *string `json:"clubs_note"`
}

// SportsAccountResult holds the account facts with their response meta
// (§6.1).
type SportsAccountResult struct {
	Account SportsAccount
	Meta    output.Meta
}

// SportsAccountQuery is the query of the `sports account` command: the
// common flags of §5.2 are its whole surface.
type SportsAccountQuery struct {
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsAccount answers `sports account` (DEP-03): one polite fetch of the
// sign-up trámite (P-06) and the meta block with source, freshness and
// cache state (P-05, P-08). The answer is a handoff: the platform URL is
// published for the person, and this program never opens, reads, writes or
// captures the identification domain (AGENTS.md §5.1).
func (a *App) SportsAccount(ctx context.Context, q SportsAccountQuery) (SportsAccountResult, error) {
	src := newSportsSource(a.version)
	parsed, err := src.FetchAccount(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsAccountResult{}, err
	}
	account := SportsAccount{
		ID:               "tramite-alta-como-usuario-registrado-concejalia-deportes",
		Source:           depweb.SourceID,
		SourceURL:        parsed.SourceURL,
		RetrievedAt:      parsed.RetrievedAt,
		PlatformURL:      parsed.PlatformURL,
		Allows:           parsed.Allows,
		EntitiesExcluded: strOf(parsed.EntitiesExcluded),
		Points:           parsed.Points,
		Documentation:    parsed.Documentation,
		ClubsNote:        strOf(parsed.ClubsNote),
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.AccountURL,
		RetrievedAt: parsed.RetrievedAt.Format(time.RFC3339),
		Stale:       parsed.Stale,
		Attribution: sportsAttribution,
	}
	meta = meta.WithAge(a.now())
	return SportsAccountResult{Account: account, Meta: meta}, nil
}
