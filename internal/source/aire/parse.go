package aire

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// header is the header row the capture documents (ENV-01 S3): a different
// one means the source changed shape and stops the parse (P-04).
const header = "cd_estacion;ds_estacion;cd_provincia;provincia;fecha;hora;identificador;ds_identificador;ds_medición;valor;unidad;color"

// columns is the number of fields every row carries in the documented shape.
const columns = 12

// alicantePrefix is the station-code prefix of the Alicante stations (ENV-01
// S4): the three municipal stations (03014006, 03014008, 03014009) and the
// port ones (03014011-03014015). The province column is not the filter: the
// province «Alicante/Alacant» covers the whole province, Alcoi included.
const alicantePrefix = "03014"

// noData is the literal the source publishes in valor when the parameter
// carried no reading that hour (ENV-01 S5): such a row never enters.
const noData = "Sin datos"

// Station is one monitoring station of the network: the code and the name
// the source publishes, byte for byte (P-04).
type Station struct {
	Code string
	Name string
}

// Parameter is one measured parameter: the identifier the source publishes
// (CO, NO2, PM10, Temp., ...) and its description.
type Parameter struct {
	ID          string
	Description string
}

// Reading is one hourly reading of one parameter at one station, exactly as
// the source publishes it (ENV-01 S4/S5): the value and the unit are the
// ones of the file, the date and the hour are the ones of the file in solar
// time, and color is the band of the index the source itself gives. Nothing
// is computed, converted or normalized (P-04).
type Reading struct {
	// ID is the deterministic identity of the reading: station code,
	// parameter, date and hour of the file, the four fields that identify
	// it (the source carries no id column).
	ID        string
	Source    string
	SourceURL string
	// RetrievedAt is the fetch moment, stamped by the client (P-08).
	RetrievedAt time.Time
	Station     Station
	Parameter   Parameter
	// Value is the published token (the file carries it unquoted: 13,
	// 0.3), kept as text so no float formatting can rewrite it (P-04).
	Value string
	// Unit is the published unit, byte for byte: the source spells the
	// same unit in several ways across the file (ug/m3, µg/m³, C, ºC, ...)
	// and normalizing it would be inventing (P-04).
	Unit  string
	Date  string
	Time  string
	Color string
}

// parseCSV reads the documented shape of the dataset: the header must be
// the one of the capture, every row must carry its twelve fields, only the
// Alicante stations (03014*) enter, and a row without value («Sin datos» or
// empty) is dropped (S5). It answers the valid readings and the station
// list: every Alicante station the file mentions, even one whose rows carry
// no valid value, so --station can answer honestly about it.
func parseCSV(body []byte, retrievedAt time.Time) ([]Reading, []Station, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, nil, changed("el CSV del portal está vacío")
	}
	r := csv.NewReader(bytes.NewReader(body))
	r.Comma = ';'
	r.FieldsPerRecord = columns
	r.TrimLeadingSpace = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, nil, changed(fmt.Sprintf("el CSV no se pudo leer con la forma documentada (%d columnas por fila, «;»): %v", columns, err))
	}
	if len(records) == 0 || strings.Join(records[0], ";") != header {
		return nil, nil, changed("la cabecera del CSV ya no es la que la captura documenta")
	}
	var (
		readings []Reading
		stations []Station
		seenSt   = map[string]bool{}

		hadAlicante bool
	)
	for _, rec := range records[1:] {
		code, name := rec[0], rec[1]
		if !strings.HasPrefix(code, alicantePrefix) {
			continue
		}
		hadAlicante = true
		if !seenSt[code] {
			seenSt[code] = true
			stations = append(stations, Station{Code: code, Name: name})
		}
		value := strings.TrimSpace(rec[9])
		if value == "" || value == noData {
			continue
		}
		readings = append(readings, Reading{
			ID:          code + "-" + rec[6] + "-" + rec[4] + "-" + rec[5],
			Source:      SourceID,
			SourceURL:   DataURL,
			RetrievedAt: retrievedAt,
			Station:     Station{Code: code, Name: name},
			Parameter:   Parameter{ID: rec[6], Description: rec[7]},
			Value:       value,
			Unit:        rec[10],
			Date:        rec[4],
			Time:        rec[5],
			Color:       rec[11],
		})
	}
	if !hadAlicante {
		return nil, nil, changed("el CSV no trae ninguna estación de Alicante (03014*): el nombrado de la red cambió")
	}
	return readings, stations, nil
}

// changed builds the typed error of a source that no longer answers with the
// shape the captures document: the source_changed type, exit code 7.
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "El portal de datos abiertos de la Generalitat ya no responde como antes para la calidad del aire.")
	e.Detail = detail
	return e
}
