package httpx

import (
	"fmt"
	"net/http"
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
)

// Exit codes of ARRANQUE §6.3 carried by *Error.
const (
	// exitCodeUpstream covers blocked, rate_limited and upstream_unavailable.
	exitCodeUpstream = 5
	// exitCodeNetwork covers network and source_unavailable.
	exitCodeNetwork = 6
)

// Error is an ordinary Go error that carries the classification the caller
// needs to pick the exit code (5 or 6) and the error envelope type.
type Error struct {
	// Type is one of the ErrType* constants above.
	Type string
	// ExitCode is the 6.3 exit code this error maps to (5 or 6).
	ExitCode int
	// StatusCode is the HTTP status behind the error, 0 when there was no
	// response at all.
	StatusCode int
	// URL is the request that failed.
	URL string
	// Attempts is the total number of attempts made (1 = no retry).
	Attempts int
	// Err is the underlying cause, if any.
	Err error
}

// Error implements the error interface with a user-facing message in Spanish.
func (e *Error) Error() string {
	switch e.Type {
	case ErrTypeBlocked:
		return fmt.Sprintf("la fuente bloqueó la petición a %s (HTTP %d): no se reintenta", e.URL, e.StatusCode)
	case ErrTypeRateLimited:
		return fmt.Sprintf("la fuente pide esperar a %s (HTTP 429): no se reintenta", e.URL)
	case ErrTypeUpstreamUnavailable:
		return fmt.Sprintf("la fuente no responde bien a %s tras %d intentos (HTTP %d)", e.URL, e.Attempts, e.StatusCode)
	case ErrTypeNetwork:
		if e.Err != nil {
			return fmt.Sprintf("sin conexión con %s tras %d intentos: %v", e.URL, e.Attempts, e.Err)
		}
		return fmt.Sprintf("sin conexión con %s tras %d intentos", e.URL, e.Attempts)
	case ErrTypeSourceUnavailable:
		return fmt.Sprintf("modo sin red y sin datos en caché para %s", e.URL)
	default:
		return fmt.Sprintf("error de %s (HTTP %d)", e.URL, e.StatusCode)
	}
}

// Unwrap exposes the underlying cause so errors.Is and errors.As keep working.
func (e *Error) Unwrap() error { return e.Err }

// retriable reports whether the failure kind deserves another attempt. Only
// 5xx and dropped connections are retried; 403, 429 and anti-bot pages are
// never retried (ARRANQUE §3 P-06).
func retriable(err error) bool {
	hxErr, ok := err.(*Error)
	if !ok {
		return false
	}
	return hxErr.Type == ErrTypeUpstreamUnavailable || hxErr.Type == ErrTypeNetwork
}

// antiBotMarkers are lowercase substrings that identify a bot-challenge page.
// The list stays conservative to avoid false positives on normal municipal
// pages; adjust it when a real capture is documented (docs/sources.md).
var antiBotMarkers = []string{
	"captcha",
	"cf-mitigated",
	"just a moment",
	"attention required",
	"ddos-guard",
	"incapsula",
	"perimeterx",
	"datadome",
}

// antiBotScanLimit bounds how much of the body is scanned for challenge
// markers: challenges appear at the top of the page.
const antiBotScanLimit = 8 * 1024

// isAntiBotPage detects bot-challenge pages that arrive with a success status.
// They must never be retried: hammering the challenge is exactly what the
// guard does not want from us.
func isAntiBotPage(header http.Header, body []byte) bool {
	if strings.TrimSpace(header.Get("Cf-Mitigated")) != "" {
		return true
	}
	scan := body
	if len(scan) > antiBotScanLimit {
		scan = scan[:antiBotScanLimit]
	}
	lower := strings.ToLower(string(scan))
	for _, marker := range antiBotMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
