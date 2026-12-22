package app

// This file holds the use cases of the `do` row implemented so far
// (TRAMITA-03, Ola 2B): `procedures do list` and `procedures do plan ID
// [--browser none|agent|cli]` (§5.1). The plan decides by the browser of the
// caller (§5.5): `none` answers the handoff of §6.4 plus the data to prepare
// and the ten safeguards; `agent` answers the steps for an agent that moves
// its own browser; `cli` describes the session the CLI will drive with
// start/status/fill/shot/click/close, without touching a browser here. The
// golden rule of §5.5 holds in all three: the person identifies and signs
// in the window; the CLI never does.
//
// The catalog comes from internal/tramitar/catalog (injectable for the
// tests): it holds the three trámites walked for real with the identified
// owner (the two of Deportes on 2026-12-18, DEP-08, and the certificado de
// empadronamiento on 2026-12-21, TRAMITA-05). An injected empty catalog
// keeps the honest empty-list and walkthrough-notice answers covered.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/tramitar"
	"github.com/aam9063/alicante-cli/internal/tramitar/catalog"
)

// TramitarCatalog is the catalog the tramitar use cases read: the real
// implementation is internal/tramitar/catalog (All and Lookup); the tests
// inject a fake, so the modes of the plan are provable without registering
// an invented trámite.
type TramitarCatalog interface {
	All() []catalog.Entry
	Lookup(id string) (catalog.Entry, bool)
}

// tramitarCatalogFunc adapts the package functions of internal/tramitar/catalog
// to the TramitarCatalog interface.
type tramitarCatalogFunc struct{}

func (tramitarCatalogFunc) All() []catalog.Entry                   { return catalog.All() }
func (tramitarCatalogFunc) Lookup(id string) (catalog.Entry, bool) { return catalog.Lookup(id) }

// tramitarCDPEnvVar is the environment variable the `auto` mode reads: an
// endpoint configured there means the CLI has a browser to drive, so auto
// behaves like cli; without it, like none (L3).
const tramitarCDPEnvVar = "ALICANTE_BROWSER_CDP"

// The values of --browser (§5.5).
const (
	TramitarBrowserNone  = "none"
	TramitarBrowserAgent = "agent"
	TramitarBrowserCLI   = "cli"
	TramitarBrowserAuto  = "auto"
)

// tramitarPlanModes are the values --browser accepts, in the order the help
// names them.
var tramitarPlanModes = []string{
	TramitarBrowserNone, TramitarBrowserAgent, TramitarBrowserCLI, TramitarBrowserAuto,
}

// tramitarHandoffInstructions is the instruction of §6.4, verbatim.
const tramitarHandoffInstructions = "Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti."

// TramitarEntry is the JSON shape of one catalog entry (P-09): snake_case,
// and the arrays never null.
type TramitarEntry struct {
	// ID is the stable slug of the trámite.
	ID string `json:"id"`
	// Name is the human name of the trámite.
	Name string `json:"name"`
	// Summary is the one-line description; null when the entry carries none.
	Summary *string `json:"summary"`
	// StartURL is the https URL a session opens.
	StartURL string `json:"start_url"`
	// SedeDomains are the hosts of the trámite's sede (safeguard 6).
	SedeDomains []string `json:"sede_domains"`
	// IdentificationDomains are the extra identification hosts of the
	// entry; the policy base always applies on top. Never null.
	IdentificationDomains []string `json:"identification_domains"`
	// NeedsSignature says whether the trámite ends in a signature the
	// person does in the window.
	NeedsSignature bool `json:"needs_signature"`
	// DataToPrepare is what the person should have at hand. Never null.
	DataToPrepare []string `json:"data_to_prepare"`
	// ExpectedButtons are the labels the walkthrough saw, when stable. Never null.
	ExpectedButtons []string `json:"expected_buttons"`
}

// TramitarPlan is the plan of one trámite in one mode (§5.5): what the
// caller does next, with the identification and sede domains, the data to
// prepare and the ten safeguards. The handoff is present only in mode none.
type TramitarPlan struct {
	// ID is the slug of the trámite asked.
	ID string `json:"id"`
	// Name is the human name of the trámite.
	Name string `json:"name"`
	// Mode is the resolved mode: none, agent or cli (auto is resolved before).
	Mode string `json:"mode"`
	// Handoff is the object of §6.4, only in mode none; null otherwise.
	Handoff *output.Handoff `json:"handoff"`
	// StartURL is the URL the session or the person opens.
	StartURL string `json:"start_url"`
	// Steps are the ordered steps of the mode; empty in mode none (the
	// handoff is the whole plan).
	Steps []string `json:"steps"`
	// IdentificationDomains are the domains where nothing is read, written
	// or captured: the policy base plus the entry extras.
	IdentificationDomains []string `json:"identification_domains"`
	// SedeDomains are the hosts of the trámite's sede; outside them the
	// session is outside.
	SedeDomains []string `json:"sede_domains"`
	// DataToPrepare is what the person should have at hand.
	DataToPrepare []string `json:"data_to_prepare"`
	// Rules are the ten safeguards of ARRANQUE §5.5, verbatim.
	Rules []string `json:"rules"`
}

// TramitarListResult holds the catalog entries with their response meta (§6.1).
type TramitarListResult struct {
	Entries []TramitarEntry
	Meta    output.Meta
}

// TramitarPlanQuery is the query of `do plan`: the id of the trámite and the
// --browser value (none, agent, cli or auto).
type TramitarPlanQuery struct {
	ID      string
	Browser string
}

// TramitarPlanResult holds the plan with its response meta (§6.1).
type TramitarPlanResult struct {
	Plan TramitarPlan
	Meta output.Meta
}

// WithTramitarCatalog replaces the catalog of the tramitar use cases (tests).
func WithTramitarCatalog(c TramitarCatalog) Option {
	return func(a *App) { a.tramitarCatalog = c }
}

// emptyTramitarCatalog is a catalog with no entries, for the tests of the
// empty-catalogue case in the layers that cannot name catalog.Entry.
type emptyTramitarCatalog struct{}

func (emptyTramitarCatalog) All() []catalog.Entry                { return []catalog.Entry{} }
func (emptyTramitarCatalog) Lookup(string) (catalog.Entry, bool) { return catalog.Entry{}, false }

// WithEmptyTramitarCatalog replaces the catalog with an empty one, so the
// CLI, MCP and TUI tests can exercise the empty-catalogue answers without
// importing internal/tramitar/catalog.
func WithEmptyTramitarCatalog() Option {
	return func(a *App) { a.tramitarCatalog = emptyTramitarCatalog{} }
}

// WithTramitarCDPEnv replaces the read of the CDP environment variable the
// auto mode consults (tests).
func WithTramitarCDPEnv(f func() string) Option {
	return func(a *App) { a.tramitarCDPEnv = f }
}

// tramitarCatalogOf returns the catalog the use cases read: the injected one
// in the tests, the real registry otherwise.
func (a *App) tramitarCatalogOf() TramitarCatalog {
	if a.tramitarCatalog != nil {
		return a.tramitarCatalog
	}
	return tramitarCatalogFunc{}
}

// tramitarEmptyNotice is the notice an empty catalog carries, in the list
// and in every not_found: the rule of §5.5 said plainly.
const tramitarEmptyNotice = "Ningún trámite está en el catálogo todavía: cada uno entra solo después de recorrerlo de verdad con el propietario identificado."

// newTramitarMeta builds the meta of a local tramitar answer: no fetch, no
// source site, the moment the answer was built.
func (a *App) newTramitarMeta() output.Meta {
	now := a.now()
	return output.Meta{
		Source:      "tramitar",
		SourceURL:   "local://alicante-cli/tramitar",
		RetrievedAt: now.Format(time.RFC3339),
		Attribution: attribution,
	}.WithAge(now)
}

// newTramitarEntry maps a catalog entry to its JSON shape, with the arrays
// never null and the summary null when the entry carries none.
func newTramitarEntry(e catalog.Entry) TramitarEntry {
	out := TramitarEntry{
		ID:                    e.ID,
		Name:                  e.Name,
		StartURL:              e.StartURL,
		SedeDomains:           nonNilStrings(e.SedeDomains),
		IdentificationDomains: nonNilStrings(e.IdentificationDomains),
		NeedsSignature:        e.NeedsSignature,
		DataToPrepare:         nonNilStrings(e.DataToPrepare),
		ExpectedButtons:       nonNilStrings(e.ExpectedButtons),
	}
	if s := strings.TrimSpace(e.Summary); s != "" {
		out.Summary = &s
	}
	return out
}

// nonNilStrings copies a string slice into one that is never null in JSON.
func nonNilStrings(in []string) []string {
	out := make([]string, 0, len(in))
	out = append(out, in...)
	return out
}

// TramitarList lists the catalog of trámites the tramitar mode can drive
// (§5.1). It validates every entry it serves (a bad entry is a data bug, not
// a format) and, when the catalog is empty, it says so in meta.notice: no
// trámite enters until it is walked for real with the identified owner.
func (a *App) TramitarList(_ context.Context) (TramitarListResult, error) {
	entries := a.tramitarCatalogOf().All()
	items := make([]TramitarEntry, 0, len(entries))
	for _, e := range entries {
		if err := e.Validate(); err != nil {
			return TramitarListResult{}, err
		}
		items = append(items, newTramitarEntry(e))
	}
	meta := a.newTramitarMeta()
	if len(items) == 0 {
		notice := tramitarEmptyNotice
		meta.Notice = &notice
	}
	return TramitarListResult{Entries: items, Meta: meta}, nil
}

// TramitarPlan plans one trámite for the browser of the caller (§5.5, S3).
// An unknown --browser is a usage error (code 2); an unknown id is not_found
// (code 4), naming the available ids or the walkthrough rule when the
// catalog is empty; auto behaves like cli when the CDP endpoint is
// configured and like none otherwise (L3). The plan only describes: no
// browser is opened, no session is started, and a connection URL is never
// read or embedded (safeguard 7).
func (a *App) TramitarPlan(_ context.Context, q TramitarPlanQuery) (TramitarPlanResult, error) {
	mode, err := tramitarResolveMode(q.Browser, a.tramitarCDPEnv)
	if err != nil {
		return TramitarPlanResult{}, err
	}
	e, ok := a.tramitarCatalogOf().Lookup(q.ID)
	if !ok {
		return TramitarPlanResult{}, tramitarUnknownID(a.tramitarCatalogOf().All(), q.ID)
	}
	if err := e.Validate(); err != nil {
		return TramitarPlanResult{}, err
	}
	plan := TramitarPlan{
		ID:                    e.ID,
		Name:                  e.Name,
		Mode:                  mode,
		StartURL:              e.StartURL,
		Steps:                 []string{},
		IdentificationDomains: tramitarPlanIdentificationDomains(e),
		SedeDomains:           nonNilStrings(e.SedeDomains),
		DataToPrepare:         nonNilStrings(e.DataToPrepare),
		Rules:                 tramitar.Safeguards(),
	}
	switch mode {
	case TramitarBrowserNone:
		h := handoffOf(e)
		plan.Handoff = &h
	case TramitarBrowserAgent:
		plan.Steps = tramitarAgentSteps(e)
	case TramitarBrowserCLI:
		plan.Steps = tramitarCLISteps(e)
	}
	return TramitarPlanResult{Plan: plan, Meta: a.newTramitarMeta()}, nil
}

// tramitarCDPEnv reads the CDP endpoint variable; it is a field on App so the
// tests inject it.
// tramitarResolveMode resolves the --browser value of §5.5: empty means
// auto, an unknown value is a usage error, and auto is cli when a CDP
// endpoint is configured and none otherwise (L3).
func tramitarResolveMode(browser string, cdpEnv func() string) (string, error) {
	mode := strings.ToLower(strings.TrimSpace(browser))
	if mode == "" {
		mode = TramitarBrowserAuto
	}
	known := false
	for _, m := range tramitarPlanModes {
		if mode == m {
			known = true
			break
		}
	}
	if !known {
		return "", errs.Newf(errs.TypeUsage,
			"El modo --browser «%s» no vale: usa none, agent, cli o auto.",
			browser)
	}
	if mode == TramitarBrowserAuto {
		if strings.TrimSpace(cdpEnv()) != "" {
			mode = TramitarBrowserCLI
		} else {
			mode = TramitarBrowserNone
		}
	}
	return mode, nil
}

// tramitarUnknownID builds the not_found of an unknown id: the walkthrough
// rule when the catalog is empty, the available ids otherwise.
func tramitarUnknownID(entries []catalog.Entry, id string) error {
	if len(entries) == 0 {
		return errs.Newf(errs.TypeNotFound,
			"El trámite «%s» no está en el catálogo: %s",
			id, tramitarEmptyNotice)
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	return errs.Newf(errs.TypeNotFound,
		"El trámite «%s» no está en el catálogo. Trámites disponibles: %s.",
		id, strings.Join(ids, ", "))
}

// handoffOf builds the handoff of §6.4 for a trámite the caller will do in
// its own window: the start URL, the literal instruction and the methods of
// the sede. The entry can declare its own methods and alternatives when the
// walkthrough saw them; without them the handoff keeps the two default
// methods and an empty alternatives array.
func handoffOf(e catalog.Entry) output.Handoff {
	methods := []string{output.MethodClave, output.MethodCertificate}
	if len(e.Methods) > 0 {
		methods = append([]string(nil), e.Methods...)
	}
	h := output.NewHandoff(e.StartURL, tramitarHandoffInstructions, methods,
		output.LevelHigh, output.ClaveUnknown)
	if len(e.Alternatives) > 0 {
		alternatives := make([]output.Alternative, 0, len(e.Alternatives))
		for _, a := range e.Alternatives {
			alternatives = append(alternatives, output.Alternative{Method: a.Method, URL: a.URL})
		}
		h.Alternatives = alternatives
	}
	return h
}

// tramitarPlanIdentificationDomains joins the identification base of the
// policy with the extras of the entry, deduplicated in order of first
// appearance: the extras can only widen the base, and a domain named twice
// does not need two lines.
func tramitarPlanIdentificationDomains(e catalog.Entry) []string {
	all := append(append([]string{}, tramitar.IdentificationDomains()...),
		nonNilStrings(e.IdentificationDomains)...)
	seen := make(map[string]bool, len(all))
	out := make([]string, 0, len(all))
	for _, d := range all {
		if seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out
}

// tramitarAgentSteps are the steps of an agent that moves its own browser
// (§5.5): the person identifies and signs, the forbidden fields and the
// signature buttons stay out of reach, and one step per action.
func tramitarAgentSteps(e catalog.Entry) []string {
	steps := []string{
		"1. Abre tu propio navegador en la URL de inicio del trámite: no se abre ninguna sesión del CLI.",
		"2. Identifícate tú en la ventana con Cl@ve o certificado: en los dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.",
		"3. Lee los campos del formulario en la página (etiqueta, tipo, opciones, obligatorio) y escribe solo los datos que la persona te confirme; nunca en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN: los pone la persona en la ventana.",
		"4. Antes de pulsar un botón que presenta (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar), enseña a la persona lo que se va a presentar y espera su sí; los botones de firma (Firmar, AutoFirma, Cl@ve Firma, Sign) no se pulsan nunca.",
		"5. Los archivos los adjunta la persona en la ventana.",
		fmt.Sprintf("6. Si la página sale de los dominios de la sede (%s), para: la sesión pasa a outside y no se hace nada más.", strings.Join(e.SedeDomains, ", ")),
	}
	return steps
}

// tramitarCLISteps describe the session the CLI will drive, command by
// command (§5.5): start, status each 20-30 s until form, fill, shot, click
// with --confirm only after the sí, and close. Describing only: this plan
// opens no browser and starts no session.
func tramitarCLISteps(e catalog.Entry) []string {
	return []string{
		"1. start: el CLI abre la sesión del navegador y carga la URL de inicio del trámite (procedures do start ID).",
		"2. status: el CLI consulta la fase de la sesión cada 20-30 s hasta form; en identification no se lee, no se escribe y no se hacen capturas.",
		"3. fill: el CLI escribe en los campos los datos que la persona confirme; los campos se leen en vivo de la página y nunca se tocan contraseña, PIN, OTP, tarjeta ni IBAN.",
		"4. shot: el CLI toma una captura del formulario y del botón que presenta, para que la persona revise antes del sí.",
		"5. click: el CLI pulsa el botón que presenta solo con --confirm tras el sí de la persona; sin él el código es 2 confirmation_required, y un botón de firma no se pulsa nunca.",
		"6. close: el CLI cierra la sesión y borra el perfil, las capturas y el fichero 0600 con la URL de conexión.",
		fmt.Sprintf("7. Fuera de los dominios de la sede (%s), la sesión pasa a outside y el CLI se para.", strings.Join(e.SedeDomains, ", ")),
	}
}
