package app

// This file holds the use case of the `street` row (DIA-03, T3): the
// official street catalogue of the Guía Urbana (SRC-GUIA). The row answers
// one text with the candidates the service publishes — the official name
// verbatim and the official code — plus the geometry of the chosen
// candidate, its bounding box in the source's own CRS (EPSG:25830, UTM
// zone 30N, never converted to WGS84), and the nearby facilities resolved
// from the local `places` index (DIA-02). The presentation layer never
// talks to internal/source/guia or internal/store (AGENTS.md §5.1).

import (
	"context"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/equip"
	"github.com/aam9063/alicante-cli/internal/source/guia"
)

// StreetSource is the fetch interface of the address service the use case
// needs; the real implementation lives in internal/source/guia.
type StreetSource interface {
	Fetch(ctx context.Context, text string, q guia.Query) (guia.Suggestions, error)
	FetchGeometry(ctx context.Context, code string, q guia.Query) (guia.Geometry, error)
}

// streetBaseEnv is the environment variable the fetch harness uses to point
// the guia source at a local fixture server (AGENTS.md §2: `make e2e`).
const streetBaseEnv = "ALICANTE_BASE_URL_GUIA"

// streetCRS is the coordinate reference system the service publishes and
// the answer cites: the box is never converted (DIA-03 L4).
const (
	streetCRS     = "EPSG:25830"
	streetCRSName = "UTM huso 30N"
)

// streetNearbyRadiusM is the radius of the nearby facilities, measured in
// metres over the UTM coordinates of the geometry.
const streetNearbyRadiusM = 500

// The notices of the answer (P-05): what the service does not publish is
// said, never guessed in (P-04).
var (
	// StreetCatalogNotice says which catalogue the search runs over.
	StreetCatalogNotice = "La búsqueda corre sobre el catálogo oficial de vías del callejero de la Guía Urbana."
	// StreetNoBarrioNotice: the service publishes no barrio or district.
	StreetNoBarrioNotice = "El servicio no publica el barrio ni el distrito de la vía: lo que la fuente no publica no se inventa."
	// StreetUppercaseNotice: the official name is the callejero's own form.
	StreetUppercaseNotice = "El nombre oficial se sirve tal como lo escribe el callejero: en mayúsculas."
	// StreetCRSNotice: the coordinates are the source's own UTM, untouched.
	StreetCRSNotice = "Las coordenadas de la caja son " + streetCRSName + " (" + streetCRS + "), tal como las publica la fuente, sin convertir."
	// StreetNoRelationNotice: the service publishes no nearby-facilities
	// relation; the ones served come from the local places index.
	StreetNoRelationNotice = "El servicio no publica una relación de equipamientos cercanos: los que se sirven salen del índice local de `places` (radio de " + strconv.Itoa(streetNearbyRadiusM) + " m sobre el trazo)."
	// StreetIndexUnavailableNotice: the local index could not be opened, so
	// no nearby facility can be resolved; the callejero answer itself stays.
	StreetIndexUnavailableNotice = "El índice local de equipamientos no está disponible ahora mismo: no se pueden servir equipamientos cercanos."
	// StreetEmptyNotice is the notice of an empty search: the service
	// answers 200 with an empty list and the row serves it as a success
	// (DIA-03 L5), never an error.
	StreetEmptyNotice = "El servicio no encontró ninguna vía para la consulta: la respuesta llega con la lista vacía y no es un error."
)

// StreetQuery is the query of the `street` command (§5.1, §5.2).
//
// The row carries no Grep: the searched text is the positional argument
// and the service answers with its own ranking over the official
// catalogue, so a second plain-text filter over the handful of hits it
// publishes would ask the same question twice. The CLI refuses --grep as
// a silent no-op instead of accepting it.
type StreetQuery struct {
	// Text is the street text to search; the callejero echoes it in its
	// own uppercase form.
	Text string
	// Limit caps the candidate list (§5.2); zero means no cap.
	Limit int
	// Refresh is --refresh: ignore the cache and refetch.
	Refresh bool
	// Offline is --offline: serve the cache only, never the network.
	Offline bool
}

// StreetCandidate is one hit of the search, exactly as the service
// publishes it (P-04): the official name verbatim — the uppercase the
// callejero writes — and the official code.
type StreetCandidate struct {
	Kind string `json:"kind"` // candidate
	// Name is the official name of the street, byte for byte.
	Name string `json:"name"`
	// Code is the official street code of the callejero.
	Code string `json:"code"`
	// Chosen marks the candidate whose geometry the answer serves (the
	// first hit, the service's own top ranking). It is the only derived
	// field: everything else is published.
	Chosen bool `json:"chosen"`
}

// StreetBox is the bounding box of the geometry, in the source's own CRS.
type StreetBox struct {
	MinEasting  float64 `json:"min_easting"`
	MinNorthing float64 `json:"min_northing"`
	MaxEasting  float64 `json:"max_easting"`
	MaxNorthing float64 `json:"max_northing"`
}

// StreetGeometry is the geometry of the chosen candidate, summarized: the
// published type, the CRS the coordinates are in (never converted,
// DIA-03 L4) and the counts of the published shape.
type StreetGeometry struct {
	Kind string `json:"kind"` // geometry
	// Name and Code are the official name and code of the street the
	// geometry belongs to (the chosen candidate).
	Name string `json:"name"`
	Code string `json:"code"`
	// GeometryType is the geometry type the service publishes.
	GeometryType string `json:"geometry_type"`
	// CRS and CRSName cite the coordinate reference system of the box.
	CRS     string `json:"crs"`
	CRSName string `json:"crs_name"`
	// Box spans the geometry, in EPSG:25830 metres.
	Box StreetBox `json:"box"`
	// Lines, Points and Segments are the counts of the published shape.
	Lines    int `json:"lines"`
	Points   int `json:"points"`
	Segments int `json:"segments"`
}

// StreetNearby is one facility the local places index places near the
// street geometry, with its own source and the date its row entered the
// index. The service publishes no nearby-facilities relation: this is the
// only cross the row serves, and only while the index has rows (DIA-03
// L3).
type StreetNearby struct {
	Kind string `json:"kind"` // nearby
	// ID is the slug of the facility sheet in the local index.
	ID string `json:"id"`
	// Name is the title the sheet publishes.
	Name string `json:"name"`
	// FacilityKind is the innermost level of the published taxonomy; null
	// when the sheet names no type (P-04).
	FacilityKind *string `json:"facility_kind"`
	// Address is the address the sheet renders; null when it publishes none.
	Address *string `json:"address"`
	// DistanceM is the distance to the street geometry, in metres over the
	// UTM coordinates, rounded to the nearest metre.
	DistanceM int `json:"distance_m"`
	// Source and SourceURL are the facility's own source (SRC-EQUIP).
	Source    string `json:"source"`
	SourceURL string `json:"source_url"`
	// IndexedAt is the date the index was synced for this row; nil when the
	// stored row carries no readable stamp, which the notice counts instead
	// of serving an empty date that the schema cannot validate (JD-A-002).
	IndexedAt *string `json:"indexed_at"`
}

// StreetResult holds the answer with its response meta (§6.1).
type StreetResult struct {
	// Query is the query the service echoes, in the callejero's own
	// uppercase form.
	Query string
	// Candidates are the hits, in the service's own ranking.
	Candidates []StreetCandidate
	// Geometry is the geometry of the chosen candidate; nil when the
	// search found nothing.
	Geometry *StreetGeometry
	// Nearby are the facilities the local places index places within the
	// radius of the geometry, nearest first.
	Nearby []StreetNearby
	Meta   output.Meta
}

// WithStreetSource replaces the address service source (tests).
func WithStreetSource(s StreetSource) Option {
	return func(a *App) { a.street = s }
}

// Street answers the `street` row (DIA-03 T3): one suggestions read, one
// geometry read for the chosen candidate (the service's own top ranking,
// two requests at most, P-06), and the nearby cross over the local places
// index. An empty search is a success with its notice (L5), never an
// error: the service answers 200 with an empty list and the use case
// serves exactly that.
func (a *App) Street(ctx context.Context, q StreetQuery) (StreetResult, error) {
	if q.Limit < 0 {
		return StreetResult{}, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if strings.TrimSpace(q.Text) == "" {
		return StreetResult{}, errs.New(errs.TypeUsage, "Indica el texto de la vía a buscar: `alicante street <texto>`.")
	}
	if a.street == nil {
		return StreetResult{}, errs.New(errs.TypeInternal, "Falta la fuente del callejero: no se puede buscar.")
	}
	sugg, err := a.street.Fetch(ctx, q.Text, guia.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return StreetResult{}, err
	}
	candidates := make([]StreetCandidate, 0, len(sugg.Items))
	for i, hit := range sugg.Items {
		if q.Limit > 0 && i >= q.Limit {
			break
		}
		candidates = append(candidates, StreetCandidate{
			Kind:   "candidate",
			Name:   hit.Value,
			Code:   hit.Data,
			Chosen: i == 0,
		})
	}
	res := StreetResult{Query: sugg.Query, Candidates: candidates}
	retrieved, stale := sugg.RetrievedAt, sugg.Stale
	outcome := streetNearbyOutcome{items: []StreetNearby{}}
	if len(candidates) > 0 {
		geom, err := a.street.FetchGeometry(ctx, candidates[0].Code, guia.Query{Refresh: q.Refresh, Offline: q.Offline})
		if err != nil {
			return StreetResult{}, err
		}
		retrieved, stale = geom.RetrievedAt, geom.Stale
		res.Geometry = streetGeometryOf(candidates[0], geom)
		outcome = a.streetNearby(geom)
		res.Nearby = outcome.items
	}
	notice := streetNotice(q, sugg, res, outcome)
	meta := output.Meta{
		Source:      guia.SourceID,
		SourceURL:   guia.ServiceURL,
		RetrievedAt: retrieved.Truncate(time.Second).Format(time.RFC3339),
		Stale:       stale,
		Attribution: attribution,
		Notice:      &notice,
	}
	meta = meta.WithAge(a.now())
	res.Meta = meta
	return res, nil
}

// streetGeometryOf summarizes the published geometry of the chosen
// candidate: the box in the source's own CRS and the counts of the shape.
func streetGeometryOf(chosen StreetCandidate, geom guia.Geometry) *StreetGeometry {
	return &StreetGeometry{
		Kind:         "geometry",
		Name:         chosen.Name,
		Code:         chosen.Code,
		GeometryType: geom.Type,
		CRS:          streetCRS,
		CRSName:      streetCRSName,
		Box: StreetBox{
			MinEasting:  geom.Box.MinEasting,
			MinNorthing: geom.Box.MinNorthing,
			MaxEasting:  geom.Box.MaxEasting,
			MaxNorthing: geom.Box.MaxNorthing,
		},
		Lines:    len(geom.Lines),
		Points:   geom.Points,
		Segments: geom.Segments,
	}
}

// streetNearbyOutcome carries what the nearby cross found, so the notice
// can say exactly what happened: nothing, nothing placed, or the served
// hits, plus the rows the index holds without coordinates.
type streetNearbyOutcome struct {
	items           []StreetNearby
	rows            int
	skippedNoCoords int
	skippedNoDate   int
	indexEmpty      bool
	openFailed      bool
}

// streetNearby resolves the facilities the local places index places
// within the radius of the geometry. The rows are geographic WGS84
// positions the equip sheets publish in their Guía Urbana link; they are
// projected into the street's own CRS to measure the distance (the
// projection is never served: the answer cites UTM for the geometry and
// keeps each facility's own published coordinates, DIA-03 L4). An index
// that cannot be opened does not fail the callejero answer: the notice
// says so.
func (a *App) streetNearby(geom guia.Geometry) streetNearbyOutcome {
	outcome := streetNearbyOutcome{items: []StreetNearby{}}
	index, _, err := a.placesIndex()
	if err != nil {
		outcome.openFailed = true
		return outcome
	}
	rows, err := index.Facilities()
	if err != nil {
		outcome.openFailed = true
		return outcome
	}
	outcome.rows = len(rows)
	if len(rows) == 0 {
		outcome.indexEmpty = true
		return outcome
	}
	for _, row := range rows {
		if row.Latitude == nil || row.Longitude == nil {
			outcome.skippedNoCoords++
			continue
		}
		e, n := utm30N(*row.Latitude, *row.Longitude)
		d := streetDistanceM(e, n, geom.Lines)
		if d > streetNearbyRadiusM {
			continue
		}
		nearby := StreetNearby{
			Kind:      "nearby",
			ID:        row.Slug,
			Name:      row.Title,
			DistanceM: int(math.Round(d)),
			Source:    equip.SourceID,
			SourceURL: row.SourceURL,
		}
		if stamp, err := time.Parse(time.RFC3339, row.RetrievedAt); err == nil {
			indexedAt := stamp.Format(time.RFC3339)
			nearby.IndexedAt = &indexedAt
		} else {
			// The row is served — it is a real facility — but its date is
			// unknown, and an empty stamp would break the schema's own
			// date-time contract (JD-A-002).
			outcome.skippedNoDate++
		}
		if row.Kind != "" {
			kind := row.Kind
			nearby.FacilityKind = &kind
		}
		if row.Address != "" {
			address := row.Address
			nearby.Address = &address
		}
		outcome.items = append(outcome.items, nearby)
	}
	sort.SliceStable(outcome.items, func(i, j int) bool {
		return outcome.items[i].DistanceM < outcome.items[j].DistanceM
	})
	return outcome
}

// streetDistanceM is the shortest planar distance in metres from the point
// (x, y) — UTM coordinates — to the polyline of the published geometry.
func streetDistanceM(x, y float64, lines [][]guia.Point) float64 {
	best := math.Inf(1)
	for _, line := range lines {
		for i := 0; i+1 < len(line); i++ {
			d := streetSegmentDistance(x, y, line[i], line[i+1])
			if d < best {
				best = d
			}
		}
	}
	return best
}

// streetSegmentDistance is the planar distance from (x, y) to the segment
// ab: the perpendicular projection clamped to the segment's ends.
func streetSegmentDistance(x, y float64, a, b guia.Point) float64 {
	abx, aby := b.Easting-a.Easting, b.Northing-a.Northing
	apx, apy := x-a.Easting, y-a.Northing
	length2 := abx*abx + aby*aby
	if length2 == 0 {
		return math.Hypot(apx, apy)
	}
	t := (apx*abx + apy*aby) / length2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	dx, dy := apx-t*abx, apy-t*aby
	return math.Hypot(dx, dy)
}

// streetNotice composes the notice of the response (P-05): what the
// service does not publish — barrio, district, nearby facilities —, what
// the coordinates are, where the nearby facilities come from and what an
// empty search means. The notice is always present: the absences of this
// source are part of the answer.
func streetNotice(q StreetQuery, sugg guia.Suggestions, res StreetResult, outcome streetNearbyOutcome) string {
	parts := []string{StreetCatalogNotice}
	if len(res.Candidates) == 0 {
		parts = append(parts, StreetEmptyNotice)
	} else {
		parts = append(parts, StreetUppercaseNotice)
	}
	parts = append(parts, StreetNoBarrioNotice)
	if res.Geometry != nil {
		parts = append(parts, StreetCRSNotice)
		switch {
		case outcome.openFailed:
			parts = append(parts, StreetIndexUnavailableNotice)
		case outcome.indexEmpty:
			parts = append(parts, PlacesEmptyNotice)
		default:
			parts = append(parts, StreetNoRelationNotice)
			switch {
			case len(res.Nearby) == 1:
				parts = append(parts, "Se sirve 1 equipamiento a menos de "+strconv.Itoa(streetNearbyRadiusM)+" m del trazo.")
			case len(res.Nearby) > 1:
				parts = append(parts, "Se sirven "+strconv.Itoa(len(res.Nearby))+" equipamientos a "+strconv.Itoa(streetNearbyRadiusM)+" m o menos del trazo.")
			default:
				parts = append(parts, "Ninguna fila del índice queda a "+strconv.Itoa(streetNearbyRadiusM)+" m o menos del trazo.")
			}
			if outcome.skippedNoCoords > 0 {
				if outcome.skippedNoCoords == 1 {
					parts = append(parts, "1 fila del índice no lleva coordenadas y no se puede situar.")
				} else {
					parts = append(parts, strconv.Itoa(outcome.skippedNoCoords)+" filas del índice no llevan coordenadas y no se pueden situar.")
				}
			}
			if outcome.skippedNoDate > 0 {
				if outcome.skippedNoDate == 1 {
					parts = append(parts, "1 equipamiento servido no lleva fecha de sincronía en el índice: su campo indexed_at sale nulo.")
				} else {
					parts = append(parts, strconv.Itoa(outcome.skippedNoDate)+" equipamientos servidos no llevan fecha de sincronía en el índice: su campo indexed_at sale nulo.")
				}
			}
		}
	}
	return strings.Join(parts, " ")
}

// ---------------------------------------------------------------------
// EPSG:25830 (UTM huso 30N) sobre el elipsoide GRS80 de ETRS89: la
// proyección que la fuente publica. Sirve para situar las filas del
// índice de `places` (que publican latitud/longitud) en el mismo plano
// que la geometría de la vía y medir la distancia; la proyección nunca
// sale en la respuesta: la caja se sirve tal como la publica la fuente
// (DIA-03 L4) y cada equipamiento lleva sus coordenadas propias.
// ---------------------------------------------------------------------

const (
	utmA    = 6378137.0     // semimayor de GRS80, metros
	utmInvF = 298.257222101 // inversa del aplanamiento de GRS80
	utmK0   = 0.9996        // escala del huso UTM
	utmFE   = 500000.0      // este falso del huso
	utmLon0 = -3.0          // meridiano central del huso 30N
)

// utm30N projects a geographic position into easting and northing in
// EPSG:25830 (UTM zone 30N). The series is the standard transverse
// Mercator expansion to the fifth order of easting and the sixth of
// northing, sub-millimetric at Alicante's distance from the central
// meridian.
func utm30N(latDeg, lonDeg float64) (easting, northing float64) {
	f := 1 / utmInvF
	e2 := f * (2 - f)
	ep2 := e2 / (1 - e2)
	phi := latDeg * math.Pi / 180
	lam := lonDeg * math.Pi / 180
	lam0 := utmLon0 * math.Pi / 180
	sin, cos, tan := math.Sin(phi), math.Cos(phi), math.Tan(phi)
	n := utmA / math.Sqrt(1-e2*sin*sin)
	t := tan * tan
	c := ep2 * cos * cos
	a := (lam - lam0) * cos
	// Meridional arc from the equator.
	m := utmA * ((1-e2/4-3*e2*e2/64-5*e2*e2*e2/256)*phi -
		(3*e2/8+3*e2*e2/32+45*e2*e2*e2/1024)*math.Sin(2*phi) +
		(15*e2*e2/256+45*e2*e2*e2/1024)*math.Sin(4*phi) -
		(35*e2*e2*e2/3072)*math.Sin(6*phi))
	easting = utmFE + utmK0*n*(a+
		(1-t+c)*a*a*a/6+
		(5-18*t+t*t+72*c-58*ep2)*a*a*a*a*a/120)
	northing = utmK0 * (m + n*tan*(a*a/2+
		(5-t+9*c+4*c*c)*a*a*a*a/24+
		(61-58*t+t*t+600*c-330*ep2)*a*a*a*a*a*a/720))
	return easting, northing
}

// utm30NInverse is the inverse of utm30N, for the tests that build a
// facility position from a UTM point of the capture: it returns the
// geographic position (latitude, longitude in degrees).
func utm30NInverse(easting, northing float64) (latDeg, lonDeg float64) {
	f := 1 / utmInvF
	e2 := f * (2 - f)
	ep2 := e2 / (1 - e2)
	lam0 := utmLon0 * math.Pi / 180
	// Footpoint latitude: the meridional arc inverted by its series.
	mu := northing / (utmK0 * utmA * (1 - e2/4 - 3*e2*e2/64 - 5*e2*e2*e2/256))
	e1 := (1 - math.Sqrt(1-e2)) / (1 + math.Sqrt(1-e2))
	phi1 := mu
	phi1 += (3*e1/2 - 27*e1*e1*e1/32) * math.Sin(2*mu)
	phi1 += (21*e1*e1/16 - 55*e1*e1*e1*e1/32) * math.Sin(4*mu)
	phi1 += (151 * e1 * e1 * e1 / 96) * math.Sin(6*mu)
	phi1 += (1097 * e1 * e1 * e1 * e1 / 512) * math.Sin(8*mu)
	sin, cos, tan := math.Sin(phi1), math.Cos(phi1), math.Tan(phi1)
	c1 := ep2 * cos * cos
	t1 := tan * tan
	n1 := utmA / math.Sqrt(1-e2*sin*sin)
	r1 := utmA * (1 - e2) / math.Pow(1-e2*sin*sin, 1.5)
	d := (easting - utmFE) / (n1 * utmK0)
	phi := phi1 - (n1*tan/r1)*((d*d)/2-
		(5+3*t1+6*c1-4*c1*c1-9*ep2)*(d*d*d*d)/24+
		(61+90*t1+298*c1+45*t1*t1-252*ep2-3*c1*c1)*(d*d*d*d*d*d)/720)
	lam := lam0 + (d-
		(1+2*t1+c1)*(d*d*d)/6+
		(5-2*c1+28*t1-3*c1*c1+8*ep2+24*t1*t1)*(d*d*d*d*d)/120)/cos
	return phi * 180 / math.Pi, lam * 180 / math.Pi
}
