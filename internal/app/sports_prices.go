package app

// The use cases of `sports prices` and `sports refund` (DEP-04): the price
// ordinance cited article by article (its bonifications and tariff blocks
// verbatim) and the refund, cancellation and low rules of the ordinance and
// the use regulation, each with the document and the article it comes from.
// Nothing is summarised and no eligibility is concluded: the text served is
// the text of the document, and the refund trámite is a handoff (S3).

import (
	"context"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
	depweb "github.com/aam9063/alicante-cli/internal/source/dep-web"
)

// SportsPricesQuery is the query of `sports prices`.
type SportsPricesQuery struct {
	// Activity is --activity: plain text over the tariff heading and its
	// text (never a regex, §5.2).
	Activity string
	// Resident is --resident: keeps only the bonifications that require
	// empadronamiento in Alicante, the way the ordinance writes it.
	Resident bool
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// SportsPricesNorm is the identity block of a norm in the answer.
type SportsPricesNorm struct {
	Title     string  `json:"title"`
	Approved  *string `json:"approved"`
	Published *string `json:"published"`
	PageURL   string  `json:"page_url"`
	PDFURL    string  `json:"pdf_url"`
	SHA256    *string `json:"sha256"`
}

// SportsBonification is one bonification of the ordinance, verbatim.
type SportsBonification struct {
	Text         string `json:"text"`
	Percent      *int   `json:"percent"`
	RequiresTown bool   `json:"requires_empadronamiento"`
}

// SportsTariffBlock is one block of the tariff table, verbatim.
type SportsTariffBlock struct {
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

// SportsPricesItem is the item of `sports prices`.
type SportsPricesItem struct {
	ID            string               `json:"id"`
	Source        string               `json:"source"`
	Norm          SportsPricesNorm     `json:"norm"`
	Bonifications []SportsBonification `json:"bonifications"`
	Tariff        []SportsTariffBlock  `json:"tariff"`
}

// SportsPricesResult is the answer of `sports prices`.
type SportsPricesResult struct {
	Item SportsPricesItem
	Meta output.Meta
}

// SportsRefundQuery is the query of `sports refund`.
type SportsRefundQuery struct {
	Refresh bool
	Offline bool
}

// SportsRefundRule is one rule of the refund regime, verbatim, with its
// document and article.
type SportsRefundRule struct {
	Document string `json:"document"`
	Article  string `json:"article"`
	Text     string `json:"text"`
	URL      string `json:"url"`
}

// SportsRefundItem is the item of `sports refund`.
type SportsRefundItem struct {
	ID         string             `json:"id"`
	Source     string             `json:"source"`
	Ordenanza  SportsPricesNorm   `json:"ordenanza"`
	Reglamento SportsPricesNorm   `json:"reglamento"`
	Rules      []SportsRefundRule `json:"rules"`
	Tramite    string             `json:"tramite"`
}

// SportsRefundResult is the answer of `sports refund`.
type SportsRefundResult struct {
	Item SportsRefundItem
	Meta output.Meta
}

// The notices of the two rows.
const (
	sportsPricesNotice   = "Los precios y las bonificaciones se citan de la ordenanza del precio público vigente, artículo por artículo, tal como el documento los publica: no se resume ni se concluye elegibilidad. Las bonificaciones del 50 % de la ordenanza exigen estar empadronado en Alicante (o licencia federativa por club de la ciudad, donde el texto lo dice)."
	sportsPricesDegraded = "El lector de PDF de este entorno no decodifica la maqueta de la ordenanza; se sirve su identidad y el enlace al PDF:"
	sportsRefundNotice   = "Las reglas de baja, devolución y anulación se citan del reglamento de uso y de la ordenanza, con su artículo y su texto literal. El trámite de devolución lo presenta la persona en la sede (handoff): este programa no lo presenta ni la identifica."
	sportsRefundDegraded = "El lector de PDF de este entorno no decodifica la maqueta de alguna de las normas; los avisos y enlaces son los del documento que no se pudo leer:"
)

// SportsPrices answers `sports prices` (DEP-04).
func (a *App) SportsPrices(ctx context.Context, q SportsPricesQuery) (SportsPricesResult, error) {
	src := newSportsSource(a.version)
	norm, err := src.FetchPricesNorm(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsPricesResult{}, err
	}
	item := SportsPricesItem{
		ID:     "ordenanza-precio-publico-instalaciones-deportivas",
		Source: depweb.SourceID,
		Norm: SportsPricesNorm{
			Title:     norm.Identity.Title,
			Approved:  optionalOf(norm.Identity.Approved),
			Published: optionalOf(norm.Identity.Published),
			PageURL:   norm.Identity.PageURL,
			PDFURL:    norm.Identity.PDFURL,
			SHA256:    optionalOf(norm.Identity.SHA256),
		},
		Bonifications: []SportsBonification{},
		Tariff:        []SportsTariffBlock{},
	}
	notices := []string{sportsPricesNotice}
	if norm.Degraded {
		notices = append(notices, sportsPricesDegraded+" "+norm.Identity.PDFURL)
	}
	want := foldSportsText(q.Activity)
	for _, b := range norm.Bonifications {
		if q.Resident && !b.RequiresTown {
			continue
		}
		if want != "" && !strings.Contains(foldSportsText(b.Text), want) {
			continue
		}
		item.Bonifications = append(item.Bonifications, SportsBonification{
			Text: b.Text, Percent: b.Percent, RequiresTown: b.RequiresTown,
		})
	}
	for _, block := range norm.Tariff {
		if want != "" && !strings.Contains(foldSportsText(block.Heading), want) && !strings.Contains(foldSportsText(block.Text), want) {
			continue
		}
		item.Tariff = append(item.Tariff, SportsTariffBlock{Heading: block.Heading, Text: block.Text})
	}
	if q.Activity != "" || q.Resident {
		notices = append(notices, "La fuente no ofrece filtrado en el origen: --activity y --resident se aplican sobre lo leído de la ordenanza.")
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.OrdenanzaPageURL,
		RetrievedAt: norm.RetrievedAt.Format(time.RFC3339),
		Stale:       norm.Stale,
		Attribution: sportsAttribution,
	}
	joined := strings.Join(notices, " ")
	meta.Notice = &joined
	meta = meta.WithAge(a.now())
	return SportsPricesResult{Item: item, Meta: meta}, nil
}

// SportsRefund answers `sports refund` (DEP-04).
func (a *App) SportsRefund(ctx context.Context, q SportsRefundQuery) (SportsRefundResult, error) {
	src := newSportsSource(a.version)
	norm, err := src.FetchRefundNorm(ctx, depweb.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return SportsRefundResult{}, err
	}
	item := SportsRefundItem{
		ID:     "devolucion-precios-publicos-deportes",
		Source: depweb.SourceID,
		Ordenanza: SportsPricesNorm{
			Title: norm.Ordenanza.Title, Approved: optionalOf(norm.Ordenanza.Approved),
			Published: optionalOf(norm.Ordenanza.Published), PageURL: norm.Ordenanza.PageURL,
			PDFURL: norm.Ordenanza.PDFURL, SHA256: optionalOf(norm.Ordenanza.SHA256),
		},
		Reglamento: SportsPricesNorm{
			Title: norm.Reglamento.Title, Approved: optionalOf(norm.Reglamento.Approved),
			Published: optionalOf(norm.Reglamento.Published), PageURL: norm.Reglamento.PageURL,
			PDFURL: norm.Reglamento.PDFURL, SHA256: optionalOf(norm.Reglamento.SHA256),
		},
		Rules:   []SportsRefundRule{},
		Tramite: depweb.RefundTramiteURL,
	}
	notices := []string{sportsRefundNotice}
	if len(norm.Degraded) > 0 {
		notices = append(notices, sportsRefundDegraded+" "+strings.Join(norm.Degraded, ", "))
	}
	for _, r := range norm.Rules {
		item.Rules = append(item.Rules, SportsRefundRule{Document: r.Document, Article: r.Article, Text: r.Text, URL: r.URL})
	}
	meta := output.Meta{
		Source:      depweb.SourceID,
		SourceURL:   depweb.ReglamentoPageURL,
		RetrievedAt: norm.RetrievedAt.Format(time.RFC3339),
		Stale:       norm.Stale,
		Attribution: sportsAttribution,
	}
	joined := strings.Join(notices, " ")
	meta.Notice = &joined
	meta = meta.WithAge(a.now())
	return SportsRefundResult{Item: item, Meta: meta}, nil
}
