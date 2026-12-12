package httpx

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// Error types follow the exit-code table of ARRANQUE §6.3. The caller maps
// Type (or ExitCode) onto the error envelope; httpx never writes that envelope
// itself (internal/output and internal/errs live elsewhere).
const (
	// ErrTypeBlocked: the source refused us (403) or served an anti-bot page.
	// Exit code 5, never retried.
	ErrTypeBlocked = "blocked"
	// ErrTypeRateLimited: the source asks us to slow down (429).
	// Exit code 5, never retried.
	ErrTypeRateLimited = "rate_limited"
	// ErrTypeUpstreamUnavailable: a 5xx persisted after exhausting the retries.
	// Exit code 5.
	ErrTypeUpstreamUnavailable = "upstream_unavailable"
	// ErrTypeNetwork: the connection dropped or could not be established,
	// after exhausting the retries. Exit code 6.
	ErrTypeNetwork = "network"
	// ErrTypeSourceUnavailable: --offline (or no cache) without a usable cache
	// entry. Exit code 6: no network was even tried.
	ErrTypeSourceUnavailable = "source_unavailable"
	// ErrTypeCanceled: the caller canceled the context (or its deadline
	// passed). ARRANQUE §6.3: "cancelled", exit code 2. Never retried: the
	// caller asked to stop.
	ErrTypeCanceled = "cancelled"
	// ErrTypeTestRefused: in test mode the initial URL or a redirect hop named
	// a host other than 127.0.0.1 and was refused before dialling (ARRANQUE
	// §10). It exists so PR tests fail loudly; it never reaches the CLI in
	// production. Exit code 6.
	ErrTypeTestRefused = "test_refused"
	// ErrTypeOutsideSede: the request (or a redirect hop) named a host outside
	// the allowlist of the request and was refused before a socket was
	// opened, test mode or production alike. Exit code 2 (ARRANQUE §6.3:
	// outside_sede). It never reaches a server.
	ErrTypeOutsideSede = "outside_sede"
)

// Exit codes of ARRANQUE §6.3 carried by *Error.
const (
	// exitCodeCanceled is the code of "cancelled".
	exitCodeCanceled = 2
	// exitCodeOutsideSede is the code of outside_sede (a refusal before any
	// connection, like the other §6.3 rows with code 2).
	exitCodeOutsideSede = 2
	// exitCodeUpstream covers blocked, rate_limited and upstream_unavailable.
	exitCodeUpstream = 5
	// exitCodeNetwork covers network, source_unavailable and test_refused.
	exitCodeNetwork = 6
)

// Error is an ordinary Go error that carries the classification the caller
// needs to pick the exit code (5 or 6) and the error envelope type.
type Error struct {
	// Type is one of the ErrType* constants above.
	Type string
	// ExitCode is the 6.3 exit code this error maps to (2, 5 or 6).
	ExitCode int
	// StatusCode is the HTTP status behind the error, 0 when there was no
	// response at all.
	StatusCode int
	// URL is the request that failed, kept raw in the structured field for
	// the caller. The human-readable message (Error) never carries userinfo.
	URL string
	// Attempts is the total number of attempts made (1 = no retry).
	Attempts int
	// Err is the underlying cause, if any.
	Err error
}

// Error implements the error interface with a user-facing message in Spanish.
// Every URL goes through redactedURL and the cause text through redactCause,
// so no credential reaches the terminal or a log.
func (e *Error) Error() string {
	switch e.Type {
	case ErrTypeBlocked:
		return fmt.Sprintf("la fuente bloqueó la petición a %s (HTTP %d): no se reintenta", redactedURL(e.URL), e.StatusCode)
	case ErrTypeRateLimited:
		return fmt.Sprintf("la fuente pide esperar a %s (HTTP 429): no se reintenta", redactedURL(e.URL))
	case ErrTypeUpstreamUnavailable:
		return fmt.Sprintf("la fuente no responde bien a %s tras %d intentos (HTTP %d)", redactedURL(e.URL), e.Attempts, e.StatusCode)
	case ErrTypeNetwork:
		if e.Err != nil {
			return fmt.Sprintf("sin conexión con %s tras %d intentos: %s", redactedURL(e.URL), e.Attempts, redactCause(e.Err))
		}
		return fmt.Sprintf("sin conexión con %s tras %d intentos", redactedURL(e.URL), e.Attempts)
	case ErrTypeSourceUnavailable:
		return fmt.Sprintf("modo sin red y sin datos en caché para %s", redactedURL(e.URL))
	case ErrTypeCanceled:
		return fmt.Sprintf("petición cancelada a %s tras %d intentos", redactedURL(e.URL), e.Attempts)
	case ErrTypeTestRefused:
		return fmt.Sprintf("en modo test solo se permite el host %s, no %s", testModeHost, redactedURL(e.URL))
	case ErrTypeOutsideSede:
		return fmt.Sprintf("la petición a %s se rechazó antes de conectar: el host no está en la lista de hosts permitidos de esta fuente", redactedURL(e.URL))
	default:
		return fmt.Sprintf("error de %s (HTTP %d)", redactedURL(e.URL), e.StatusCode)
	}
}

// Unwrap exposes the underlying cause so errors.Is and errors.As keep working.
func (e *Error) Unwrap() error { return e.Err }

// canceledErr classifies a cancellation of the caller's context (ARRANQUE
// §6.3: "cancelled", exit code 2). The caller asked to stop, so nothing is
// retried.
func canceledErr(rawURL string, attempts int, err error) *Error {
	return &Error{
		Type:     ErrTypeCanceled,
		ExitCode: exitCodeCanceled,
		URL:      rawURL,
		Attempts: attempts,
		Err:      err,
	}
}

// redactedURL strips the userinfo from a URL before it goes into a
// human-readable message: no credential reaches the terminal or a log. The
// query string is kept on purpose: it is part of the request identity the
// caller needs to reproduce the fetch, and the sources of this CLI never
// carry credentials in the query (docs/sources.md). The raw URL stays
// available in the structured Error.URL field.
func redactedURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	clean := *u
	if clean.User != nil {
		clean.User = nil
	}
	// The query of a URL can name a personal datum (P-07): the citaprevia
	// consulta carries the document of the person in documentoIdentidad, and
	// the classified errors carry their URL, so the sensitive values are
	// masked everywhere an error text is rendered (CITA-03).
	clean.RawQuery = redactedQuery(u.RawQuery)
	return clean.String()
}

// redactedQuery masks the values of the sensitive query parameters (see
// sensitiveQueryParameters), keeping the names so the shape stays readable.
var sensitiveQueryParameters = []string{"documentoIdentidad", "documento"}

// redactedQuery masks the values of the sensitive query parameters, keeping
// the names so the shape stays readable.
func redactedQuery(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return rawQuery
	}
	changed := false
	for _, name := range sensitiveQueryParameters {
		if _, ok := values[name]; ok && len(values[name]) > 0 {
			values[name] = []string{"[[DATO_OCULTO]]"}
			changed = true
		}
	}
	if !changed {
		return rawQuery
	}
	return values.Encode()
}

// userinfoRe matches `//user:password@` inside the text of a wrapped
// net/http error (url.Error), whose URL may still name the userinfo even
// after net/http masks the password.
var userinfoRe = regexp.MustCompile(`//[^\s/:@]+:[^\s@]*@`)

// sensitiveQueryRe matches the sensitive query parameters inside the text of
// a wrapped net/http error, which repeats the full URL of the request: a
// citaprevia consulta error would otherwise carry the document of the person
// in clear (P-07, CITA-03). The lookbehind keeps the prefix (`?` or `&`), so
// `tipoDocumento=1` is never touched.
var sensitiveQueryRe = regexp.MustCompile(`([?&])(documentoIdentidad|documento)=[^&\s"']+`)

// redactCause scrubs any userinfo that the text of a wrapped error may still
// carry, and the values of the sensitive query parameters of any URL it
// repeats.
func redactCause(err error) string {
	if err == nil {
		return ""
	}
	return sensitiveQueryRe.ReplaceAllString(userinfoRe.ReplaceAllString(err.Error(), "//***@"), "$1$2=[[DATO_OCULTO]]")
}

// retriable reports whether the failure kind deserves another attempt. Only
// 5xx and dropped connections are retried; 403, 429, anti-bot pages, a
// canceled context and a test-mode refusal are never retried (ARRANQUE §3
// P-06).
func retriable(err error) bool {
	hxErr, ok := err.(*Error)
	if !ok {
		return false
	}
	return hxErr.Type == ErrTypeUpstreamUnavailable || hxErr.Type == ErrTypeNetwork
}

// antiBotChallenges pairs each known challenge marker with the header
// evidence that must corroborate it. A bare substring in the body is not
// enough: normal municipal pages can mention "captcha" in prose. The
// Cf-Mitigated header alone is enough: the edge only sets it on real
// mitigation.
var antiBotChallenges = []struct {
	serverSubstr string // lowercase substring required in the Server header ("" = any)
	headerName   string // a protection header whose presence is required ("" = none)
	marker       string // lowercase substring required in the body
}{
	{serverSubstr: "cloudflare", marker: "just a moment"},
	{serverSubstr: "cloudflare", marker: "attention required"},
	{serverSubstr: "ddos-guard", marker: "ddos-guard"},
	{serverSubstr: "ddos-guard", marker: "checking your browser"},
	{headerName: "X-Iinfo", marker: "incapsula"},
	{headerName: "X-DataDome", marker: "datadome"},
	{headerName: "X-Perimeterx", marker: "perimeterx"},
}

// antiBotScanLimit bounds how much of the body is scanned for challenge
// markers: challenges appear at the top of the page.
const antiBotScanLimit = 8 * 1024

// isAntiBotPage detects bot-challenge pages that arrive with a success status.
// They must never be retried: hammering the challenge is exactly what the
// guard does not want from us. A page is a challenge only when the
// infrastructure says so: an explicit mitigation header (Cf-Mitigated), or a
// known challenge marker in the body corroborated by the protection product's
// own header.
func isAntiBotPage(header http.Header, body []byte) bool {
	if strings.TrimSpace(header.Get("Cf-Mitigated")) != "" {
		return true
	}
	scan := body
	if len(scan) > antiBotScanLimit {
		scan = scan[:antiBotScanLimit]
	}
	lower := strings.ToLower(string(scan))
	server := strings.ToLower(header.Get("Server"))
	for _, ch := range antiBotChallenges {
		if ch.serverSubstr != "" && !strings.Contains(server, ch.serverSubstr) {
			continue
		}
		if ch.headerName != "" && header.Get(ch.headerName) == "" {
			continue
		}
		if strings.Contains(lower, ch.marker) {
			return true
		}
	}
	return false
}
