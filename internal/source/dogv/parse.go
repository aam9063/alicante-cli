package dogv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// The JSON shapes of the day listing (the unedited captures
// api_dogv_date.json and api_latest.json of 2026-12-10 are the evidence).
// The hierarchy is cabecera → disposiciones[], each carrying its section,
// subsection, organismo, fechaPublicacion (dd/mm/yyyy) and codigoInsercion
// (the signatura AAAA/N). The response is one JSON object; disposiciones is
// an array in the capture, and the parser accepts the single-object form
// the SPA's API shows elsewhere (SPIKE-05 §4.4).

type rawCabecera struct {
	NumeroDogv int    `json:"numeroDogv"`
	Fecha      string `json:"fecha"`
	Any        string `json:"any"`
}

type rawSeccion struct {
	ID          int    `json:"id"`
	Descripcion string `json:"descripcion"`
}

type rawDisposicion struct {
	ID               int64      `json:"id"`
	Titulo           string     `json:"titulo"`
	Seccion          rawSeccion `json:"seccion"`
	Subseccion       rawSeccion `json:"subseccion"`
	PaginaInicial    string     `json:"paginaInicial"`
	Organismo        string     `json:"organismo"`
	Consolidacion    bool       `json:"consolidacion"`
	FechaPublicacion string     `json:"fechaPublicacion"`
	CodigoInsercion  string     `json:"codigoInsercion"`
	NumOrden         int        `json:"numOrden"`
	URLPdf           string     `json:"urlPdf"`
	Borrador         bool       `json:"borrador"`
}

// rawItem is one disposition after the parse, before the emisor criterion:
// everything the entry needs (§4 BulletinEntry) plus the organismo the
// criterion reads.
type rawItem struct {
	titulo          string
	organismo       string
	codigoInsercion string
	kind            string
}

// parsedDay is the whole day before the filter: the number the cabecera
// stamps, the date fechaSumario stamps (the authoritative date of the
// entries, P-04) and every disposition.
type parsedDay struct {
	Date   string
	Number string
	Total  int
	Items  []rawItem
	// NoPublication marks a day the DOGV did not publish: the API answers
	// 200 with every field null (a weekend or a holiday). It is data, not a
	// changed source — PUB-06 read it in origin on 2026-12-12, a Saturday.
	NoPublication bool
}

// parseDay reads one day listing body: the number of the DOGV, the date it
// stamps and every disposition. An unexpected shape stops the parse with
// source_changed (exit 7), never a guess.
func parseDay(body []byte) (parsedDay, error) {
	var root struct {
		Cabecera      rawCabecera     `json:"cabecera"`
		Disposiciones json.RawMessage `json:"disposiciones"`
		FechaSumario  string          `json:"fechaSumario"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return parsedDay{}, changed(fmt.Sprintf("el cuerpo del número del DOGV no es el JSON de la API: %v", err))
	}
	if root.Cabecera.NumeroDogv <= 0 {
		// The DOGV does not publish every day, and on a day without a number
		// the API answers 200 with the whole document null. That is «no hay
		// DOGV ese día», not a changed shape (PUB-06) — but ONLY the document
		// it was observed to send: the three section keys present and literally
		// null. Any other 200 that happens to carry no number keeps being a
		// source change, so an error envelope or a new shape is never dressed
		// up as a bank holiday (review JD-A-002).
		if isEmptyDocument(body) {
			return parsedDay{NoPublication: true}, nil
		}
		return parsedDay{}, changed(fmt.Sprintf("el número del DOGV no es legible: %d", root.Cabecera.NumeroDogv))
	}
	date, err := normalizeDay(root.FechaSumario)
	if err != nil {
		return parsedDay{}, changed(fmt.Sprintf("la fechaSumario del número no es una fecha dd-mm-yyyy legible: %q", root.FechaSumario))
	}
	disposiciones, err := rawList(root.Disposiciones)
	if err != nil {
		return parsedDay{}, changed(fmt.Sprintf("disposiciones del número no es ni objeto ni lista: %v", err))
	}
	parsed := parsedDay{
		Date:   date,
		Number: strconv.Itoa(root.Cabecera.NumeroDogv),
		Total:  len(disposiciones),
	}
	for _, d := range disposiciones {
		item, err := parseDisposicion(d)
		if err != nil {
			return parsedDay{}, err
		}
		parsed.Items = append(parsed.Items, item)
	}
	return parsed, nil
}

// parseDisposicion normalizes one disposition to a rawItem. The título and
// the codigoInsercion are required: a disposition without any of them is a
// shape the source no longer documents. The organismo is read as it comes:
// an unattributable disposition simply never matches the emisor (S5). The
// urlPdf of the capture is read and dropped: robots.txt forbids the whole
// /datos/ tree, so no PDF URL ever leaves this package (SPIKE-05 §4.5).
func parseDisposicion(body json.RawMessage) (rawItem, error) {
	var d rawDisposicion
	if err := json.Unmarshal(body, &d); err != nil {
		return rawItem{}, changed(fmt.Sprintf("una disposición del número no se pudo leer: %v", err))
	}
	if strings.TrimSpace(d.Titulo) == "" {
		return rawItem{}, changed(fmt.Sprintf("la disposición %d del número no tiene título", d.ID))
	}
	if strings.TrimSpace(d.CodigoInsercion) == "" {
		return rawItem{}, changed(fmt.Sprintf("la disposición %d del número no tiene codigoInsercion", d.ID))
	}
	return rawItem{
		titulo:          strings.TrimSpace(d.Titulo),
		organismo:       strings.TrimSpace(d.Organismo),
		codigoInsercion: strings.TrimSpace(d.CodigoInsercion),
		kind:            strings.TrimSpace(d.Subseccion.Descripcion),
	}, nil
}

// rawList decodes a JSON value that the API serves as an array, also
// accepting the single-object form. A missing or null key is an empty list,
// not an error: a day without dispositions is valid data (S5).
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

// sumarioLayout is the dd-mm-yyyy form fechaSumario stamps (capture:
// «10-12-2026»).
const sumarioLayout = "02-01-2006"

// normalizeDay parses the fechaSumario form and answers it as the
// YYYY-MM-DD the use-case layer walks with, or an error.
func normalizeDay(text string) (string, error) {
	t, err := time.Parse(sumarioLayout, strings.TrimSpace(text))
	if err != nil {
		return "", err
	}
	return t.Format(dayLayout), nil
}

// emptyKeys are the sections a day's document carries. The DOGV answers 200
// with all three literally null on a day it does not publish; the capture of
// 2026-12-12 (a Saturday) is exactly that, and anything else is a shape change.
var emptyKeys = []string{"cabecera", "disposiciones", "fechaSumario"}

// isEmptyDocument reports whether body is the null document the DOGV serves on
// a day without publication: every section present in the object and literally
// null. A body missing one of them, or with any other value, is not that
// document and falls through to the usual source-changed error.
func isEmptyDocument(body []byte) bool {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return false
	}
	if len(raw) == 0 {
		return false
	}
	for _, key := range emptyKeys {
		value, ok := raw[key]
		if !ok || string(bytes.TrimSpace(value)) != "null" {
			return false
		}
	}
	return true
}
