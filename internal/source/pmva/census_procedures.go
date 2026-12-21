package pmva

// This file extends the census sheet parser (parse_census.go) to the FIVE
// trámite sheets of the censo de demandantes (the captures of
// testdata/censo/, read at origin on 2026-12-14): alta, renovación,
// modificación de datos, baja de la persona and baja de toda la unidad
// convivencial. Every sheet carries the same useful fields
// (field-tramite-descripcion with object and observations,
// field-tramite-modelo, field-tramite-documentacion when the sheet
// publishes it, and the presentation block field-tramite-enlace — an
// identification tramitador on another site whose published href is kept
// as the direct link for the person to identify with certificate or Cl@ve
// and continue on their own, never called by the program —,
// field-tramite-con-certificado and field-tramite-lugarpresentacion). The
// renovation sheet publishes the two-year validity rule verbatim; the
// renewal reminder of the use cases is arithmetic over that published
// rule and nothing else.

import (
	"context"
	"regexp"
	"strings"
	"time"
)

// CensusKind identifies one of the five census procedures, the kind key
// the table of sheets is read by and the step items carry.
type CensusKind string

// The five kinds of the censo, in the lifecycle order the answer serves:
// alta, renovación, modificación de datos, baja de la persona, baja de
// toda la unidad convivencial.
const (
	CensusAlta         CensusKind = "alta"
	CensusRenovacion   CensusKind = "renovacion"
	CensusModificacion CensusKind = "modificacion"
	CensusBajaPersona  CensusKind = "baja-persona"
	CensusBajaUnidad   CensusKind = "baja-unidad"
)

// The paths of the four sheets the census table adds to the inscription
// one (CensusPath): the real slugs of the portal, two of them truncated
// as the portal publishes them (the README of the capture documents how
// they were found; a guessed longer slug answers 403 with «Página no
// encontrada»).
const (
	RenovacionPath   = "/es/tramites/renovacion-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato"
	ModificacionPath = "/es/tramites/modificacion-datos-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del"
	BajaPersonaPath  = "/es/tramites/baja-persona-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal"
	BajaUnidadPath   = "/es/tramites/baja-toda-unidad-convivencial-censo-demandantes-viviendas-publicas-arrendamiento-del"
)

// censusProcedureDef is one row of the table of the five census sheets:
// its kind, its path and what the capture documents the sheet publishes.
// A wants flag answers the shape guard: a sheet that loses a field the
// capture documents is a changed web, while a field the capture does not
// document is not this parser's answer to miss.
type censusProcedureDef struct {
	Kind               CensusKind
	Path               string
	WantsBases         bool
	WantsDocumentation bool
	// WantsRule pins the two-year validity line the renovation sheet
	// publishes: the sentence the renewal reminder is arithmetic over.
	WantsRule bool
	// WantsIdentification pins the identification tramitador (Cl@ve)
	// the sheet links today in its field-tramite-enlace: if the portal
	// moved the tramitador out of that field, the flag would silently
	// flip to false — that is a changed web, never a sheet to serve
	// without the identification the presentation asks for (JD-A-006).
	WantsIdentification bool
}

// censusProcedureDefs is the table of the five census sheets, in the
// lifecycle order the answer serves them.
var censusProcedureDefs = []censusProcedureDef{
	{Kind: CensusAlta, Path: CensusPath, WantsBases: true, WantsDocumentation: true, WantsIdentification: true},
	{Kind: CensusRenovacion, Path: RenovacionPath, WantsRule: true, WantsIdentification: true},
	{Kind: CensusModificacion, Path: ModificacionPath, WantsDocumentation: true, WantsIdentification: true},
	{Kind: CensusBajaPersona, Path: BajaPersonaPath, WantsBases: true, WantsDocumentation: true, WantsIdentification: true},
	{Kind: CensusBajaUnidad, Path: BajaUnidadPath, WantsBases: true, WantsDocumentation: true, WantsIdentification: true},
}

// CensusProcedureURL answers the canonical URL of the sheet of one kind,
// under the canonical host.
func CensusProcedureURL(kind CensusKind) string {
	for _, def := range censusProcedureDefs {
		if def.Kind == kind {
			return "https://www.alicante.es" + def.Path
		}
	}
	return ""
}

// CensusProcedure is the parsed outcome of one read of one of the five
// census sheets, with the freshness data the response envelope needs
// (P-08). The presentation block links an identification tramitador
// (Cl@ve) on another site: the sheet reports that identification is
// required and keeps the exact published href of that link as data for
// the person to identify with certificate or Cl@ve and continue on their
// own. The program never calls it: the submission is a handoff the person
// makes.
type CensusProcedure struct {
	// Kind is the kind key of the sheet in the table.
	Kind CensusKind
	// Title is the h1 of the sheet, verbatim.
	Title string
	// Object is the published object of the trámite, one line per block
	// element of the description field before its «Observaciones:»
	// apartado, verbatim.
	Object []string
	// Observations is the published «Observaciones:» apartado of the
	// description field, one line per block element, verbatim.
	Observations []string
	// ValidityRule is the published line that carries the two-year
	// validity of the inscription, verbatim; empty when the sheet
	// publishes none.
	ValidityRule string
	// Models are the published models of the sheet
	// (field-tramite-modelo), verbatim.
	Models []DocumentLink
	// Bases is the published bases link (field-tramite-bases); nil when
	// the sheet publishes none.
	Bases *DocumentLink
	// Documentation is the published documentation of the sheet
	// (field-tramite-documentacion), one line per list item, verbatim;
	// empty when the sheet publishes none.
	Documentation []string
	// IdentificationRequired reports that the presentation block links
	// an identification tramitador (Cl@ve) on another site.
	IdentificationRequired bool
	// TramitadorURL is the exact href of the identification tramitador
	// link the presentation block publishes (field-tramite-enlace), the
	// direct URL for the person to identify with certificate or Cl@ve and
	// continue on their own; empty when the field links none. The program
	// never calls it.
	TramitadorURL string
	// WithCertificate reports that the sheet marks the electronic
	// presentation with a digital certificate (field-tramite-con-
	// certificado = «Sí»).
	WithCertificate bool
	// Place is the published presentation place of the sheet
	// (field-tramite-lugarpresentacion); the five captures carry the
	// field empty, so it stays empty unless the portal publishes it.
	Place []string
	// PublishedAt is the og:updated_time stamp of the sheet (RFC3339
	// with offset); an absent stamp stays empty (P-04).
	PublishedAt string
	// RetrievedAt, Stale and FromCache are the freshness stamps of
	// internal/httpx.
	RetrievedAt time.Time
	Stale       bool
	FromCache   bool
}

// observationsMarker is the line of the description field that opens the
// published observations apartado.
var observationsMarker = regexp.MustCompile(`^Observaciones:$`)

// validityLine marks the published line that carries the two-year
// validity of the inscription.
var validityLine = regexp.MustCompile(`(?i)vigencia.*dos a[ñn]os|dos a[ñn]os.*vigencia`)

// certificateYes is the value the sheets publish in the
// field-tramite-con-certificado when the electronic presentation asks
// for a digital certificate.
var certificateYes = regexp.MustCompile(`^Sí$`)

// parseCensusProcedure parses one census trámite sheet into its raw
// shape, against the shape its kind's capture documents. A missing
// title, a foreign content type, or a body that lost any of the fields
// the capture documents is a changed web (exit 7), never a shorter sheet
// (P-04).
func parseCensusProcedure(body []byte, def censusProcedureDef) (CensusProcedure, error) {
	if !nodeTypeTramites.Match(body) {
		return CensusProcedure{}, changed("la página ya no es una ficha de trámite (node-type-tramites)")
	}
	title := pageTitle.FindSubmatch(body)
	if title == nil {
		return CensusProcedure{}, changed("la ficha ya no lleva su título (h1#page-title)")
	}
	procedure := CensusProcedure{Kind: def.Kind, Title: collapse(string(title[1]))}
	if procedure.Title == "" {
		return CensusProcedure{}, changed("la ficha lleva el título vacío")
	}
	if stamp := publishedMeta.FindSubmatch(body); stamp != nil {
		procedure.PublishedAt = string(stamp[1])
	}
	description, ok := fieldItems(body, "field-tramite-descripcion")
	if !ok {
		return CensusProcedure{}, changed("la ficha ya no lleva su campo de descripción (field-tramite-descripcion)")
	}
	var object, observations []string
	seenObservations := false
	for _, item := range description {
		for _, line := range richLines(item) {
			switch {
			case !seenObservations && observationsMarker.MatchString(line):
				seenObservations = true
			case seenObservations:
				observations = append(observations, line)
			default:
				object = append(object, line)
			}
		}
	}
	if !seenObservations {
		return CensusProcedure{}, changed("la descripción de la ficha ya no lleva su apartado de observaciones («Observaciones:»)")
	}
	if len(object) == 0 {
		return CensusProcedure{}, changed("el objeto de la ficha sale vacío")
	}
	procedure.Object = object
	procedure.Observations = observations
	for _, line := range observations {
		if validityLine.MatchString(line) {
			procedure.ValidityRule = line
			break
		}
	}
	if def.WantsRule && procedure.ValidityRule == "" {
		return CensusProcedure{}, changed("la ficha ya no lleva la regla publicada de la vigencia de dos años")
	}

	models, ok := fieldItems(body, "field-tramite-modelo")
	if !ok {
		return CensusProcedure{}, changed("la ficha ya no lleva su campo de modelos (field-tramite-modelo)")
	}
	for _, item := range models {
		procedure.Models = append(procedure.Models, linksOf(item)...)
	}
	if len(procedure.Models) == 0 {
		return CensusProcedure{}, changed("el campo de modelos ya no lleva ningún enlace legible")
	}

	bases, ok := fieldItems(body, "field-tramite-bases")
	if ok {
		links := make([]DocumentLink, 0, 1)
		for _, item := range bases {
			links = append(links, linksOf(item)...)
		}
		if len(links) > 0 {
			procedure.Bases = &links[0]
		}
	}
	if def.WantsBases && procedure.Bases == nil {
		return CensusProcedure{}, changed("la ficha ya no lleva su campo de bases (field-tramite-bases)")
	}

	documentation, ok := fieldItems(body, "field-tramite-documentacion")
	if ok {
		for _, item := range documentation {
			for _, li := range itemRe.FindAllStringSubmatch(string(item), -1) {
				if line := collapse(li[1]); line != "" {
					procedure.Documentation = append(procedure.Documentation, line)
				}
			}
		}
	}
	if def.WantsDocumentation && len(procedure.Documentation) == 0 {
		return CensusProcedure{}, changed("la ficha ya no lleva su campo de documentación (field-tramite-documentacion)")
	}

	enlace, ok := fieldRegion(body, "field-tramite-enlace")
	if !ok {
		return CensusProcedure{}, changed("la ficha ya no lleva su campo de acceso al trámite (field-tramite-enlace)")
	}
	procedure.IdentificationRequired = identificationTramitador.Match(enlace)
	procedure.TramitadorURL = tramitadorLinkOf(enlace)
	if def.WantsIdentification && (!procedure.IdentificationRequired || procedure.TramitadorURL == "") {
		return CensusProcedure{}, changed("la ficha ya no lleva el tramitador con identificación en su campo de acceso al trámite (field-tramite-enlace)")
	}

	if cert, ok := fieldItems(body, "field-tramite-con-certificado"); ok && len(cert) > 0 && certificateYes.MatchString(collapse(string(cert[0]))) {
		procedure.WithCertificate = true
	}
	if place, ok := fieldItems(body, "field-tramite-lugarpresentacion"); ok {
		for _, item := range place {
			procedure.Place = append(procedure.Place, richLines(item)...)
		}
	}
	return procedure, nil
}

// FetchCensusProcedures reads the five census trámite sheets and parses
// them, one polite fetch per sheet (P-06), with the same policy and the
// same changed-web guard as every document of the source. The five
// procedures answer in the lifecycle order of the table; one sheet that
// fails stops the whole answer, never a shorter list of procedures.
func (c *Client) FetchCensusProcedures(ctx context.Context, q Query) ([]CensusProcedure, error) {
	procedures := make([]CensusProcedure, 0, len(censusProcedureDefs))
	for _, def := range censusProcedureDefs {
		body, retrievedAt, stale, fromCache, err := c.fetch(ctx, censusCache, def.Path, q)
		if err != nil {
			return nil, err
		}
		procedure, err := parseCensusProcedure(body, def)
		if err != nil {
			return nil, err
		}
		procedure.RetrievedAt = retrievedAt
		procedure.Stale = stale
		procedure.FromCache = fromCache
		procedures = append(procedures, procedure)
	}
	return procedures, nil
}

// censusProcedureStringDump joins every string the five parsed procedures
// carry, for the tests that pin what may and may not travel in the
// answer.
func censusProcedureStringDump(procedures []CensusProcedure) string {
	parts := make([]string, 0, 64)
	for _, p := range procedures {
		parts = append(parts, p.Title, p.ValidityRule, p.TramitadorURL)
		parts = append(parts, p.Object...)
		parts = append(parts, p.Observations...)
		parts = append(parts, p.Documentation...)
		parts = append(parts, p.Place...)
		if p.Bases != nil {
			parts = append(parts, p.Bases.Label, p.Bases.URL)
		}
		for _, m := range p.Models {
			parts = append(parts, m.Label, m.URL)
		}
	}
	return strings.Join(parts, "\n")
}
