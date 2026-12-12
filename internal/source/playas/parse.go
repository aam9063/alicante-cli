package playas

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// Beach is one beach of the collection as the platform publishes it: the
// identity the collection itself carries (Id, Nombre, BanderaAzul) and the
// daily state of UltimaPublicacion when the beach carries one. Nothing is
// computed or guessed in (P-04): a field the platform does not publish stays
// null. The block UsuarioPublica of UltimaPublicacion names the operator of
// the control room: it is not read into this model and it is never served
// (P-07).
type Beach struct {
	ID          string
	Name        string
	BlueFlag    bool
	State       *State
	Source      string
	SourceURL   string
	RetrievedAt time.Time
}

// State is the daily publication block (UltimaPublicacion) of one beach,
// with only the fields the platform publishes (SPIKE-07): the flag of the
// bathing water (Banyo), the water quality report, the weather read and the
// pH level of the analysis. A field the platform leaves null — out of season
// the flag, in the capture — stays null here (S5, P-04).
type State struct {
	// PublishedAt is the FechaRegistro instant, the moment the platform
	// stamped this state with (P-08).
	PublishedAt *time.Time
	// Flag is Banyo, the state of the bathing flag. Out of season it comes
	// null; its shape with a value is not captured yet (SPIKE-07), so a
	// string is served as published and any other JSON form stops the parse
	// with source_changed until a capture documents it (P-04).
	Flag *string
	// Quality is CalidadAgua.Descripcion, the last water quality report.
	Quality *string
	// WaterTemp, TempMax and TempMin are the temperatures the platform
	// publishes, in the units it states (centigrades).
	WaterTemp *float64
	TempMax   *float64
	TempMin   *float64
	// Weather and WindDirection are the Descripcion the platform publishes
	// for its forecast and its wind; WindForce and Humidity are its numbers.
	Weather       *string
	WindDirection *string
	WindForce     *float64
	Humidity      *float64
	// UVIndex is RadiacionUltravioleta.Descripcion ("UVI Máx: Baja").
	UVIndex *string
	// Jellyfish is PeligroMedusas, the medusa warning the platform may
	// publish; null in the capture.
	Jellyfish *string
	// PH is NivelPH, the pH level of the last analysis; always null in the
	// capture (S5).
	PH *float64
	// AnalysisDate is FechaAnalitica, the day of the last water analysis.
	AnalysisDate *string
	// Recommendation is RecomendacionIndicacion, the note the platform
	// publishes with the report, byte for byte.
	Recommendation *string
}

// rawFeed is the FeatureCollection the inner document carries: only the
// features are read, the CRS and the geometry are not beach data.
type rawFeed struct {
	Features []rawFeature `json:"features"`
}

// rawFeature is one feature of the collection: its properties are what the
// parser reads, the geometry (the polygon or the point) is discarded with
// the rest of the feature envelope.
type rawFeature struct {
	Properties rawProperties `json:"properties"`
}

// rawProperties are the property names the platform publishes (SPIKE-07).
// The Servicios, Equipamientos and CertificadosCalidad arrays and the
// geometry stay out of the model: the capture proves them empty, their
// per-item shape is not documented by any capture, and modelling them would
// be inventing it (P-04). The UsuarioPublica block of UltimaPublicacion is
// not a property of this struct either: the operator is not beach data and
// is never read (P-07).
type rawProperties struct {
	ID                int       `json:"Id"`
	Nombre            string    `json:"Nombre"`
	Tipo              string    `json:"Tipo"`
	BanderaAzul       bool      `json:"BanderaAzul"`
	UltimaPublicacion *rawState `json:"UltimaPublicacion"`
}

// rawState mirrors UltimaPublicacion: the envelope carries a few more fields
// (the Mañana variants, the tides the platform does not publish in the
// capture, Mostrar) which are read into nothing (P-04: no invented fields).
type rawState struct {
	FechaRegistro          string          `json:"FechaRegistro"`
	Banyo                  json.RawMessage `json:"Banyo"`
	CalidadAgua            json.RawMessage `json:"CalidadAgua"`
	TempAgua               json.RawMessage `json:"TempAgua"`
	TempMaxima             json.RawMessage `json:"TempMaxima"`
	TempMinima             json.RawMessage `json:"TempMinima"`
	PrevisionMeteorologica json.RawMessage `json:"PrevisionMeteorologica"`
	DireccionViento        json.RawMessage `json:"DireccionViento"`
	FuerzaViento           json.RawMessage `json:"FuerzaViento"`
	HumedadRelativa        json.RawMessage `json:"HumedadRelativa"`
	RadiacionUV            json.RawMessage `json:"RadiacionUltravioleta"`
	PeligroMedusas         json.RawMessage `json:"PeligroMedusas"`
	NivelPH                json.RawMessage `json:"NivelPH"`
	FechaAnalitica         string          `json:"FechaAnalitica"`
	Recomendacion          string          `json:"RecomendacionIndicacion"`
}

// timeLayouts are the instants the platform may publish, most specific
// first: a naive local instant without zone is what the capture carries
// ("2026-12-12T22:40:00"), read in the Madrid zone of the platform.
var timeLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
}

// parseFeed reads the unquoted FeatureCollection and returns the beaches and
// the publication instant the source stamps (the latest FechaRegistro of the
// state it serves). retrievedAt stamps every beach; the unquoting of the
// envelope is the client's step (decodeEnvelope).
func parseFeed(inner []byte, retrievedAt time.Time) ([]Beach, *time.Time, error) {
	var feed rawFeed
	if err := json.Unmarshal(inner, &feed); err != nil {
		return nil, nil, changed(fmt.Sprintf("el GeoJSON interior no se pudo leer: %v", err))
	}
	if len(feed.Features) == 0 {
		return nil, nil, changed("la colección de la plataforma no trae ningún feature")
	}
	var (
		beaches     []Beach
		publication *time.Time
	)
	for _, f := range feed.Features {
		// The first feature of the collection is the coastline polygon
		// ("Costa Blanca (ALC)", Tipo Costa, SPIKE-07): it is not a beach and
		// is discarded. A feature without a name is discarded too: no name,
		// no beach.
		if f.Properties.Tipo != "Playa" || f.Properties.Nombre == "" {
			continue
		}
		beach := Beach{
			ID:       fmt.Sprintf("%d", f.Properties.ID),
			Name:     f.Properties.Nombre,
			BlueFlag: f.Properties.BanderaAzul,
		}
		if f.Properties.UltimaPublicacion != nil {
			state, err := f.Properties.UltimaPublicacion.state()
			if err != nil {
				return nil, nil, err
			}
			beach.State = state
			if state.PublishedAt != nil && (publication == nil || state.PublishedAt.After(*publication)) {
				publication = state.PublishedAt
			}
		}
		beaches = append(beaches, beach)
	}
	if len(beaches) == 0 {
		return nil, nil, changed("la colección de la plataforma no trae ninguna playa")
	}
	return beaches, publication, nil
}

// state normalizes the raw publication block: every field keeps what the
// platform publishes and nothing else, so a shape the captures do not
// document stops the parse with source_changed (P-04).
func (r *rawState) state() (*State, error) {
	s := &State{}
	published, err := parsePlatformTime(r.FechaRegistro)
	if err != nil {
		return nil, err
	}
	s.PublishedAt = published
	if s.Flag, err = nullableFlag(r.Banyo); err != nil {
		return nil, err
	}
	if s.Quality, err = nullableDescription("CalidadAgua", r.CalidadAgua); err != nil {
		return nil, err
	}
	if s.WaterTemp, err = nullableNumber("TempAgua", r.TempAgua); err != nil {
		return nil, err
	}
	if s.TempMax, err = nullableNumber("TempMaxima", r.TempMaxima); err != nil {
		return nil, err
	}
	if s.TempMin, err = nullableNumber("TempMinima", r.TempMinima); err != nil {
		return nil, err
	}
	if s.Weather, err = nullableDescription("PrevisionMeteorologica", r.PrevisionMeteorologica); err != nil {
		return nil, err
	}
	if s.WindDirection, err = nullableDescription("DireccionViento", r.DireccionViento); err != nil {
		return nil, err
	}
	if s.WindForce, err = nullableNumber("FuerzaViento", r.FuerzaViento); err != nil {
		return nil, err
	}
	if s.Humidity, err = nullableNumber("HumedadRelativa", r.HumedadRelativa); err != nil {
		return nil, err
	}
	if s.UVIndex, err = nullableDescription("RadiacionUltravioleta", r.RadiacionUV); err != nil {
		return nil, err
	}
	if s.Jellyfish, err = nullableDescription("PeligroMedusas", r.PeligroMedusas); err != nil {
		return nil, err
	}
	if s.PH, err = nullableNumber("NivelPH", r.NivelPH); err != nil {
		return nil, err
	}
	if r.FechaAnalitica != "" {
		day := r.FechaAnalitica
		s.AnalysisDate = &day
	}
	if r.Recomendacion != "" {
		recommendation := r.Recomendacion
		s.Recommendation = &recommendation
	}
	return s, nil
}

// banyoFlag is the correspondence of the bathing flag the interface of the
// platform itself documents (infoplayas.js, ICON_BANYO: the integers 1, 2
// and 3 paint the green, yellow and red flag; SPIKE-07). Out of season
// Banyo comes null (the capture); any other form — another number, a text,
// an object — is a shape no capture documents and stops the parse (P-04).
var banyoFlag = map[int64]string{
	1: "verde",
	2: "amarilla",
	3: "roja",
}

// nullableFlag reads the bathing flag: null means the platform does not
// publish it right now (the absence the notice says, S5), an integer of
// ICON_BANYO reads its colour, and any other form stops the parse.
func nullableFlag(raw json.RawMessage) (*string, error) {
	if isNull(raw) {
		return nil, nil
	}
	var n int64
	if err := json.Unmarshal(raw, &n); err != nil {
		return nil, changed("el campo Banyo ya no es un entero de bandera ni null: la forma de la plataforma cambió")
	}
	colour, ok := banyoFlag[n]
	if !ok {
		return nil, changed(fmt.Sprintf("el campo Banyo trae el valor %d, que no es ninguno de los enteros de bandera de la plataforma (1, 2, 3)", n))
	}
	return &colour, nil
}

// nullableNumber reads a field the platform publishes as null or a number.
func nullableNumber(name string, raw json.RawMessage) (*float64, error) {
	if isNull(raw) {
		return nil, nil
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err != nil {
		return nil, changed(fmt.Sprintf("el campo %s ya no es número ni null: la forma de la plataforma cambió", name))
	}
	return &n, nil
}

// nullableDescription reads one of the named values the platform publishes
// as an object with a Descripcion (CalidadAgua, PrevisionMeteorologica,
// DireccionViento, RadiacionUltravioleta, PeligroMedusas) or null; a plain
// text is served as the description itself. Any other form stops the parse.
func nullableDescription(name string, raw json.RawMessage) (*string, error) {
	if isNull(raw) {
		return nil, nil
	}
	var described struct {
		Descripcion string `json:"Descripcion"`
	}
	if err := json.Unmarshal(raw, &described); err == nil && described.Descripcion != "" {
		return &described.Descripcion, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return &s, nil
	}
	return nil, changed(fmt.Sprintf("el campo %s ya no es un valor con Descripcion ni null: la forma de la plataforma cambió", name))
}

// isNull reports whether the raw JSON value is null (or absent).
func isNull(raw json.RawMessage) bool {
	return len(raw) == 0 || string(raw) == "null"
}

// parsePlatformTime reads the instants the platform stamps, most specific
// layout first. A naive instant ("2026-12-12T22:40:00", no zone) is read in
// the Madrid zone of the platform, so the freshness the response carries is
// a real instant (P-08) and not a zone invented after the fact. An
// unreadable stamp stops the parse instead of being guessed.
func parsePlatformTime(text string) (*time.Time, error) {
	if text == "" {
		return nil, nil
	}
	for _, layout := range timeLayouts {
		if t, err := time.ParseInLocation(layout, text, model.Madrid()); err == nil {
			return &t, nil
		}
	}
	return nil, changed(fmt.Sprintf("FechaRegistro ilegible en la plataforma de playas: %q", text))
}

// changed builds the typed error of a source that no longer answers with the
// shape the captures document: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La plataforma de playas ya no responde como antes.")
	e.Detail = detail
	return e
}
