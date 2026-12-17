// Package catalog holds the trámites the tramitar mode can drive
// (ARRANQUE §5.5): each entry is one trámite with its start URL, its sede
// domains, whether it asks for a signature, the data to prepare and, when
// the walkthrough saw them, the expected button labels.
//
// The golden rule of this package (§5.5): a trámite enters the catalog only
// after it has been walked for real, end to end, with the identified owner
// (SPIKE-09). The registry starts empty and stays empty until that first
// real walkthrough — the pilot certified empadronamiento, TRAMITA-05 and
// DEP-08 — so no trámite is registered here today: no placeholder and no
// invented trámite may be added to make a command look alive, because a
// plan that names an unwalked trámite would be inventing its sede domains,
// its buttons and its data. The owner asked for exactly this (owner scope,
// 2026-12-16: the catalog is untouched until one real trámite is walked).
package catalog

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// Entry is one trámite of the catalog, in the shape a real walkthrough
// produces (ARRANQUE §5.5).
type Entry struct {
	// ID is the stable identifier the CLI and the agents use: a slug of
	// lowercase letters and digits joined by single hyphens.
	ID string
	// Name is the human name of the trámite, Spanish, as the walkthrough
	// saw it.
	Name string
	// Summary is one line that says what the trámite gives. Optional.
	Summary string
	// StartURL is the https URL a session opens. Never http, never a bare
	// host: the entry starts on the sede.
	StartURL string
	// SedeDomains are the hosts that belong to this trámite's sede: outside
	// them the session is outside and stops (safeguard 6 of §5.5). At
	// least one.
	SedeDomains []string
	// IdentificationDomains are extra hosts of this entry that also count
	// as identification. The policy base of internal/tramitar (Cl@ve, FNMT,
	// eIDAS, AutoFirma, the w2.alicante.es/ciudadano entry screen) always
	// applies on top; extras can only widen it, never narrow it. Optional.
	IdentificationDomains []string
	// NeedsSignature says whether the trámite ends in a signature the
	// person does in the window; the CLI never presses a signature button.
	NeedsSignature bool
	// DataToPrepare is what the walkthrough says the person should have at
	// hand before starting. Optional.
	DataToPrepare []string
	// ExpectedButtons are the button labels the walkthrough saw, when they
	// are stable enough to expect; the live page always wins over this
	// list (safeguard 8). Optional.
	ExpectedButtons []string
	// Methods are the identification methods this trámite accepts, as the
	// walkthrough saw them (ARRANQUE §6.4): only «clave» and
	// «certificate». When empty, the handoff answers the two methods of
	// the sede. Optional.
	Methods []string
	// Alternatives are other ways to complete the identification, with
	// their method and, when there is one, the https URL that opens it.
	// Optional.
	Alternatives []Alternative
}

// Alternative is one other way to complete the identification of a trámite:
// the method it uses and, when there is one, the https URL that opens it.
type Alternative struct {
	// Method is the identification method of the alternative: only
	// «clave» and «certificate».
	Method string
	// URL is the https address that opens the alternative, when there is
	// one. Optional.
	URL string
}

// The identification methods a trámite may declare (ARRANQUE §6.4): the
// handoff methods and the alternative methods may only name these two.
const (
	MethodClave       = "clave"
	MethodCertificate = "certificate"
)

// allowedMethods is the closed set the declared methods may name.
var allowedMethods = map[string]bool{
	MethodClave:       true,
	MethodCertificate: true,
}

// registry is the whole catalog. It stays empty until a trámite is walked
// for real with the identified owner (ARRANQUE §5.5): the first entry comes
// with the pilot walkthrough of TRAMITA-05 and DEP-08.
var registry []Entry

// All returns the entries of the catalog in registration order. The slice is
// a copy, so a caller cannot mutate the registry. Today it is empty: no
// trámite enters without a real walkthrough.
func All() []Entry {
	out := make([]Entry, len(registry))
	copy(out, registry)
	return out
}

// Lookup returns the entry whose ID is exactly the given id. Matching is by
// the whole id: never a prefix and never case-folded.
func Lookup(id string) (Entry, bool) {
	return lookupIn(All(), id)
}

func lookupIn(entries []Entry, id string) (Entry, bool) {
	for _, e := range entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// idPattern is the slug form of an id: lowercase letters and digits in one
// or more groups, joined by single hyphens.
var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Validate checks the invariants every entry must hold before it is planned
// or registered: a non-empty, slug-like id; a non-empty name; an https start
// URL that parses and carries a host; and at least one non-blank sede
// domain, because the outside rule of §5.5 needs them.
func (e Entry) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return errs.New(errs.TypeInternal, "La entrada del catálogo no tiene id.")
	}
	if !idPattern.MatchString(e.ID) {
		return errs.Newf(errs.TypeInternal,
			"El id «%s» no vale: tiene que ser minúsculas, dígitos y guiones (por ejemplo empadronamiento-certificado).",
			e.ID)
	}
	if strings.TrimSpace(e.Name) == "" {
		return errs.Newf(errs.TypeInternal, "La entrada «%s» no tiene nombre.", e.ID)
	}
	u, err := url.Parse(strings.TrimSpace(e.StartURL))
	if err != nil || u == nil || u.Scheme != "https" || u.Hostname() == "" {
		return errs.Newf(errs.TypeInternal,
			"La URL de inicio de «%s» no vale: tiene que ser una URL https con host, y es «%s».",
			e.ID, e.StartURL)
	}
	if len(e.SedeDomains) == 0 {
		return errs.Newf(errs.TypeInternal,
			"La entrada «%s» no tiene dominios de sede: sin ellos la regla de outside de la política no puede parar la sesión.",
			e.ID)
	}
	for _, d := range e.SedeDomains {
		if strings.TrimSpace(d) == "" {
			return errs.Newf(errs.TypeInternal,
				"La entrada «%s» lleva un dominio de sede en blanco.",
				e.ID)
		}
	}
	for _, m := range e.Methods {
		if !allowedMethods[m] {
			return errs.Newf(errs.TypeInternal,
				"La entrada «%s» lleva un método de identificación que no vale: %q (usa clave o certificate).",
				e.ID, m)
		}
	}
	for _, a := range e.Alternatives {
		if !allowedMethods[a.Method] {
			return errs.Newf(errs.TypeInternal,
				"La entrada «%s» lleva una alternativa con un método que no vale: %q (usa clave o certificate).",
				e.ID, a.Method)
		}
		if strings.TrimSpace(a.URL) != "" {
			u, err := url.Parse(strings.TrimSpace(a.URL))
			if err != nil || u == nil || u.Scheme != "https" || u.Hostname() == "" {
				return errs.Newf(errs.TypeInternal,
					"La URL de la alternativa de «%s» no vale: tiene que ser una URL https con host, y es «%s».",
					e.ID, a.URL)
			}
		}
	}
	return nil
}
