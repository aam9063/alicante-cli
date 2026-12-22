package boe

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

// The JSON shapes of the open-data API (SPIKE-05 §2.2: the unedited capture
// sumario20261014.raw.json is the evidence). The hierarchy is data.sumario →
// diario[] → seccion[] → departamento[] → epigrafe[] → item, and the API
// collapses a single element into a JSON object where an array is expected
// (observed for item and for departamento): the parser accepts both forms,
// the capture proves them.

type rawStatus struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

type rawMetadatos struct {
	Publicacion      string `json:"publicacion"`
	FechaPublicacion string `json:"fecha_publicacion"`
}

type rawItem struct {
	Identificador string `json:"identificador"`
	Control       string `json:"control"`
	Titulo        string `json:"titulo"`
	URLHTML       string `json:"url_html"`
	URLPDF        struct {
		Texto string `json:"texto"`
	} `json:"url_pdf"`
	URLXML string `json:"url_xml"`
}

type rawEpigrafe struct {
	Nombre string          `json:"nombre"`
	Item   json.RawMessage `json:"item"`
}

type rawDepartamento struct {
	Codigo   string          `json:"codigo"`
	Nombre   string          `json:"nombre"`
	Epigrafe json.RawMessage `json:"epigrafe"`
}

type rawSeccion struct {
	Codigo       string          `json:"codigo"`
	Nombre       string          `json:"nombre"`
	Departamento json.RawMessage `json:"departamento"`
}

type rawDiario struct {
	Numero  string          `json:"numero"`
	Seccion json.RawMessage `json:"seccion"`
}

type rawSumario struct {
	Status rawStatus `json:"status"`
	Data   struct {
		Sumario struct {
			Metadatos rawMetadatos    `json:"metadatos"`
			Diario    json.RawMessage `json:"diario"`
		} `json:"sumario"`
	} `json:"data"`
}

// missingSumarioText is the status text of the 404 the API answers for a day
// without BOE. An unknown operation answers another text with the same shape
// (captures sumario20261220.404.xml and operacion-inexistente.404.xml,
// docs/sources.md EXT-BOE).
const missingSumarioText = "La información solicitada no existe"

// rawNotFound is the body of a 404 of the API: XML, whatever Accept asked.
type rawNotFound struct {
	XMLName xml.Name `xml:"response"`
	Code    string   `xml:"status>code"`
	Text    string   `xml:"status>text"`
	Data    struct {
		Inner string `xml:",innerxml"`
	} `xml:"data"`
}

// isMissingSumario reports whether the body of a 404 is the documented answer
// for a day without BOE. Any other 404 is a route that changed.
func isMissingSumario(body []byte) bool {
	var root rawNotFound
	if err := xml.Unmarshal(body, &root); err != nil {
		return false
	}
	return strings.TrimSpace(root.Code) == "404" &&
		strings.TrimSpace(root.Text) == missingSumarioText &&
		strings.TrimSpace(root.Data.Inner) == ""
}

// rawAnnouncement is one item of the sumario before the emisor criterion
// runs: everything the announcement carries, with the section, epigraph and
// department it hangs from.
type rawAnnouncement struct {
	id             string
	title          string
	section        string
	epigraph       string
	department     string
	departmentCode string
	urlHTML        string
	urlPDF         string
}

// parsedSumario is the whole day before the filter: the API-stamped date and
// the diario numero, plus every item of every section.
type parsedSumario struct {
	Date   string
	Number string
	Items  []rawAnnouncement
}

// parseSumario reads one day's sumario body: the status the API reports, the
// publication and the day it stamps (the authoritative date of the entries,
// P-04), and every item of every diario. An unexpected shape stops the parse
// with source_changed (exit 7), never a guess.
func parseSumario(body []byte) (parsedSumario, error) {
	var root rawSumario
	if err := json.Unmarshal(body, &root); err != nil {
		return parsedSumario{}, changed(fmt.Sprintf("el cuerpo del sumario no es el JSON de la API: %v", err))
	}
	if root.Status.Code != "200" {
		return parsedSumario{}, changed(fmt.Sprintf("la API del sumario respondió status %q (%s)", root.Status.Code, root.Status.Text))
	}
	meta := root.Data.Sumario.Metadatos
	if meta.Publicacion != "BOE" {
		return parsedSumario{}, changed(fmt.Sprintf("el sumario anuncia la publicación %q, no el BOE", meta.Publicacion))
	}
	date, err := normalizeDay(meta.FechaPublicacion)
	if err != nil {
		return parsedSumario{}, changed(fmt.Sprintf("la fecha_publicacion del sumario no es una fecha AAAAMMDD legible: %q", meta.FechaPublicacion))
	}
	diarios, err := rawList(root.Data.Sumario.Diario)
	if err != nil {
		return parsedSumario{}, changed(fmt.Sprintf("diario del sumario no es ni objeto ni lista: %v", err))
	}
	if len(diarios) == 0 {
		return parsedSumario{}, changed("el sumario no trae ningún diario")
	}
	parsed := parsedSumario{Date: date}
	for _, d := range diarios {
		var diario rawDiario
		if err := json.Unmarshal(d, &diario); err != nil {
			return parsedSumario{}, changed(fmt.Sprintf("un diario del sumario no se pudo leer: %v", err))
		}
		if parsed.Number == "" {
			parsed.Number = strings.TrimSpace(diario.Numero)
		}
		sections, err := rawList(diario.Seccion)
		if err != nil {
			return parsedSumario{}, changed(fmt.Sprintf("seccion del diario %s no es ni objeto ni lista: %v", diario.Numero, err))
		}
		for _, s := range sections {
			items, err := parseSeccion(s)
			if err != nil {
				return parsedSumario{}, err
			}
			parsed.Items = append(parsed.Items, items...)
		}
	}
	return parsed, nil
}

// parseSeccion walks one section of the diario: its departments (an array,
// or the single-object form the capture shows), each department's epigrafes
// and each epigrafe's items (an array, or the single-object form).
func parseSeccion(body json.RawMessage) ([]rawAnnouncement, error) {
	var seccion rawSeccion
	if err := json.Unmarshal(body, &seccion); err != nil {
		return nil, changed(fmt.Sprintf("una sección del sumario no se pudo leer: %v", err))
	}
	deps, err := rawList(seccion.Departamento)
	if err != nil {
		return nil, changed(fmt.Sprintf("departamento de la sección %s no es ni objeto ni lista: %v", seccion.Codigo, err))
	}
	var items []rawAnnouncement
	for _, d := range deps {
		var dep rawDepartamento
		if err := json.Unmarshal(d, &dep); err != nil {
			return nil, changed(fmt.Sprintf("un departamento del sumario no se pudo leer: %v", err))
		}
		epigrafes, err := rawList(dep.Epigrafe)
		if err != nil {
			return nil, changed(fmt.Sprintf("epigrafe del departamento %s no es ni objeto ni lista: %v", dep.Codigo, err))
		}
		for _, e := range epigrafes {
			var ep rawEpigrafe
			if err := json.Unmarshal(e, &ep); err != nil {
				return nil, changed(fmt.Sprintf("un epígrafe del sumario no se pudo leer: %v", err))
			}
			entries, err := rawList(ep.Item)
			if err != nil {
				return nil, changed(fmt.Sprintf("item del epígrafe %s no es ni objeto ni lista: %v", ep.Nombre, err))
			}
			for _, it := range entries {
				item, err := parseItem(it, seccion.Nombre, ep.Nombre, dep.Codigo, dep.Nombre)
				if err != nil {
					return nil, err
				}
				items = append(items, item)
			}
		}
	}
	return items, nil
}

// parseItem normalizes one item to a rawAnnouncement. The identificador, the
// title and the url_html are required: an item without any of them is a shape
// the source no longer documents. The url_xml is read and discarded: robots.txt
// forbids /diario_boe/xml.php? and the announcement's text is read in the
// BOE, not here (S6, SPIKE-05 §2.4).
func parseItem(body json.RawMessage, section, epigraph, depCode, depName string) (rawAnnouncement, error) {
	var item rawItem
	if err := json.Unmarshal(body, &item); err != nil {
		return rawAnnouncement{}, changed(fmt.Sprintf("un item del sumario no se pudo leer: %v", err))
	}
	if strings.TrimSpace(item.Identificador) == "" {
		return rawAnnouncement{}, changed("un item del sumario no tiene identificador")
	}
	if strings.TrimSpace(item.Titulo) == "" {
		return rawAnnouncement{}, changed(fmt.Sprintf("el item %s del sumario no tiene título", item.Identificador))
	}
	if strings.TrimSpace(item.URLHTML) == "" {
		return rawAnnouncement{}, changed(fmt.Sprintf("el item %s del sumario no tiene url_html", item.Identificador))
	}
	return rawAnnouncement{
		id:             strings.TrimSpace(item.Identificador),
		title:          strings.TrimSpace(item.Titulo),
		section:        section,
		epigraph:       epigraph,
		department:     depName,
		departmentCode: depCode,
		urlHTML:        strings.TrimSpace(item.URLHTML),
		urlPDF:         strings.TrimSpace(item.URLPDF.Texto),
	}, nil
}

// parseDepartamentos reads the auxiliary table the API itself serves: a flat
// map of code → department name (capture departamentos.json). It is the
// emisor's source of truth (S5), so an unexpected shape is a source change.
func parseDepartamentos(body []byte) (map[string]string, error) {
	var root struct {
		Status rawStatus         `json:"status"`
		Data   map[string]string `json:"data"`
	}
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, changed(fmt.Sprintf("el cuerpo de la tabla de departamentos no es el JSON de la API: %v", err))
	}
	if root.Status.Code != "200" {
		return nil, changed(fmt.Sprintf("la tabla de departamentos respondió status %q (%s)", root.Status.Code, root.Status.Text))
	}
	if len(root.Data) == 0 {
		return nil, changed("la tabla de departamentos no trae ningún departamento")
	}
	return root.Data, nil
}

// rawList decodes a JSON value that the API serves as an array, also
// accepting the single-object form the capture shows (one item, one
// departamento). A missing key is an empty list, not an error: sections
// without departments exist (V. Anuncios sin insertos).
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

// normalizeDay parses the AAAAMMDD form the API stamps and answers it
// normalized: eight digits and a real calendar day, or an error.
func normalizeDay(text string) (string, error) {
	t, err := time.Parse(dayLayout, strings.TrimSpace(text))
	if err != nil {
		return "", err
	}
	return t.Format(dayLayout), nil
}

// fmtStatusCode is the Detail of a non-2xx answer on a documented endpoint.
func fmtStatusCode(status int, url string) string {
	return fmt.Sprintf("HTTP %d en %s", status, url)
}
