package sede

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// CarpetaURL is the canonical URL of the carpeta ciudadana landing
// (SPIKE-02 §6): /carpeta-ciudadana answers 301 to /carpeta-ciudadana/,
// which answers 200 and is the address this client fetches. The attribution
// and the legal row name it.
const CarpetaURL = "https://sedeelectronica.alicante.es/carpeta-ciudadana/"

// carpetaCacheNamespace is the cache namespace of the landing inside
// internal/httpx.
const carpetaCacheNamespace = "sede-carpeta"

// carpetaAccessText is the literal label of the access link the landing
// offers to identify (SPIKE-02 §6: «Acceder a la Carpeta Ciudadana»). The
// parser reads its href and hands it over as data; no code of this package
// ever requests it.
const carpetaAccessText = "Acceder a la Carpeta Ciudadana"

// wantCarpetaContents are the four contents the landing enumerates, verbatim
// of the page (SPIKE-02 §6, SEDE-04 S6). There is no notifications section
// and no URL per section: the landing is informative and offers exactly one
// entry link. A page that names anything else no longer answers with the
// shape the source documents and stops the parse.
var wantCarpetaContents = []string{
	"Tributos municipales",
	"Datos de empadronamiento",
	"Multas de tráfico",
	"Expedientes municipales y registro municipal de entrada y salida",
}

// CarpetaContents returns the contents the source documents, in the page's
// own order. The presentation layer names them before a fetch (an empty or
// too-short section is a usage error answered without asking the page), so it
// needs the vocabulary the source promises and not only the one a response
// happened to carry.
func CarpetaContents() []string {
	out := make([]string, len(wantCarpetaContents))
	copy(out, wantCarpetaContents)
	return out
}

// carpetaListSection matches the informative section of the landing and its
// contents list (SPIKE-02 §6): the <h3> «¿Qué es la Carpeta Ciudadana?»,
// whatever prose the page puts between the heading and the list, and the
// <ul> of contents.
var carpetaListSection = regexp.MustCompile(`(?is)<h[23][^>]*>\s*¿Qué es la Carpeta Ciudadana\?\s*</h[23]>.*?<ul[^>]*>(.*?)</ul>`)

// carpetaListItem matches one <li> of the contents list.
var carpetaListItem = regexp.MustCompile(`(?is)<li[^>]*>(.*?)</li>`)

// anchorTag matches the opening tag of an HTML anchor, so the href of the
// access link is read from the tag itself and never guessed.
var anchorTag = regexp.MustCompile(`(?is)<a\s[^>]*>`)

// hrefAttr matches the href attribute inside one opening tag.
var hrefAttr = regexp.MustCompile(`(?is)\shref="([^"]*)"`)

// Carpeta is the parsed outcome of one fetch of the landing: the entry link
// the page offers for identification, resolved to its absolute URL, and the
// contents the page enumerates with their literal text. AccessURL travels as
// data for the person (P-10): nothing in this source ever requests it.
type Carpeta struct {
	AccessURL   string
	Contents    []string
	RetrievedAt time.Time
	AgeSeconds  int
	Stale       bool
	FromCache   bool
}

// FetchCarpeta performs one polite fetch of the landing and parses it: one
// request per cache window at most (P-06). It reads only the public
// landing; the identification page the landing links is never requested
// (SEDE-04 L3), and a landing without the expected contents or entry link
// stops with source_changed (T1).
func (c *Client) FetchCarpeta(ctx context.Context, q Query) (Carpeta, error) {
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       carpetaCacheNamespace,
		URL:          c.carpetaFetchURL(),
		TTL:          TTL,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return Carpeta{}, mapFetchError(err, carpetaFetchMessages)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Carpeta{}, changedCarpeta(fmt.Sprintf("HTTP %d en la carpeta ciudadana (%s)", res.StatusCode, CarpetaURL))
	}
	accessURL, contents, err := parseCarpeta(res.Body, res.RetrievedAt.Truncate(time.Second), CarpetaURL)
	if err != nil {
		return Carpeta{}, err
	}
	return Carpeta{
		AccessURL:   accessURL,
		Contents:    contents,
		RetrievedAt: res.RetrievedAt.Truncate(time.Second),
		AgeSeconds:  res.AgeSeconds,
		Stale:       res.Stale,
		FromCache:   res.FromCache,
	}, nil
}

// carpetaFetchURL returns the URL of the landing this client fetches: the
// canonical one in production, or the fixture server's own /carpeta-ciudadana/
// path when the fetch harness points the source at loopback (AGENTS.md §2).
func (c *Client) carpetaFetchURL() string {
	if c.base == InhabilesURL {
		return CarpetaURL
	}
	return c.base + "/carpeta-ciudadana/"
}

// carpetaFetchMessages is the one-sentence Spanish message of each classified
// fetch failure of the landing, for the person reading the terminal (the
// calendar page has its own map in client.go).
var carpetaFetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "La Sede Electrónica bloqueó la consulta de la carpeta ciudadana.",
	httpx.ErrTypeRateLimited:         "La Sede Electrónica pide esperar: la carpeta ciudadana recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "La Sede Electrónica no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con la Sede Electrónica ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos de la carpeta ciudadana en caché.",
	httpx.ErrTypeCanceled:            "La consulta de la carpeta ciudadana se canceló.",
	httpx.ErrTypeOutsideSede:         "La consulta se detuvo: la Sede redirigió a un host que este programa no consulta.",
}

// parseCarpeta reads one body of the landing into the entry link the page
// offers and the contents it enumerates. The contents must be exactly the
// four the page published when the source was documented (S6): a list that
// misses one, adds one or renames one stops the parse with source_changed,
// and an empty list is never an answer (T1).
func parseCarpeta(body []byte, retrievedAt time.Time, sourceURL string) (string, []string, error) {
	accessURL, err := parseCarpetaAccessURL(body, sourceURL)
	if err != nil {
		return "", nil, err
	}
	contents, err := parseCarpetaContents(body)
	if err != nil {
		return "", nil, err
	}
	return accessURL, contents, nil
}

// parseCarpetaContents reads the list of contents and checks it against the
// documented shape, item by item and in the page's own order.
func parseCarpetaContents(body []byte) ([]string, error) {
	m := carpetaListSection.FindSubmatch(body)
	if m == nil {
		return nil, changedCarpeta("la página no trae la sección «¿Qué es la Carpeta Ciudadana?» con su lista de contenidos")
	}
	var contents []string
	for _, li := range carpetaListItem.FindAllSubmatch(m[1], -1) {
		text := strings.Join(strings.Fields(html.UnescapeString(string(li[1]))), " ")
		// Each item of the page's list ends in a period ("Tributos
		// municipales."). The period is punctuation of the list, not part of
		// the content, so it is dropped and the rest is kept as the page
		// writes it (S6 lists the contents without it). The comparison below
		// still demands the exact text, so nothing else is normalized away.
		text = strings.TrimSuffix(text, ".")
		if text == "" {
			return nil, changedCarpeta("un contenido de la lista está vacío")
		}
		contents = append(contents, text)
	}
	if len(contents) != len(wantCarpetaContents) {
		return nil, changedCarpeta(fmt.Sprintf("la página enumera %d contenidos y el origen documentado son %d (%s)", len(contents), len(wantCarpetaContents), strings.Join(wantCarpetaContents, "; ")))
	}
	for i, want := range wantCarpetaContents {
		if contents[i] != want {
			return nil, changedCarpeta(fmt.Sprintf("la página enumera %q donde el origen documentado dice %q", contents[i], want))
		}
	}
	return contents, nil
}

// parseCarpetaAccessURL reads the href of the access link the landing offers
// and resolves it against the landing itself. The link travels as data for
// the person: this parser opens nothing (P-10, L3).
func parseCarpetaAccessURL(body []byte, sourceURL string) (string, error) {
	i := bytes.Index(body, []byte(carpetaAccessText))
	if i < 0 {
		return "", changedCarpeta("la página no trae el enlace de acceso a la carpeta ciudadana")
	}
	// The opening tag of the anchor the label lives in: the nearest one
	// before the label. Between them the page may carry decorative markup
	// (the icon of the button), but no other anchor.
	start := bytes.LastIndex(body[:i], []byte("<a "))
	if start < 0 {
		return "", changedCarpeta("el texto del enlace de acceso no está dentro de un enlace")
	}
	// The label must belong to that anchor and to no other: a `</a>` between
	// the opening tag and the label would mean the text lives outside any
	// link and the href paired with it belongs to some other navigation.
	if bytes.Contains(body[start:i], []byte("</a>")) {
		return "", changedCarpeta("el texto del enlace de acceso no está dentro del enlace que se le supone")
	}
	tag := anchorTag.Find(body[start:i])
	h := hrefAttr.FindSubmatch(tag)
	if h == nil || strings.TrimSpace(string(h[1])) == "" {
		return "", changedCarpeta("el enlace de acceso no lleva href")
	}
	base, err := url.Parse(sourceURL)
	if err != nil {
		return "", changedCarpeta(fmt.Sprintf("la URL canónica de la landing no se puede leer: %v", err))
	}
	ref, err := url.Parse(strings.TrimSpace(string(h[1])))
	if err != nil {
		return "", changedCarpeta(fmt.Sprintf("el href del enlace de acceso no se puede leer: %v", err))
	}
	resolved := base.ResolveReference(ref)
	// A handoff is the one output where the program tells a person to trust a
	// link with their identification: it must be https and it must live in
	// the sede the source documents. Anything else — another host, a
	// javascript: URL, plain http — stops with source_changed instead of
	// being served as a high-level handoff (P-10).
	if resolved.Scheme != "https" || resolved.Hostname() != base.Hostname() {
		return "", changedCarpeta(fmt.Sprintf("el enlace de acceso apunta a %s, que no es la sede https %s", resolved.Redacted(), base.Hostname()))
	}
	return resolved.String(), nil
}

// changedCarpeta builds the typed error of a landing that no longer answers
// with the shape the source documents: the source_changed type, exit code 7.
func changedCarpeta(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la carpeta ciudadana ya no responde como antes.")
	e.Detail = detail
	return e
}
