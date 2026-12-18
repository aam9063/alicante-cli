package cita

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
)

// Area is one área with citas of /servicio (SPIKE-01 §3.1), normalized: the
// postal code is trimmed and joined to the address for the office, and the
// fields the source leaves null or fills with the bare point "." stay nil
// (P-04).
type Area struct {
	ID     string
	Name   string
	Office *string
	Phone  *string
	Email  *string
}

// Gestion is one gestión (a cola in the vocabulary of the source, SPIKE-01
// §4) of an área. The queue id is local to its área: only the pair
// (AreaID, QueueID) identifies a gestión.
type Gestion struct {
	AreaID      string
	QueueID     string
	Name        string
	Description *string
	// DaysAhead is the booking horizon in days: maxCitas of the source.
	DaysAhead *int
	// NeedsReason is motivo: the booking form demands a comment.
	NeedsReason bool
	// PhoneOnly is colaRestringida: the app hides the online booking panel,
	// so the gestión answers only by phone.
	PhoneOnly bool
}

// rawArea mirrors the field names /servicio actually answers (SPIKE-01
// §3.1); pointers so JSON null stays nil instead of the empty string.
type rawArea struct {
	ID           *string `json:"id"`
	Nombre       *string `json:"nombre"`
	Direccion    *string `json:"direccion"`
	CodigoPostal *string `json:"codigoPostal"`
	Email        *string `json:"email"`
	Telefono     *string `json:"telefono"`
}

// rawGestion mirrors the field names /cola?idServicio= actually answers
// (SPIKE-01 §3.2).
type rawGestion struct {
	ID              *string `json:"id"`
	IDServicio      *string `json:"idServicio"`
	Nombre          *string `json:"nombre"`
	Descripcion     *string `json:"descripcion"`
	MaxCitas        *int    `json:"maxCitas"`
	Motivo          *bool   `json:"motivo"`
	Bono            *bool   `json:"bono"`
	ColaRestringida *bool   `json:"colaRestringida"`
}

// absText normalizes a text the source may omit in two ways: JSON null, the
// empty string, or the bare point "." (observed in email, telefono and
// direccion, SPIKE-01 §3.1). All three mean absence.
func absText(p *string) *string {
	if p == nil {
		return nil
	}
	s := strings.TrimSpace(*p)
	if s == "" || s == "." {
		return nil
	}
	return &s
}

// parseAreas parses one /servicio body. A body that is no longer an array
// of áreas stops with source_changed instead of being guessed (P-04).
func parseAreas(body []byte) ([]Area, error) {
	var raw []rawArea
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, changed(fmt.Sprintf("el cuerpo de /servicio no es una lista de áreas: %v", err))
	}
	areas := make([]Area, 0, len(raw))
	seen := map[string]bool{}
	for i, r := range raw {
		id := ""
		if r.ID != nil {
			id = strings.TrimSpace(*r.ID)
		}
		if id == "" {
			return nil, changed(fmt.Sprintf("el área %d de /servicio no tiene id", i))
		}
		if seen[id] {
			return nil, changed(fmt.Sprintf("el id %q se repite en /servicio", id))
		}
		seen[id] = true
		name := ""
		if r.Nombre != nil {
			name = strings.TrimSpace(*r.Nombre)
		}
		if name == "" {
			return nil, changed(fmt.Sprintf("el área %s de /servicio no tiene nombre", id))
		}
		areas = append(areas, Area{
			ID:     id,
			Name:   name,
			Office: areaOffice(r),
			Phone:  absText(r.Telefono),
			Email:  absText(r.Email),
		})
	}
	return areas, nil
}

// areaOffice composes the office of an área from the address and the postal
// code the /servicio record gives, both as the source publishes them: the
// postal code arrives padded with spaces (SPIKE-01 §3.1) and is trimmed.
// An address of "." (área Distritos) means no office (P-04: nothing is
// invented, nothing is left over).
func areaOffice(r rawArea) *string {
	address := absText(r.Direccion)
	if address == nil {
		return nil
	}
	postal := ""
	if r.CodigoPostal != nil {
		postal = strings.TrimSpace(*r.CodigoPostal)
	}
	if postal == "" || postal == "." {
		return address
	}
	office := *address + ", " + postal
	return &office
}

// parseGestiones parses one /cola?idServicio=<areaID> body. The idServicio
// the body carries is checked against the área asked for: gestiones of
// another área mean the source changed its contract, and mislabelling them
// would put the wrong pair in the model (P-04).
func parseGestiones(body []byte, areaID string) ([]Gestion, error) {
	var raw []rawGestion
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, changed(fmt.Sprintf("el cuerpo de /cola no es una lista de gestiones: %v", err))
	}
	gestiones := make([]Gestion, 0, len(raw))
	for i, r := range raw {
		id := ""
		if r.ID != nil {
			id = strings.TrimSpace(*r.ID)
		}
		if id == "" {
			return nil, changed(fmt.Sprintf("la gestión %d de /cola no tiene id", i))
		}
		if r.IDServicio != nil && strings.TrimSpace(*r.IDServicio) != areaID {
			return nil, changed(fmt.Sprintf("la gestión %q dice idServicio %q, no %q", id, *r.IDServicio, areaID))
		}
		name := ""
		if r.Nombre != nil {
			name = strings.TrimSpace(*r.Nombre)
		}
		if name == "" {
			return nil, changed(fmt.Sprintf("la gestión %q no tiene nombre", id))
		}
		g := Gestion{
			AreaID:  areaID,
			QueueID: id,
			Name:    name,
		}
		if r.Descripcion != nil {
			g.Description = cleanHTMLPointer(*r.Descripcion)
		}
		if r.MaxCitas != nil {
			days := *r.MaxCitas
			g.DaysAhead = &days
		}
		if r.Motivo != nil {
			g.NeedsReason = *r.Motivo
		}
		if r.ColaRestringida != nil {
			g.PhoneOnly = *r.ColaRestringida
		}
		gestiones = append(gestiones, g)
	}
	return gestiones, nil
}

// timeLayout is the shape /citas-disponibles answers (SPIKE-01 §3.4). The
// seconds are real data, but every time slot lives on a minute boundary in
// the booking form of the app, which itself cuts them (map(n=>
// n.substring(0,5)), verbatim in the captured chunk); the model Clock is
// normalized to zero-padded HH:MM, so the parser cuts the same way.
var timeLayout = regexp.MustCompile(`^([0-9]{2}):[0-9]{2}:[0-9]{2}$`)

// parseSlots parses one /citas-disponibles body into the slots of one day
// of one gestión. An empty day (the body answers 200 with [], SPIKE-01
// §3.4) parses to zero slots and no error: it is data, never a failure (T5).
func parseSlots(body []byte, areaID, queueID string, date model.Date, retrievedAt time.Time, sourceURL string) ([]model.AppointmentSlot, error) {
	var times []string
	if err := json.Unmarshal(body, &times); err != nil {
		return nil, changed(fmt.Sprintf("el cuerpo de /citas-disponibles no es una lista de horas: %v", err))
	}
	slots := make([]model.AppointmentSlot, 0, len(times))
	for _, raw := range times {
		t := strings.TrimSpace(raw)
		if !timeLayout.MatchString(t) {
			return nil, changed(fmt.Sprintf("la hora %q de /citas-disponibles no tiene la forma HH:MM:SS", raw))
		}
		hm := t[:5]
		day := date.String()
		stamp := strings.ReplaceAll(day, "-", "") + "-" + strings.ReplaceAll(hm, ":", "")
		slots = append(slots, model.AppointmentSlot{
			Base: model.Base{
				ID:          "cita-hueco-" + areaID + "-" + queueID + "-" + stamp,
				Source:      SourceID,
				SourceURL:   sourceURL,
				RetrievedAt: retrievedAt,
			},
			AreaID:  areaID,
			QueueID: queueID,
			Date:    date,
			Time:    model.Clock(hm),
		})
	}
	return slots, nil
}

// lineBreakTags are the tags the descripcion uses to structure its text
// (SPIKE-01 §3.2): they become line breaks instead of vanishing into the
// text, so the cleaned text keeps its shape.
var lineBreakTags = regexp.MustCompile(`(?i)<br\s*/?>|</p>|<p[^>]*>`)

// anyTag is any other tag of the descripcion (FONT, STRONG, A...).
var anyTag = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)

// cleanHTML strips the HTML of the descripcion keeping its text (T2): the
// structural tags become line breaks, the rest disappear, the entities
// decode and the whitespace collapses inside each line, so the text of the
// source survives byte for byte where it matters (accents included).
func cleanHTML(s string) string {
	s = lineBreakTags.ReplaceAllString(s, "\n")
	s = anyTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	// Drop the empty lines the tags leave behind, keep the rest in order.
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// cleanHTMLPointer cleans a descripcion and returns nil when nothing of the
// text survives. The bare point the source uses for absence is absence too —
// the same criterion absText applies to the /servicio fields — so one source
// never carries two rules for absence (P-04).
func cleanHTMLPointer(s string) *string {
	cleaned := cleanHTML(s)
	if cleaned == "" || cleaned == "." {
		return nil
	}
	return &cleaned
}

// changed builds the typed error of a body that no longer answers with the
// shape SPIKE-01 documents: the source_changed type, exit code 7 (AGENTS.md
// §1: a changed web is stopped and reported, never patched blindly).
func changed(detail string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged, "La web del Ayuntamiento ha cambiado: la API de cita previa ya no responde como antes.")
	e.Detail = detail
	return e
}

// compact renders a body for the error detail, bounded so a huge or binary
// body never floods stderr.
func compact(body []byte) string {
	s := string(bytes.TrimSpace(body))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// parseAppointment reads the body of a booking, a consultation or a
// cancellation into the Appointment entity. The shapes of those three
// answers are NOT observed (observing them would mean writing, which this
// project never does: L2 of CITA-03), so the parse is deliberately
// defensive: every field the body happens to name is kept under both the
// names the captured bundle of the app maps (codCita and codigoCita, for
// example), and everything else stays explicit null (P-04). A body that is
// not a JSON object is a source_changed error: an answer nobody can read is
// a changed source, never an empty cita.
//
// The fallback values (the day, the hour and the pair of the request) fill
// what the answer may omit but the request already knows; they never invent
// a field the request did not carry.
func parseAppointment(body []byte, fallbackDate model.Date, fallbackTime model.Clock, areaID, queueID string, retrievedAt time.Time) (model.Appointment, error) {
	trimmed := bytes.TrimSpace(body)
	cita := model.Appointment{
		Base: model.Base{
			ID:          "cita",
			Source:      SourceID,
			SourceURL:   apiURL,
			RetrievedAt: retrievedAt,
		},
	}
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		// An empty answer describes nothing; it is not an invented cita.
		return cita, nil
	}
	var raw consultaBody
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return model.Appointment{}, changed(fmt.Sprintf("el cuerpo de la cita no es un objeto JSON: %v", err))
	}
	cita.Code = firstNonEmpty(raw.CodCita, raw.CodigoCita)
	cita.AreaID = firstNonEmpty(raw.IdServicio, strPtrOrNil(areaID))
	cita.QueueID = firstNonEmpty(raw.IdCola, strPtrOrNil(queueID))
	if raw.Fecha != nil {
		if d, err := model.ParseDate(strings.TrimSpace(*raw.Fecha)); err == nil {
			cita.Date = &d
		}
	}
	if cita.Date == nil && fallbackDate.String() != "0001-01-01" {
		d := fallbackDate
		cita.Date = &d
	}
	if raw.Hora != nil && strings.TrimSpace(*raw.Hora) != "" {
		// The contract normalizes every wall-clock time to zero-padded HH:MM,
		// the same rule parseSlots applies to the availability hours (review
		// CITA-03, JD-B-008): a hora the body gives as 09:00:00 is stored as
		// 09:00. A hora that does not parse as a clock keeps the raw value
		// the body gave — the parse keeps what the source said (P-04), it
		// does not invent or drop.
		if h, err := model.ParseClock(strings.TrimSpace(*raw.Hora)); err == nil {
			cita.Time = &h
		} else {
			h := model.Clock(strings.TrimSpace(*raw.Hora))
			cita.Time = &h
		}
	}
	if cita.Time == nil && fallbackTime != "" {
		t := fallbackTime
		cita.Time = &t
	}
	cita.Office = raw.Oficina
	cita.Status = raw.Estado
	if raw.Documento != nil {
		masked := model.MaskDocument(*raw.Documento)
		cita.DocumentMasked = &masked
	}
	if cita.Code != nil {
		cita.Base.ID = "cita-" + *cita.Code
	}
	return cita, nil
}

// firstNonEmpty returns the first non-empty pointer, or nil when neither is
// set: an absent field stays null.
func firstNonEmpty(a, b *string) *string {
	for _, candidate := range []*string{a, b} {
		if candidate != nil && strings.TrimSpace(*candidate) != "" {
			value := strings.TrimSpace(*candidate)
			return &value
		}
	}
	return nil
}

// strPtrOrNil returns a pointer to s, or nil when s is empty: an absent
// value never becomes an empty string.
func strPtrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	value := strings.TrimSpace(s)
	return &value
}
