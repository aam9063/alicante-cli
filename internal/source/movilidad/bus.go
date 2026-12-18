package movilidad

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
)

// BusDatasetURL is the canonical identity of the bus feed: the page of the
// NAP dataset 1392 «Autobuses urbanos de Alicante» (published by Vectalia /
// UTE MIA), the identity the attribution, the freshness meta and the legal
// row name (MOV-01 S9). The download itself is a presigned URL that rotates,
// so the stable URL of the source is the dataset page.
const BusDatasetURL = "https://nap.transportes.gob.es/ConjuntoDato/Detail/1392"

// BusAPIURL is the first step of the flow: the descarga endpoint of fichero
// 1607, the GTFS file of dataset 1392 in the NAP API (MOV-01 S9).
const BusAPIURL = "https://nap.transportes.gob.es/api/v2/fichero/1607/descarga"

// napTokenEnv is the environment variable that carries the NAP credential at
// call time. The token is never stored, logged, printed or written anywhere:
// it lives in the process memory of the two requests and nothing else
// (MOV-01).
const napTokenEnv = "ALICANTE_NAP_TOKEN"

// busCacheNamespace is the cache namespace of the bus feed inside
// internal/httpx. The cache key is the namespace and the request URL, so the
// credential never enters a cache key and never lands in a cache entry.
const busCacheNamespace = "bus"

// BusTTL is the cache freshness window of the bus feed: seven days. The GTFS
// of the operator is republished by month (the capture names one archive per
// month), so a window of minutes would buy nothing and one of months would
// serve a schedule that changed underneath; one week keeps the two-request
// flow to two requests per window at most (P-06) while the answer never
// claims to be younger than it is: retrieved_at and stale carry the real
// age (P-08). §7.2 does not name the bus; the Feature Map records the
// decision.
const BusTTL = 7 * 24 * time.Hour

// BusQuery carries the fetch policy flags of §5.2 the client honours.
type BusQuery struct {
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network. The
	// cache is the in-process one, so a fresh process without a first fetch
	// answers the source_unavailable envelope (exit 6).
	Offline bool
}

// napDownload is the shape the descarga step answers: success and, inside
// data, the presigned URL of the ZIP. It is read into this typed struct, so
// no map[string]any and no interface{} ever carries the answer (§5.1).
type napDownload struct {
	Success bool `json:"success"`
	Data    struct {
		EnlaceDescarga string `json:"enlaceDescarga"`
	} `json:"data"`
}

// BusClient fetches the bus timetable with the two-step flow of the NAP
// (MOV-01 S9): the descarga step with the ApiKey credential header, and the
// presigned download step without it. The ZIP bytes go to the same GTFS
// parser the tram feed uses; this client adds the flow, never a second
// parser. It is the only place that knows how to reach the NAP: every other
// package goes through it via internal/app (AGENTS.md §5.1).
type BusClient struct {
	apiURL string
	hc     *httpx.Client
	// env reads the environment at call time; the composition root leaves
	// the OS one and the tests inject theirs.
	env func(string) string
}

// NewBusClient builds a client for the descarga endpoint at apiURL ("" means
// BusAPIURL) with its own polite HTTP client and in-memory cache. The
// credential is read from the environment at every fetch, never at
// construction.
func NewBusClient(apiURL, version string) *BusClient {
	if apiURL == "" {
		apiURL = BusAPIURL
	}
	return &BusClient{
		apiURL: apiURL,
		hc: httpx.New(httpx.Options{
			Version: version,
			Cache:   httpx.NewCache(nil),
		}),
		env: osEnv,
	}
}

// NewBusClientWithClient builds a client around an already built HTTP client
// (injection point for tests and composition roots).
func NewBusClientWithClient(apiURL string, hc *httpx.Client) *BusClient {
	if apiURL == "" {
		apiURL = BusAPIURL
	}
	return &BusClient{apiURL: apiURL, hc: hc, env: osEnv}
}

// osEnv reads one environment variable of the process; it is the default
// reader of the credential.
func osEnv(key string) string { return os.Getenv(key) }

// SourceURL returns the canonical URL of the feed for attribution (P-05),
// whatever base the flow used.
func (c *BusClient) SourceURL() string { return BusDatasetURL }

// Fetch runs the two-step flow and parses the ZIP: the descarga step with
// the ApiKey header (cached, so one request per window at most), the
// presigned download step without the header and with an allowlist built
// from the host the answer names — never from a literal — and nothing
// retries the flow in a loop: the two requests are the whole flow (P-06).
func (c *BusClient) Fetch(ctx context.Context, q BusQuery) (Feed, error) {
	token := c.env(napTokenEnv)
	if token == "" {
		return Feed{}, missingCredential()
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:  busCacheNamespace,
		URL:     c.apiURL,
		TTL:     BusTTL,
		Refresh: q.Refresh,
		Offline: q.Offline,
		// The credential travels only on this request, and it is applied
		// from the value read at call time: it is not stored anywhere else.
		Headers:      map[string]string{"ApiKey": token},
		AllowedHosts: busAllowedHosts(c.apiURL),
	})
	if err != nil {
		return Feed{}, mapBusFetchError(err)
	}
	if res.StatusCode == 401 {
		return Feed{}, rejectedCredential()
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return Feed{}, busChanged("HTTP " + strconv.Itoa(res.StatusCode) + " en el paso de descarga del NAP " + c.apiURL)
	}
	var step napDownload
	if err := json.Unmarshal(res.Body, &step); err != nil {
		return Feed{}, busChanged("la respuesta del paso de descarga del NAP no es el JSON de la captura: " + err.Error())
	}
	if !step.Success || step.Data.EnlaceDescarga == "" {
		return Feed{}, busChanged("la respuesta del paso de descarga del NAP no nombra una URL de descarga: success=false o data.enlaceDescarga vacío")
	}
	downloadHost, err := busDownloadHost(step.Data.EnlaceDescarga)
	if err != nil {
		return Feed{}, err
	}
	res2, err := c.hc.Fetch(ctx, httpx.Request{
		Source: busCacheNamespace,
		URL:    step.Data.EnlaceDescarga,
		TTL:    BusTTL,
		// The presigned URL carries its own authorization in the query: the
		// credential header of the API step never travels on this request.
		Refresh:      q.Refresh,
		Offline:      q.Offline,
		AllowedHosts: []string{downloadHost},
	})
	if err != nil {
		return Feed{}, mapBusFetchError(err)
	}
	if res2.StatusCode < 200 || res2.StatusCode >= 300 {
		return Feed{}, busChanged("HTTP " + strconv.Itoa(res2.StatusCode) + " en la descarga del GTFS del conjunto 1392")
	}
	feed, err := parseGTFS(res2.Body, res2.RetrievedAt.Truncate(time.Second), BusDatasetURL)
	if err != nil {
		// The parser is the tram's and its one-sentence message names the
		// TRAM: for the bus the sentence has to name the bus feed, with the
		// same detail and the same type (JD-A-002).
		var pe *errs.Error
		if errors.As(err, &pe) && pe.Type == errs.TypeSourceChanged {
			busErr := errs.New(errs.TypeSourceChanged, "El horario del bus urbano que publica el NAP ya no responde como la captura documenta.")
			busErr.Detail = pe.Detail
			return Feed{}, busErr
		}
		return Feed{}, err
	}
	if err != nil {
		return Feed{}, err
	}
	feed.RetrievedAt = res2.RetrievedAt.Truncate(time.Second)
	feed.AgeSeconds = res2.AgeSeconds
	feed.Stale = res2.Stale
	feed.FromCache = res2.FromCache
	return feed, nil
}

// busAllowedHosts returns the bare hostname of the given base, the entry the
// allowlist of the descarga request carries: the NAP API host is the only
// host the first step may touch (P-06).
func busAllowedHosts(base string) []string {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	return []string{u.Hostname()}
}

// busDownloadHost reads the host the presigned answer names: it is derived
// from the response at every fetch, never from a literal, and it becomes the
// allowlist of the second request. A URL without an http(s) host is a
// changed answer: nothing is followed blind.
func busDownloadHost(enlace string) (string, error) {
	u, err := url.Parse(enlace)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", busChanged("la URL de descarga que el NAP nombra no es legible: «" + redactPresigned(enlace) + "» no tiene un host http(s)")
	}
	return u.Hostname(), nil
}

// missingCredential is the typed answer the house gives when the credential
// is not there: auth_required, exit code 3 (ARRANQUE §6.3), with the
// variable and the dataset named, and no request made.
func missingCredential() *errs.Error {
	return errs.New(errs.TypeAuthRequired,
		"Falta la credencial del bus urbano: define la variable ALICANTE_NAP_TOKEN con la clave del conjunto 1392 del NAP (https://nap.transportes.gob.es/ConjuntoDato/Detail/1392).")
}

// rejectedCredential is the typed answer of a NAP that refuses the
// credential (HTTP 401): the key is rejected, not the host blocked.
func rejectedCredential() *errs.Error {
	return errs.New(errs.TypeAuthRequired,
		"El NAP rechazó la credencial del bus urbano: la clave de ALICANTE_NAP_TOKEN no es válida para el conjunto 1392 (HTTP 401).")
}

// redactPresigned drops the query of a download URL before it can reach any
// text the person reads: the presigned link carries its own signature in the
// query, so the URL is the download authorization and must not be printed,
// logged or embedded in an error (JD-A-001). What is kept is the host and the
// path, which is what a diagnosis needs.
func redactPresigned(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(URL de descarga no legible)"
	}
	return u.Scheme + "://" + u.Host + u.Path
}

// redactPresignedIn replaces every presigned URL the text carries with its
// redacted form, so a classified failure that names the URL in its Detail
// cannot leak the signature either.
func redactPresignedIn(text string) string {
	urlRe := regexp.MustCompile(`https?://[^\s"'»]+`)
	return urlRe.ReplaceAllStringFunc(text, func(u string) string {
		if strings.Contains(u, "X-Amz-Signature") || strings.Contains(u, "X-Amz-Credential") || strings.Contains(u, "?") {
			return redactPresigned(u)
		}
		return u
	})
}

// busChanged builds the typed error of an API or a feed that no longer
// answers with the shape the capture documents: the source_changed type,
// exit code 7.
func busChanged(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "El conjunto 1392 del NAP ya no responde como la captura documenta.")
	e.Detail = detail
	return e
}

// busFetchMessages is the one-sentence Spanish message of each classified
// fetch failure, for the person reading the terminal. The technical cause
// stays in Detail only, so text mode never repeats itself and never shows
// English.
var busFetchMessages = map[string]string{
	httpx.ErrTypeBlocked:             "El servidor de la consulta bloqueó la petición del horario del bus urbano.",
	httpx.ErrTypeRateLimited:         "El servidor de la consulta pide esperar: la del horario del bus recibió demasiadas peticiones.",
	httpx.ErrTypeUpstreamUnavailable: "El servidor de la consulta no responde bien ahora mismo.",
	httpx.ErrTypeNetwork:             "No hay conexión con el servidor de la consulta ahora mismo.",
	httpx.ErrTypeTestRefused:         "No hay conexión con el servidor de la consulta ahora mismo.",
	httpx.ErrTypeSourceUnavailable:   "El modo sin red no tiene datos del horario del bus en caché.",
	httpx.ErrTypeCanceled:            "La consulta del horario del bus se canceló.",
	// The presigned URL pointed at, or hopped to, a host the flow does not
	// follow: the answer is refused before a socket is opened (P-06), and
	// the person reads it as a changed answer, not as a blocked host.
	httpx.ErrTypeOutsideSede: "La URL de descarga que el NAP nombra apunta a otro host: no se sigue.",
}

// mapBusFetchError translates the classified HTTP failures of internal/httpx
// into the typed errors of internal/errs: the Message is the Spanish sentence
// the person reads and the Detail carries the technical cause for stderr, so
// text mode never prints the same raw error twice.
func mapBusFetchError(err error) error {
	var hxErr *httpx.Error
	if !errors.As(err, &hxErr) {
		var e *errs.Error
		if errors.As(err, &e) {
			return e
		}
		internal := errs.New(errs.TypeInternal, "")
		internal.Detail = err.Error()
		return internal
	}
	var t errs.Type
	switch hxErr.Type {
	case httpx.ErrTypeBlocked:
		t = errs.TypeBlocked
	case httpx.ErrTypeRateLimited:
		t = errs.TypeRateLimited
	case httpx.ErrTypeUpstreamUnavailable:
		t = errs.TypeUpstreamUnavailable
	case httpx.ErrTypeNetwork, httpx.ErrTypeTestRefused:
		t = errs.TypeNetwork
	case httpx.ErrTypeSourceUnavailable:
		t = errs.TypeSourceUnavailable
	case httpx.ErrTypeCanceled:
		t = errs.TypeCancelled
	case httpx.ErrTypeOutsideSede:
		t = errs.TypeSourceChanged
	default:
		t = errs.TypeNetwork
	}
	message, ok := busFetchMessages[hxErr.Type]
	if !ok {
		message = busFetchMessages[httpx.ErrTypeNetwork]
	}
	e := errs.New(t, message)
	// The Detail carries the technical cause; the presigned link inside it is
	// its own authorization, so the signature is redacted before it reaches
	// stderr (JD-A-001).
	e.Detail = redactPresignedIn(hxErr.Error())
	return e
}
