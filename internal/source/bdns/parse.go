package bdns

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// The JSON shapes of the BDNS API (testdata/bdns/, 2026-12-12: the two
// unedited search pages and the unedited detail of convocatoria 948274 are
// the evidence). The parser reads only the fields SUBV-01 S6 serves; the
// rest of the document (sectores, fondos, regiones, documentación...) decodes
// and drops.

// dateLayout is the AAAA-MM-DD form the API stamps in every date field it
// publishes (fechaRecepcion, fechaInicioSolicitud, fechaFinSolicitud).
const dateLayout = "2006-01-02"

// rawSearch is the envelope of one search page: the thin rows and the
// pagination the bounded read needs. The API serves every page with the
// same envelope (pageable, totalElements, totalPages, number...); only
// content and last are read.
type rawSearch struct {
	Content json.RawMessage `json:"content"`
	Last    *bool           `json:"last"`
}

// rawRow is one thin row of a search page.
type rawRow struct {
	ID                 int64  `json:"id"`
	NumeroConvocatoria string `json:"numeroConvocatoria"`
	Descripcion        string `json:"descripcion"`
	FechaRecepcion     string `json:"fechaRecepcion"`
	Nivel1             string `json:"nivel1"`
	Nivel2             string `json:"nivel2"`
	Nivel3             string `json:"nivel3"`
}

// rawDetail is the document the detail endpoint answers for one
// convocatoria.
type rawDetail struct {
	CodigoBDNS           string          `json:"codigoBDNS"`
	Descripcion          string          `json:"descripcion"`
	PresupuestoTotal     *float64        `json:"presupuestoTotal"`
	FechaInicioSolicitud *string         `json:"fechaInicioSolicitud"`
	FechaFinSolicitud    *string         `json:"fechaFinSolicitud"`
	TiposBeneficiarios   json.RawMessage `json:"tiposBeneficiarios"`
}

// rawBeneficiario is one tipo de beneficiario of the detail.
type rawBeneficiario struct {
	Descripcion string `json:"descripcion"`
}

// parsedPage is one search page before the emisor criterion: the rows it
// carried and whether more pages follow.
type parsedPage struct {
	rows []Row
	last bool
}

// parseSearch reads one search page. The rows it answers keep the order the
// API serves them in (P-04). An unexpected shape stops the parse with
// source_changed (exit 7), never a guess: the error messages name what was
// not there. A page without the last flag is a page the bounded read can
// still serve (the walk is capped at two pages), so the flag is only read
// when the API publishes it.
func parseSearch(body []byte) (parsedPage, error) {
	if !json.Valid(body) {
		return parsedPage{}, notJSON("la búsqueda")
	}
	var root rawSearch
	if err := json.Unmarshal(body, &root); err != nil {
		return parsedPage{}, changed(fmt.Sprintf("el cuerpo de la búsqueda no es el JSON del API de BDNS: %v", err))
	}
	if strings.TrimSpace(string(root.Content)) == "" || strings.TrimSpace(string(root.Content)) == "null" {
		return parsedPage{}, changed("la página de búsqueda no trae content")
	}
	var rawRows []rawRow
	if err := json.Unmarshal(root.Content, &rawRows); err != nil {
		return parsedPage{}, changed(fmt.Sprintf("content de la búsqueda no es una lista de convocatorias: %v", err))
	}
	parsed := parsedPage{}
	for _, raw := range rawRows {
		row, err := parseRow(raw)
		if err != nil {
			return parsedPage{}, err
		}
		parsed.rows = append(parsed.rows, row)
	}
	if root.Last != nil {
		parsed.last = *root.Last
	}
	return parsed, nil
}

// parseRow normalizes one thin row. The id, the BDNS code, the title, the
// fechaRecepcion and both fields of the emisor criterion are required: a row
// without any of them is a shape the API no longer documents. Nivel1 is
// never read by the criterion, so a row without it is served as the source
// publishes it (an empty string).
func parseRow(raw rawRow) (Row, error) {
	if raw.ID == 0 {
		return Row{}, changed("una convocatoria de la búsqueda no tiene id")
	}
	code := strings.TrimSpace(raw.NumeroConvocatoria)
	if code == "" {
		return Row{}, changed(fmt.Sprintf("la convocatoria %d de la búsqueda no tiene numeroConvocatoria", raw.ID))
	}
	title := strings.TrimSpace(raw.Descripcion)
	if title == "" {
		return Row{}, changed(fmt.Sprintf("la convocatoria %s de la búsqueda no tiene descripcion", code))
	}
	received := strings.TrimSpace(raw.FechaRecepcion)
	if received == "" {
		return Row{}, changed(fmt.Sprintf("la convocatoria %s de la búsqueda no tiene fechaRecepcion", code))
	}
	if _, err := time.Parse(dateLayout, received); err != nil {
		return Row{}, changed(fmt.Sprintf("la fechaRecepcion de la convocatoria %s no es una fecha AAAA-MM-DD legible: %q", code, received))
	}
	nivel2 := strings.TrimSpace(raw.Nivel2)
	if nivel2 == "" {
		return Row{}, changed(fmt.Sprintf("la convocatoria %s de la búsqueda no tiene nivel2 (municipio)", code))
	}
	nivel3 := strings.TrimSpace(raw.Nivel3)
	if nivel3 == "" {
		return Row{}, changed(fmt.Sprintf("la convocatoria %s de la búsqueda no tiene nivel3 (órgano)", code))
	}
	return Row{
		ID:                 raw.ID,
		NumeroConvocatoria: code,
		Descripcion:        title,
		FechaRecepcion:     received,
		Nivel1:             strings.TrimSpace(raw.Nivel1),
		Nivel2:             nivel2,
		Nivel3:             nivel3,
	}, nil
}

// parseDetail reads the detail of one convocatoria. wantCode is the BDNS
// code the search row asked for: a detail that names another code is a shape
// the API no longer documents (the answer would not be the convocatoria the
// row names). The window of solicitud, the presupuesto and the
// beneficiarios stay null when the detail leaves them out: the capture
// convocatoria_948274.raw.json publishes its window only as prose
// (textInicio/textFin), and that is a real shape the source serves (P-04).
func parseDetail(body []byte, wantCode string) (Detail, error) {
	if !json.Valid(body) {
		return Detail{}, notJSON("el detalle")
	}
	var raw rawDetail
	if err := json.Unmarshal(body, &raw); err != nil {
		return Detail{}, changed(fmt.Sprintf("el cuerpo del detalle no es el JSON del API de BDNS: %v", err))
	}
	code := strings.TrimSpace(raw.CodigoBDNS)
	if code == "" {
		return Detail{}, changed("el detalle no trae codigoBDNS")
	}
	if code != wantCode {
		return Detail{}, changed(fmt.Sprintf("el detalle contestado es el de la convocatoria %s, no el de la pedida (%s)", code, wantCode))
	}
	title := strings.TrimSpace(raw.Descripcion)
	if title == "" {
		return Detail{}, changed(fmt.Sprintf("el detalle de la convocatoria %s no tiene descripcion", code))
	}
	detail := Detail{
		CodigoBDNS:       code,
		Descripcion:      title,
		PresupuestoTotal: raw.PresupuestoTotal,
	}
	if raw.FechaInicioSolicitud != nil {
		start, err := publishedDay(*raw.FechaInicioSolicitud, code, "fechaInicioSolicitud")
		if err != nil {
			return Detail{}, err
		}
		detail.FechaInicioSolicitud = &start
	}
	if raw.FechaFinSolicitud != nil {
		end, err := publishedDay(*raw.FechaFinSolicitud, code, "fechaFinSolicitud")
		if err != nil {
			return Detail{}, err
		}
		detail.FechaFinSolicitud = &end
	}
	beneficiaries, err := parseBeneficiarios(raw.TiposBeneficiarios, code)
	if err != nil {
		return Detail{}, err
	}
	detail.TiposBeneficiarios = beneficiaries
	return detail, nil
}

// parseBeneficiarios reads the tipos de beneficiario: a list of objects with
// descripcion, or the single-object form, or null (the capture publishes an
// empty list).
func parseBeneficiarios(field json.RawMessage, code string) ([]string, error) {
	items, err := rawList(field)
	if err != nil {
		return nil, changed(fmt.Sprintf("tiposBeneficiarios de la convocatoria %s no es ni objeto ni lista: %v", code, err))
	}
	if len(items) == 0 {
		return nil, nil
	}
	var out []string
	for _, item := range items {
		var raw rawBeneficiario
		if err := json.Unmarshal(item, &raw); err != nil {
			return nil, changed(fmt.Sprintf("un tipo de beneficiario de la convocatoria %s no se pudo leer: %v", code, err))
		}
		if strings.TrimSpace(raw.Descripcion) == "" {
			return nil, changed(fmt.Sprintf("un tipo de beneficiario de la convocatoria %s no tiene descripcion", code))
		}
		out = append(out, strings.TrimSpace(raw.Descripcion))
	}
	return out, nil
}

// rawList decodes a JSON value the API serves as a list, also accepting the
// single-object form and null (a missing or null list is empty, not an
// error).
func rawList(field json.RawMessage) ([]json.RawMessage, error) {
	trimmed := strings.TrimSpace(string(field))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var asArray []json.RawMessage
	if err := json.Unmarshal(field, &asArray); err == nil {
		return asArray, nil
	}
	var asObject json.RawMessage
	if err := json.Unmarshal(field, &asObject); err == nil {
		return []json.RawMessage{asObject}, nil
	}
	return nil, fmt.Errorf("valor no estructurado")
}

// publishedDay validates one published date: the AAAA-MM-DD form the API
// stamps, byte for byte, or a shape the API no longer documents.
func publishedDay(value, code, field string) (string, error) {
	day := strings.TrimSpace(value)
	if day == "" {
		return "", changed(fmt.Sprintf("el detalle de la convocatoria %s trae %s vacío", code, field))
	}
	if _, err := time.Parse(dateLayout, day); err != nil {
		return "", changed(fmt.Sprintf("%s de la convocatoria %s no es una fecha AAAA-MM-DD legible: %q", field, code, day))
	}
	return day, nil
}
