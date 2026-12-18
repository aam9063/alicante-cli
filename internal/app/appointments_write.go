package app

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/internal/source/cita"
)

// This file holds the three ways of the appointments row that are not a
// plain read (CITA-03): booking, consulting a booked cita and cancelling it.
//
// The shape of §5.1 is the safety rule: without --confirm the two writes are
// a simulation that never touches the network and answers the body it would
// send, with every personal datum masked; with --confirm there is exactly one
// request. Nothing is ever retried (P-06, P-11: an appointment is a state of
// the server, and a second attempt could book twice). The document of the
// person is masked before it leaves this layer, so no presentation layer ever
// handles a clear one (P-07).

// BookQuery is the query of `appointments book SERVICE --date --time
// --profile NAME|--from-file F [--confirm]` (§5.1, CITA-03).
type BookQuery struct {
	Area  string
	Queue string
	Date  model.Date
	Time  model.Clock
	// Type is --document-type: the explicit kind the person gave for the
	// document. When it is set it wins over the kind the document's shape
	// implies (review CITA-03, JD-B-002).
	Type string
	// Profile is --profile NAME: the profile of the person in the profiles
	// file (0600). Profile and FromFile are exclusive.
	Profile string
	// FromFile is --from-file F: a profile read from a TOML file of its own.
	FromFile string
	// Confirm is --confirm: the express yes of the person. Without it the
	// booking is a simulation and nothing leaves the process.
	Confirm bool
	// Refresh and Offline are the cache policy flags (§5.2).
	Refresh bool
	Offline bool
}

// BookResult is the answer of a booking: the slot, the masked person, the
// body that was (or would have been) sent, and the cita when the source
// answered one.
type BookResult struct {
	AreaID  string
	QueueID string
	// ServiceName and Office are the gestión name and the office of its
	// área as the source publishes them; the MCP elicitation shows them to
	// the person before asking for her yes.
	ServiceName string
	Office      string
	Date        model.Date
	Time        model.Clock
	// ProfileName is the profile the person data came from; empty for
	// --from-file, whose file has no name of its own.
	ProfileName string
	Person      MaskedPerson
	Sent        bool
	Cita        *model.Appointment
	Meta        output.Meta
}

// MaskedPerson is the personal data of a booking as it may be shown: the
// document keeps the last four characters (the mask of ARRANQUE §4) and the
// phone and the email keep only their last digits or their domain, so the
// person recognizes what travels and nobody else can read it. It never holds
// a clear datum.
type MaskedPerson struct {
	Document     string
	DocumentType cita.DocumentType
	GivenName    string
	FamilyName   string
	SecondFamily string
	Phone        string
	Email        string
	Reason       string
}

// ShowQuery is the query of `appointments show --code --document`
// (§5.1, CITA-03). Type is optional and defaults to the kind that fits the
// document's shape.
type ShowQuery struct {
	Code     string
	Document string
	Type     string
	Refresh  bool
	Offline  bool
}

// ShowResult is the answer of the consultation.
type ShowResult struct {
	Cita model.Appointment
	Meta output.Meta
}

// CancelQuery is the query of `appointments cancel --code --document
// [--confirm]` (§5.1, CITA-03).
type CancelQuery struct {
	Code     string
	Document string
	Type     string
	// Confirm is --confirm: without it the cancellation is a simulation.
	Confirm bool
	Offline bool
}

// CancelResult is the answer of a cancellation.
type CancelResult struct {
	Code           string
	DocumentMasked string
	Sent           bool
	Cita           *model.Appointment
	Meta           output.Meta
}

// WithProfilesPath replaces the profiles file of the cita bookings (tests and
// composition roots).
func WithProfilesPath(path string) Option {
	return func(a *App) { a.profilesPath = path }
}

// profileFor resolves the profile of a booking: --profile NAME reads it from
// the profiles file, --from-file reads it from a file of its own. Both are
// exclusive, and a profile that does not exist is a usage error that names
// the ones that do, never a silent booking with an empty person (P-04).
// --from-file is for a file holding exactly one profile: a file with more
// than one is a usage error, never a silent booking with the first (review
// CITA-03, JD-B-014).
func (a *App) profileFor(q BookQuery) (config.Profile, error) {
	switch {
	case q.Profile != "" && q.FromFile != "":
		return config.Profile{}, errs.New(errs.TypeUsage, "Las opciones --profile y --from-file son excluyentes: elige una de las dos.")
	case q.Profile != "":
		profiles, err := config.LoadProfiles(a.profilesPath)
		if err != nil {
			return config.Profile{}, profileFileError(a.profilesPath, err)
		}
		for _, p := range profiles {
			if p.Name == q.Profile {
				return p, nil
			}
		}
		names := make([]string, 0, len(profiles))
		for _, p := range profiles {
			names = append(names, p.Name)
		}
		if len(names) == 0 {
			return config.Profile{}, errs.Newf(errs.TypeUsage,
				"El perfil %q no existe y no hay ninguno guardado. Crea uno en %s o usa --from-file.", q.Profile, a.profilesPath)
		}
		return config.Profile{}, errs.Newf(errs.TypeUsage,
			"El perfil %q no existe. Los perfiles guardados son: %s.", q.Profile, strings.Join(names, ", "))
	case q.FromFile != "":
		profiles, err := config.LoadProfiles(q.FromFile)
		if err != nil {
			return config.Profile{}, profileFileError(q.FromFile, err)
		}
		if len(profiles) == 0 {
			return config.Profile{}, errs.Newf(errs.TypeUsage, "El fichero %s no tiene ningún perfil.", q.FromFile)
		}
		if len(profiles) > 1 {
			return config.Profile{}, errs.Newf(errs.TypeUsage,
				"El fichero %s tiene %d perfiles: --from-file sirve para un fichero con un único perfil. Guarda cada perfil en su propio fichero o usa --profile NOMBRE con los perfiles guardados.", q.FromFile, len(profiles))
		}
		return profiles[0], nil
	default:
		return config.Profile{}, errs.New(errs.TypeUsage,
			"Indica de quién es la cita: --profile NOMBRE (un perfil guardado) o --from-file F (un fichero de perfil).")
	}
}

// profileFileError is the honest answer when the profiles file cannot be
// read: the path is named and the contents never are (the file holds
// personal data, P-07). The detail keeps at most the position the decoder
// reported, never a line of the file (review CITA-03, JD-B-016).
func profileFileError(path string, err error) *errs.Error {
	e := errs.Newf(errs.TypeUsage, "No se pudo leer el fichero de perfiles %s.", path)
	// The format is documented on the help of the row: an array of tables
	// [[profiles]] with the fields of a saved profile.
	detail := "el fichero de perfiles no es válido: revisa su formato (tablas [[profiles]] con name, document, document_type, given_name, family_name, second_family_name, phone, email y reason) y sus permisos (0600)"
	if m := profilePositionRe.FindStringSubmatch(err.Error()); m != nil {
		detail = fmt.Sprintf("el fichero de perfiles no es válido: problema en la línea %s", m[1])
	}
	e.Detail = detail
	return e
}

// profilePositionRe matches the line a decoder may report in the text of a
// wrapped error ("toml: line 3: ...", or a Spanish wording), so the detail
// of a profiles-file failure can name the position without ever quoting the
// contents of the file.
var profilePositionRe = regexp.MustCompile(`(?i)(?:line|línea|línia)\s+(\d+)`)

// maskPhone keeps the last three digits of a phone: enough for the person to
// recognize it, not enough to call it.
func maskPhone(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	if digits == "" {
		return ""
	}
	if len(digits) <= 3 {
		return "***"
	}
	return "***" + digits[len(digits)-3:]
}

// maskEmail keeps the domain of an email: enough to recognize the account,
// never the local part.
func maskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 0 {
		return "***"
	}
	return "***" + email[at:]
}

// maskPerson masks every personal datum of a booking before it is shown.
func maskPerson(p cita.Person) MaskedPerson {
	return MaskedPerson{
		Document:     model.MaskDocument(p.Document),
		DocumentType: p.DocumentType,
		GivenName:    p.GivenName,
		FamilyName:   p.FamilyName,
		SecondFamily: p.SecondFamily,
		Phone:        maskPhone(p.Phone),
		Email:        maskEmail(p.Email),
		Reason:       p.Reason,
	}
}

// citaMeta is the response meta of the three ways: the source, the canonical
// API URL, the freshness of the answer and the attribution of P-05.
func citaMeta(retrieved time.Time, notice *string) output.Meta {
	return output.Meta{
		Source:      cita.SourceID,
		SourceURL:   cita.APIURL,
		RetrievedAt: retrieved.Format(time.RFC3339),
		Attribution: attribution,
		Notice:      notice,
	}
}

// AppointmentBook books a slot for a person (§5.1): a simulation without
// --confirm and exactly one request with it.
//
// Before anything else the gestión is validated against the listing — an
// unknown pair gets the same not_found answer the rest of the row gives — and
// a gestión that only answers by phone refuses the booking with phone_only
// (P-11: those gestiones are not booked online, and pretending otherwise
// would send a request the source cannot honour).
func (a *App) AppointmentBook(ctx context.Context, q BookQuery) (BookResult, error) {
	if q.Time == "" {
		return BookResult{}, errs.New(errs.TypeUsage, "Indica la hora del hueco: alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM.")
	}
	if _, err := model.ParseClock(string(q.Time)); err != nil {
		return BookResult{}, errs.Newf(errs.TypeUsage, "La hora --time %q no es válida: usa el formato HH:MM.", q.Time)
	}
	profile, err := a.profileFor(q)
	if err != nil {
		return BookResult{}, err
	}
	person, err := personOf(profile, q.Type)
	if err != nil {
		return BookResult{}, err
	}
	areas, err := a.cita.Areas(ctx, cita.Query{Offline: q.Offline})
	if err != nil {
		return BookResult{}, err
	}
	if !hasArea(areas.Areas, q.Area) {
		return BookResult{}, unknownAreaError(q.Area, areas.Areas)
	}
	gestiones, err := a.cita.Gestiones(ctx, q.Area, cita.Query{Offline: q.Offline})
	if err != nil {
		return BookResult{}, err
	}
	g, ok := gestionOf(gestiones, q.Queue)
	if !ok {
		return BookResult{}, unknownQueueError(q.Area, q.Queue, gestiones.Gestiones)
	}
	if g.PhoneOnly {
		return BookResult{}, errs.Newf(errs.TypePhoneOnly,
			"La gestión %s-%s solo se pide por teléfono: no se reserva por aquí.", q.Area, q.Queue)
	}
	if g.NeedsReason && strings.TrimSpace(person.Reason) == "" {
		// The booking form demands a motive (motivo of /cola) and the profile
		// has none: a usage error before anything is sent, never a request
		// with a hole (review CITA-03, JD-B-009).
		return BookResult{}, errs.Newf(errs.TypeUsage,
			"La gestión %s-%s pide motivo para reservar (needs_reason) y el perfil %q no trae reason: añade reason al perfil antes de reservar.", q.Area, q.Queue, profile.Name)
	}
	res, err := a.cita.Booking(ctx, cita.BookingRequest{
		AreaID: q.Area, QueueID: q.Queue, Date: q.Date, Time: q.Time, Person: person,
	}, cita.ConfirmQuery{Confirm: q.Confirm, Offline: q.Offline})
	if err != nil {
		return BookResult{}, err
	}
	var office string
	for _, ar := range areas.Areas {
		if ar.ID == q.Area && ar.Office != nil {
			office = *ar.Office
			break
		}
	}
	out := BookResult{
		AreaID: q.Area, QueueID: q.Queue, ServiceName: g.Name, Office: office,
		Date: q.Date, Time: q.Time,
		ProfileName: q.Profile, Person: maskPerson(person), Sent: res.Sent,
	}
	// The answer always describes the cita: the one the source returned when
	// the booking was sent, and the one it would book when this is a
	// simulation — same fields, the document masked, the person out. So
	// "what it would send" is the row's own entity in every output (§5.1).
	citaValue := res.Cita
	if !res.Sent {
		citaValue = previewAppointment(q.Area, q.Queue, q.Date, q.Time, parallelMask(person.Document), a.now())
	}
	out.Cita = &citaValue
	var notice *string
	if !res.Sent {
		message := "Simulación: no se ha enviado nada. Repite el comando con --confirm cuando quieras reservar de verdad."
		notice = &message
	}
	out.Meta = citaMeta(retrievedOr(res.RetrievedAt, a.now()), notice).WithAge(a.now())
	return out, nil
}

// retrievedOr is the freshness instant of the answer, or the clock when the
// answer did not come from the source (a simulation).
func retrievedOr(at, now time.Time) time.Time {
	if at.IsZero() {
		return now
	}
	return at
}

// personOf validates the profile into the person a booking sends: the four
// fields the source needs for a cita. Anything missing is a usage error that
// says which field of the profile is absent, never a request with a hole.
// typeFlag is --document-type: when the person gave one, it wins over the
// kind the document's shape implies (review CITA-03, JD-B-002).
func personOf(p config.Profile, typeFlag string) (cita.Person, error) {
	kind, err := documentKindOf(p, typeFlag)
	if err != nil {
		return cita.Person{}, err
	}
	var problems []string
	if strings.TrimSpace(p.Document) == "" {
		problems = append(problems, "document")
	}
	if strings.TrimSpace(p.GivenName) == "" {
		problems = append(problems, "given_name")
	}
	if strings.TrimSpace(p.FamilyName) == "" {
		problems = append(problems, "family_name")
	}
	if len(problems) > 0 {
		return cita.Person{}, errs.Newf(errs.TypeUsage,
			"Al perfil %q le falta %s para reservar: es lo que la cita previa pide para darla.",
			p.Name, strings.Join(problems, ", "))
	}
	return cita.Person{
		Document:     p.Document,
		DocumentType: kind,
		GivenName:    p.GivenName,
		FamilyName:   p.FamilyName,
		SecondFamily: p.SecondFamilyName,
		Phone:        p.Phone,
		Email:        p.Email,
		Reason:       p.Reason,
	}, nil
}

// documentKindOf reads the document kind of a booking: typeFlag
// (--document-type) when the person gave one — it wins over anything the
// profile or the shape could say (review CITA-03, JD-B-002) — and otherwise
// the explicit document_type of the profile, and otherwise the kind the
// document's shape implies (a DNI ends in a letter, a NIE starts with X, Y
// or Z, a CIF starts with a letter and a passport is anything else). The
// inference is stated in the feature map.
func documentKindOf(p config.Profile, typeFlag string) (cita.DocumentType, error) {
	if strings.TrimSpace(typeFlag) != "" {
		kind, err := cita.ParseDocumentType(typeFlag)
		if err != nil {
			return "", errs.Newf(errs.TypeUsage, "El tipo de documento --document-type %q no vale: %v.", typeFlag, err)
		}
		return kind, nil
	}
	if strings.TrimSpace(p.DocumentType) != "" {
		kind, err := cita.ParseDocumentType(p.DocumentType)
		if err != nil {
			return "", errs.Newf(errs.TypeUsage, "El tipo de documento del perfil %q no vale: %v.", p.Name, err)
		}
		return kind, nil
	}
	doc := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(p.Document), "-", ""))
	doc = strings.ReplaceAll(doc, " ", "")
	if doc == "" {
		return "", errs.Newf(errs.TypeUsage,
			"Al perfil %q le falta document para reservar: el tipo de documento no se puede adivinar sin él.", p.Name)
	}
	first := doc[0]
	last := doc[len(doc)-1]
	switch {
	case first == 'X' || first == 'Y' || first == 'Z':
		return cita.DocumentNIE, nil
	case first >= '0' && first <= '9' && last >= 'A' && last <= 'Z':
		return cita.DocumentNIF, nil
	case first >= '0' && first <= '9':
		return cita.DocumentNIF, nil
	default:
		// A document that starts with a letter and is not a NIE has no
		// shape the source's vocabulary covers here: the person says which
		// kind it is instead of being guessed at.
		return "", errs.Newf(errs.TypeUsage,
			"El perfil %q no indica document_type y el documento no tiene la forma de un NIF ni de un NIE: añade document_type al perfil (NIF, NIE, PASAPORTE o CIF).", p.Name)
	}
}

// AppointmentShow consults a booked cita (§5.1). It is a read: the code and
// the document it needs are the ones the booking gave back, and the answer
// carries the cita with the document masked.
func (a *App) AppointmentShow(ctx context.Context, q ShowQuery) (ShowResult, error) {
	if strings.TrimSpace(q.Code) == "" {
		return ShowResult{}, errs.New(errs.TypeUsage, "Indica el código de la cita: alicante cita ver --code CODIGO --document DOCUMENTO.")
	}
	if strings.TrimSpace(q.Document) == "" {
		return ShowResult{}, errs.New(errs.TypeUsage, "Indica el documento con el que se reservó: alicante cita ver --code CODIGO --document DOCUMENTO.")
	}
	kind, err := documentKindOf(config.Profile{Document: q.Document, DocumentType: q.Type}, "")
	if err != nil {
		return ShowResult{}, err
	}
	res, err := a.cita.Show(ctx, cita.ConsultRequest{Code: q.Code, Document: q.Document, Type: kind}, cita.Query{Refresh: q.Refresh, Offline: q.Offline})
	if err != nil {
		return ShowResult{}, err
	}
	citaValue := res.Cita
	if citaValue.DocumentMasked == nil {
		masked := model.MaskDocument(q.Document)
		citaValue.DocumentMasked = &masked
	}
	return ShowResult{Cita: citaValue, Meta: citaMeta(res.RetrievedAt, nil).WithAge(a.now())}, nil
}

// AppointmentCancel cancels a booked cita (§5.1): a simulation without
// --confirm and exactly one request with it, never retried.
func (a *App) AppointmentCancel(ctx context.Context, q CancelQuery) (CancelResult, error) {
	if strings.TrimSpace(q.Code) == "" {
		return CancelResult{}, errs.New(errs.TypeUsage, "Indica el código de la cita: alicante cita anular --code CODIGO --document DOCUMENTO [--confirm].")
	}
	if strings.TrimSpace(q.Document) == "" {
		return CancelResult{}, errs.New(errs.TypeUsage, "Indica el documento con el que se reservó: alicante cita anular --code CODIGO --document DOCUMENTO [--confirm].")
	}
	kind, err := documentKindOf(config.Profile{Document: q.Document, DocumentType: q.Type}, "")
	if err != nil {
		return CancelResult{}, err
	}
	res, err := a.cita.Cancellation(ctx, cita.CancelRequest{Code: q.Code, Document: q.Document, Type: kind}, cita.ConfirmQuery{Confirm: q.Confirm, Offline: q.Offline})
	if err != nil {
		return CancelResult{}, err
	}
	out := CancelResult{
		Code: q.Code, DocumentMasked: model.MaskDocument(q.Document), Sent: res.Sent,
	}
	citaValue := res.Cita
	if !res.Sent {
		masked := model.MaskDocument(q.Document)
		citaValue = model.Appointment{
			Base: model.Base{
				ID:          "cita-" + strings.TrimSpace(q.Code),
				Source:      cita.SourceID,
				SourceURL:   cita.APIURL,
				RetrievedAt: a.now(),
			},
			Code:           strPtr(strings.TrimSpace(q.Code)),
			DocumentMasked: &masked,
		}
	}
	out.Cita = &citaValue
	var notice *string
	if !res.Sent {
		message := "Simulación: no se ha anulado nada. Repite el comando con --confirm cuando quieras anular de verdad."
		notice = &message
	}
	out.Meta = citaMeta(retrievedOr(res.RetrievedAt, a.now()), notice).WithAge(a.now())
	return out, nil
}

// parallelMask is the mask of a document as the preview of a booking shows
// it: the same rule the model applies to a document the source returned, so a
// simulation and a real answer never disagree about how a document looks.
func parallelMask(document string) string { return model.MaskDocument(document) }

// strPtr is a pointer to a string, for the optional fields of a preview.
func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// previewAppointment is the cita a simulation would book: the request in the
// shape of the source's answer, with the document masked and nothing else
// invented (P-04: status and office stay null because nobody said them).
func previewAppointment(area, queue string, date model.Date, clock model.Clock, documentMasked string, now time.Time) model.Appointment {
	return model.Appointment{
		Base: model.Base{
			ID:        "cita-" + area + "-" + queue + "-" + date.String(),
			Source:    cita.SourceID,
			SourceURL: cita.APIURL,
			// The clock of the app, never the wall clock, so the simulation
			// output is deterministic under the injected clock (review
			// CITA-03, JD-B-003).
			RetrievedAt: now,
		},
		AreaID:         strPtr(area),
		QueueID:        strPtr(queue),
		Date:           &date,
		Time:           &clock,
		DocumentMasked: strPtr(documentMasked),
	}
}

// ProfileSummary is the one-line description of the person of a booking, for
// the text output of the row. Every datum it carries is already masked.
func ProfileSummary(p MaskedPerson) string {
	name := strings.TrimSpace(strings.Join([]string{p.GivenName, p.FamilyName, p.SecondFamily}, " "))
	if name == "" {
		name = "-"
	}
	return fmt.Sprintf("%s · %s %s · %s · %s", name, p.DocumentType, p.Document, p.Phone, p.Email)
}
