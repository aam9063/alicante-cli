package cita

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/httpx"
	"github.com/aam9063/alicante-cli/internal/model"
)

// This file holds the three operations that are not reads: the booking, the
// consultation of a booked cita and its cancellation (CITA-03).
//
// The request shapes are evidence, not a guess: they are verbatim in the
// captured bundle of the Angular app (testdata/cita/chunk-QQCODXCQ.js, build
// of 2026-11-24), which is why they can be written without ever sending one:
//
//	POST /crear-cita-previa   {idServicio, idCola, fecha, hora, documento,
//	                           tipoDocumento, nombre, apellido1, apellido2,
//	                           telefono, correo, motivo, impuestos,
//	                           procedencia?}
//	GET  /consultar-cita-previa?codigoCita=&tipoDocumento=&documentoIdentidad=
//	POST /cancelar-cita-previa {codigoCita, tipoDocumento, documentoIdentidad}
//
// The responses of the three are NOT observed: observing them would mean
// booking, consulting or cancelling a real appointment, which this project
// never does on its own (AGENTS.md §2, L2 of the task). So every response is
// parsed defensively: whatever the body gives is kept and everything else
// stays explicit null (P-04), and an unparseable body is a source_changed
// error instead of an invented cita.
//
// Only Book and Cancel send, and only when their Query carries Confirm: the
// source layer never decides to write on its own. Cancel is a write too, and
// an appointment is a single-use state of the server, so neither has a retry
// budget (httpx gives a POST exactly one attempt).

// DocumentType is the kind of identification document in the vocabulary of
// the source (/tipos-documento, SPIKE-01 §3.3): NIF, NIE, PASAPORTE or CIF.
type DocumentType string

// The four kinds the source publishes, verbatim.
const (
	DocumentNIF      DocumentType = "NIF"
	DocumentNIE      DocumentType = "NIE"
	DocumentPassport DocumentType = "PASAPORTE"
	DocumentCIF      DocumentType = "CIF"
)

// documentTypeIDs maps the vocabulary of /tipos-documento to the id the
// write endpoints expect (1..4, verbatim in SPIKE-01 §3.3).
var documentTypeIDs = map[DocumentType]string{
	DocumentNIF:      "1",
	DocumentNIE:      "2",
	DocumentPassport: "3",
	DocumentCIF:      "4",
}

// ParseDocumentType normalizes a document type typed by a person: the
// vocabulary of the source in any case, and the bare id, are accepted; an
// unknown kind names the valid ones instead of being sent blindly.
func ParseDocumentType(raw string) (DocumentType, error) {
	upper := strings.ToUpper(strings.TrimSpace(raw))
	for kind := range documentTypeIDs {
		if string(kind) == upper {
			return kind, nil
		}
	}
	for kind, id := range documentTypeIDs {
		if id == upper {
			return kind, nil
		}
	}
	return "", fmt.Errorf("el tipo de documento %q no es de los que publica la cita previa: usa NIF, NIE, PASAPORTE o CIF", raw)
}

// ID is the identifier the write endpoints expect for this kind.
func (d DocumentType) ID() string { return documentTypeIDs[d] }

// Person is the personal data a booking sends: the shape of the booking form
// of the source. Every field is personal data of the person booking (P-07),
// so it never reaches an output in clear and it is only stored when the
// person asks for a profile.
type Person struct {
	Document     string
	DocumentType DocumentType
	GivenName    string
	FamilyName   string
	SecondFamily string
	Phone        string
	Email        string
	Reason       string
}

// BookingRequest is one booking to send: the gestión, the slot and the
// person. It is built by the app layer from a profile and the flags of
// `cita reservar`.
type BookingRequest struct {
	AreaID  string
	QueueID string
	Date    model.Date
	Time    model.Clock
	Person  Person
}

// ConsultRequest is one consultation of a booked cita: the code the booking
// gave back and the document of the person, which the endpoint asks for.
type ConsultRequest struct {
	Code     string
	Document string
	Type     DocumentType
}

// CancelRequest is one cancellation: the code and the document, the same
// triple the consultation uses.
type CancelRequest struct {
	Code     string
	Document string
	Type     DocumentType
}

// ConfirmQuery is the policy of the two writes: Confirm is the explicit yes
// of the person (--confirm). A query without it never sends anything.
type ConfirmQuery struct {
	Confirm bool
	Offline bool
}

// WriteBody is the JSON body a write would send, in the exact field names of
// the source, so a simulation can show it unchanged (S2 of the task: "devuelve
// lo que enviaría").
type WriteBody struct {
	AreaID        string `json:"idServicio,omitempty"`
	QueueID       string `json:"idCola,omitempty"`
	Date          string `json:"fecha,omitempty"`
	Time          string `json:"hora,omitempty"`
	Document      string `json:"documento,omitempty"`
	DocumentType  string `json:"tipoDocumento,omitempty"`
	GivenName     string `json:"nombre,omitempty"`
	FamilyName    string `json:"apellido1,omitempty"`
	SecondFamily  string `json:"apellido2,omitempty"`
	Phone         string `json:"telefono,omitempty"`
	Email         string `json:"correo,omitempty"`
	Reason        string `json:"motivo,omitempty"`
	Taxes         bool   `json:"impuestos"`
	Code          string `json:"codigoCita,omitempty"`
	IdentDocument string `json:"documentoIdentidad,omitempty"`
}

// BookingResponse is the outcome of one booking attempt: the body that was
// (or would have been) sent, whether it was actually sent, and the cita the
// answer describes, if any.
type BookingResponse struct {
	Body        WriteBody
	Cita        model.Appointment
	Sent        bool
	StatusCode  int
	RetrievedAt time.Time
}

// CancelResponse is the outcome of one cancellation attempt.
type CancelResponse struct {
	Body        WriteBody
	Cita        model.Appointment
	Sent        bool
	StatusCode  int
	RetrievedAt time.Time
}

// consultaBody is what the /consultar-cita-previa body is read as. The field
// names are those of the mapeo the app applies in the captured bundle; a
// body that names something else is not an invented cita: the fields simply
// stay empty (P-04).
type consultaBody struct {
	CodCita    *string `json:"codCita"`
	CodigoCita *string `json:"codigoCita"`
	IdServicio *string `json:"idServicio"`
	IdCola     *string `json:"idCola"`
	Fecha      *string `json:"fecha"`
	Hora       *string `json:"hora"`
	Oficina    *string `json:"oficina"`
	Estado     *string `json:"estado"`
	Documento  *string `json:"documento"`
}

// Booking sends (or, without Confirm, describes) one booking.
//
// Without Confirm nothing leaves the process: the returned body is exactly
// what would be sent, and Sent is false. With Confirm there is exactly one
// POST, with no retry: an appointment is a state of the server, and a second
// attempt could book twice (P-06, P-11).
func (c *Client) Booking(ctx context.Context, req BookingRequest, q ConfirmQuery) (BookingResponse, error) {
	body := WriteBody{
		AreaID:       req.AreaID,
		QueueID:      req.QueueID,
		Date:         req.Date.String(),
		Time:         string(req.Time),
		Document:     strings.TrimSpace(req.Person.Document),
		DocumentType: req.Person.DocumentType.ID(),
		GivenName:    req.Person.GivenName,
		FamilyName:   req.Person.FamilyName,
		SecondFamily: req.Person.SecondFamily,
		Phone:        req.Person.Phone,
		Email:        req.Person.Email,
		Reason:       req.Person.Reason,
		// The booking form asks whether the person is exempt from the
		// municipal tax of the cita; the CLI does not decide that for
		// anybody, so it always sends false and the answer says so.
		Taxes: false,
	}
	if !q.Confirm {
		return BookingResponse{Body: body}, nil
	}
	raw, err := c.post(ctx, "/crear-cita-previa", body, q.Offline)
	if err != nil {
		return BookingResponse{}, err
	}
	cita, err := readWriteAnswer("/crear-cita-previa", raw)
	if err != nil {
		return BookingResponse{}, err
	}
	return BookingResponse{
		Body:        body,
		Cita:        cita,
		Sent:        true,
		StatusCode:  raw.StatusCode,
		RetrievedAt: raw.RetrievedAt.Truncate(time.Second),
	}, nil
}

// Show consults a booked cita. It is a read: the endpoint is a GET and its
// answer is the cita, never cached (a cita changes state: the person can
// cancel it), so it goes with TTL zero.
func (c *Client) Show(ctx context.Context, req ConsultRequest, q Query) (BookingResponse, error) {
	endpoint := fmt.Sprintf("%s/consultar-cita-previa?codigoCita=%s&tipoDocumento=%s&documentoIdentidad=%s",
		c.base, url.QueryEscape(strings.TrimSpace(req.Code)),
		url.QueryEscape(req.Type.ID()), url.QueryEscape(strings.TrimSpace(req.Document)))
	raw, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          endpoint,
		AllowedHosts: c.allowed,
		Refresh:      q.Refresh,
		Offline:      q.Offline,
	})
	if err != nil {
		return BookingResponse{}, mapFetchError(err)
	}
	if raw.StatusCode < 200 || raw.StatusCode >= 300 {
		// The consultation refuses a code or a document it does not know with
		// a 4xx and its own message (observed: 400 {"message":"Código de cita
		// inválido"}). That is an answer, not a changed page.
		return BookingResponse{}, writeStatusError(raw.StatusCode, "/consultar-cita-previa", raw.Body)
	}
	res := raw
	cita, err := parseAppointment(res.Body, model.Date{}, "", "", "", res.RetrievedAt)
	if err != nil {
		return BookingResponse{}, err
	}
	return BookingResponse{Cita: cita, RetrievedAt: res.RetrievedAt.Truncate(time.Second)}, nil
}

// Cancellation sends (or, without Confirm, describes) one cancellation.
func (c *Client) Cancellation(ctx context.Context, req CancelRequest, q ConfirmQuery) (CancelResponse, error) {
	body := WriteBody{
		Code:          strings.TrimSpace(req.Code),
		DocumentType:  req.Type.ID(),
		IdentDocument: strings.TrimSpace(req.Document),
	}
	if !q.Confirm {
		return CancelResponse{Body: body}, nil
	}
	raw, err := c.post(ctx, "/cancelar-cita-previa", body, q.Offline)
	if err != nil {
		return CancelResponse{}, err
	}
	cita, err := readWriteAnswer("/cancelar-cita-previa", raw)
	if err != nil {
		return CancelResponse{}, err
	}
	return CancelResponse{
		Body:        body,
		Cita:        cita,
		Sent:        true,
		StatusCode:  raw.StatusCode,
		RetrievedAt: raw.RetrievedAt.Truncate(time.Second),
	}, nil
}

// post performs the single POST of a write through internal/httpx: the same
// allowlist, User-Agent, per-host slot and test guard as every read, with no
// cache and no retry (httpx gives a non-GET exactly one attempt).
func (c *Client) post(ctx context.Context, path string, body WriteBody, offline bool) (httpx.Result, error) {
	if offline {
		// The honest answer for a write in offline mode: nothing is sent.
		return httpx.Result{}, changed("el modo sin red nunca envía: una reserva o una anulación exige conexión")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return httpx.Result{}, changed(fmt.Sprintf("no se pudo preparar el cuerpo de %s: %v", path, err))
	}
	res, err := c.hc.Fetch(ctx, httpx.Request{
		Source:       cacheNamespace,
		URL:          c.base + path,
		Method:       "POST",
		Body:         payload,
		ContentType:  "application/json",
		AllowedHosts: c.allowed,
	})
	if err != nil {
		return httpx.Result{}, mapFetchError(err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return httpx.Result{}, writeStatusError(res.StatusCode, path, res.Body)
	}
	return res, nil
}

// sentButUnreadable is the answer for a confirmed write whose response the
// CLI cannot read: the write DID leave the process, so the person must know
// it was sent, must not repeat --confirm (a second booking or cancellation
// could double), and must ask for the result with `cita ver` (review
// CITA-03, JD-B-005). The type is source_changed (exit 7): an unreadable
// answer of the source is a changed web the operator must hear about, and
// the message above it is what the person reads.
func sentButUnreadable(path string, res httpx.Result, cause string) *errs.Error {
	e := errs.New(errs.TypeSourceChanged,
		"La cita previa no devolvió una respuesta legible, pero la escritura SÍ se envió: no repitas el comando con --confirm (una segunda reserva o anulación podría duplicarse). Comprueba el resultado con `cita ver --code CODIGO --document DOCUMENTO`.")
	e.Detail = fmt.Sprintf("POST %s (HTTP %d): %s", path, res.StatusCode, cause)
	return e
}

// readWriteAnswer reads the answer of a confirmed write: the same defensive
// parse the consultation uses, but a body that is empty or unreadable after
// the POST was sent is sentButUnreadable, never a silent success and never
// an error that forgets the write was sent (review CITA-03, JD-B-005).
func readWriteAnswer(path string, res httpx.Result) (model.Appointment, error) {
	if len(bytes.TrimSpace(res.Body)) == 0 {
		return model.Appointment{}, sentButUnreadable(path, res, "el cuerpo de la respuesta está vacío")
	}
	cita, err := parseAppointment(res.Body, model.Date{}, "", "", "", res.RetrievedAt)
	if err != nil {
		return model.Appointment{}, sentButUnreadable(path, res, err.Error())
	}
	return cita, nil
}

// isRefusal reports whether a status code is the source refusing the request
// it was given (a 4xx of its own) instead of the page having changed. The
// three endpoints of CITA-03 can refuse data — a code that does not exist, a
// document that does not match it — and say why in their body; the read
// endpoints of the row cannot, which is why this class lives here.
func isRefusal(status int) bool {
	return status == 400 || status == 404 || status == 409
}

// writeStatusError classifies a non-2xx answer of a write: a 4xx is the
// source refusing the request it was given — a code that does not exist, a
// document that does not match it, data it will not take — and its own
// message says why, so it is a not_found (exit 4) with that message and never
// a source_changed. Anything else is a changed source, the same rule the
// reads follow.
//
// The shape of the refusal is observed: a bad code answers
// `{"status":400,"error":"Bad Request","message":"Código de cita inválido",...}`
// on the real API (read of 2026-12-10, no write).
func writeStatusError(status int, path string, body []byte) error {
	message := redactPersonalValues(jsonMessage(body))
	if isRefusal(status) {
		text := "La cita previa no reconoce esos datos."
		if message != "" {
			text = "La cita previa no reconoce esos datos: " + message + "."
		}
		e := errs.New(errs.TypeNotFound, text)
		e.Detail = fmt.Sprintf("HTTP %d en %s (cuerpo: %s)", status, path, redactPersonalValues(compact(body)))
		return e
	}
	return changed(fmt.Sprintf("HTTP %d en %s (cuerpo: %s)", status, path, redactPersonalValues(compact(body))))
}

// sensitivePersonalJSONValue matches the personal-data fields of a write body
// when a source answer or error echo them: the same idea as the sensitive
// query parameters of internal/httpx (review CITA-03, JD-B-012). The names
// stay visible, the values never reach stderr in clear.
var sensitivePersonalJSONValue = regexp.MustCompile(
	`("(?:documentoIdentidad|documento|telefono|correo)"\s*:\s*")[^"]*(")`)

// redactPersonalValues masks the values of the personal-data fields inside a
// body or message that goes into an error detail.
func redactPersonalValues(s string) string {
	return sensitivePersonalJSONValue.ReplaceAllString(s, "${1}[[DATO_OCULTO]]${2}")
}

// jsonMessage reads the `message` field of the JSON error body of the source,
// which is how the API explains a refusal. It is empty when the body is not
// that shape: the caller then keeps its own sentence.
func jsonMessage(body []byte) string {
	var envelope struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return ""
	}
	return strings.TrimSpace(envelope.Message)
}
