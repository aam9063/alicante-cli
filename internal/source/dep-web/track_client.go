package depweb

// This file fetches the pages of the athletics track Joaquín Villar
// (DEP-09) with the same polite client the rest of the source uses: one
// request at a time, the Crawl-delay the portal publishes between two
// network hits (P-06), cache per page. The protocol PDF is read through
// the repo's own text engine (internal/pdftext): no pdftotext binary, and
// its URL is never hard-coded — it comes from the sheet, because the
// suffix of the file changes between seasons (L2).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/pdftext"
)

// The identity of the track pages (P-05): the sheet, the short contents
// page that points at it and the protocol PDF. The PDF lives in a
// season-stamped folder of the portal: its URL is read from the sheet,
// these constants only name the pages that are watched.
const (
	TrackFichaSlug    = "estadio-atletismo-joaquin-villar"
	TrackFichaURL     = "https://www.alicante.es/es/equipamientos/" + TrackFichaSlug
	TrackContentsPath = "/es/contenidos/pista-atletismo"
	TrackContentsURL  = "https://www.alicante.es" + TrackContentsPath
)

// FetchTrackFicha performs one polite fetch of the track sheet and parses
// it with the track parser.
func (c *Client) FetchTrackFicha(ctx context.Context, q Query) (TrackFicha, error) {
	track := TrackFicha{}
	f, err := c.fetch(ctx, "/es/equipamientos/"+TrackFichaSlug, q,
		"la ficha del estadio de atletismo "+c.FichaSourceURL(TrackFichaSlug), func(body []byte) error {
			parsed, err := parseTrackFicha(body, TrackFichaSlug)
			if err != nil {
				return err
			}
			track = parsed
			return nil
		})
	if err != nil {
		return TrackFicha{}, err
	}
	track.SHA256 = f.SHA256
	track.SourceURL = c.FichaSourceURL(TrackFichaSlug)
	track.RetrievedAt = f.RetrievedAt
	track.Stale = f.Stale
	track.FromCache = f.FromCache
	return track, nil
}

// FetchTrackContents performs one polite fetch of the contents page of
// the track and parses it.
func (c *Client) FetchTrackContents(ctx context.Context, q Query) (TrackContents, error) {
	contents := TrackContents{}
	f, err := c.fetch(ctx, TrackContentsPath, q, "la página contenidos de la pista de atletismo", func(body []byte) error {
		parsed, err := parseTrackContents(body)
		if err != nil {
			return err
		}
		contents = parsed
		return nil
	})
	if err != nil {
		return TrackContents{}, err
	}
	contents.SHA256 = f.SHA256
	contents.SourceURL = TrackContentsURL
	contents.RetrievedAt = f.RetrievedAt
	contents.Stale = f.Stale
	contents.FromCache = f.FromCache
	return contents, nil
}

// FetchTrackProtocol reads the usage protocol: one polite fetch of the
// sheet to discover the current PDF link (L2), then one polite fetch of
// the PDF and its text extraction with the repo's own engine. A PDF
// without a text layer is a changed web, not an empty tariff that looks
// like data (P-04).
func (c *Client) FetchTrackProtocol(ctx context.Context, q Query) (TrackProtocol, error) {
	ficha, err := c.FetchTrackFicha(ctx, q)
	if err != nil {
		return TrackProtocol{}, err
	}
	if ficha.ProtocolURL == "" {
		return TrackProtocol{}, changed("la ficha de la pista ya no enlaza el protocolo de uso (PDF)")
	}
	what := "el protocolo de uso del estadio de atletismo"
	c.wait()
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.fileURL(ficha.ProtocolURL),
		TTL:          FichaTTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return TrackProtocol{}, mapFetchError(err, what)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return TrackProtocol{}, changed(fmt.Sprintf("HTTP %d en %s", res.StatusCode, what))
	}
	ex, err := pdftext.Extract(bytes.NewReader(res.Body), int64(len(res.Body)))
	if err != nil {
		if errors.Is(err, pdftext.ErrNoTextLayer) {
			return TrackProtocol{}, changed("el protocolo de uso ya no lleva capa de texto: el PDF ya no se puede leer")
		}
		return TrackProtocol{}, changed(fmt.Sprintf("%s ya no se puede leer como un PDF de texto: %v", what, err))
	}
	protocol, err := parseTrackProtocol(ex.Text, ex.Engine, string(ex.Quality))
	if err != nil {
		return TrackProtocol{}, err
	}
	protocol.SourceURL = ficha.ProtocolURL
	protocol.RetrievedAt = res.RetrievedAt.Truncate(time.Second)
	protocol.Stale = res.Stale
	protocol.FromCache = res.FromCache
	sum := sha256.Sum256(res.Body)
	protocol.SHA256 = hex.EncodeToString(sum[:])
	return protocol, nil
}

// fileURL rewrites a canonical URL of the portal against the base the
// client was built with, so a fetch harness (ALICANTE_BASE_URL_DEP_WEB)
// serves the PDF too. The path is the identity of the file: in production
// the base is the canonical host itself, so the URL is unchanged.
func (c *Client) fileURL(canonical string) string {
	u, err := url.Parse(canonical)
	if err != nil || u.Path == "" {
		return canonical
	}
	fetch := c.base + u.Path
	if u.RawQuery != "" {
		fetch += "?" + u.RawQuery
	}
	return fetch
}
