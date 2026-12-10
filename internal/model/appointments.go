package model

import "strings"

// AppointmentService is a gestión with online booking of the citaprevia
// system (ARRANQUE §4, SRC-CITA, corrected by SPIKE-01). The source has no
// compound ÁREA-GESTIÓN code: a gestión is the pair (area_id, queue_id), and
// the queue id is local to its area, so the two fields always travel
// together. The fields the área record may omit (office, phone, email) and
// the description, which may be empty, are pointers so absent stays explicit
// null (P-04).
type AppointmentService struct {
	Base
	AreaID      string  `json:"area_id"`
	QueueID     string  `json:"queue_id"`
	Area        string  `json:"area"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Office      *string `json:"office"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	PhoneOnly   bool    `json:"phone_only"`
	DaysAhead   *int    `json:"days_ahead"`
	NeedsReason bool    `json:"needs_reason"`
}

func (AppointmentService) isEntity() {}

// AppointmentSlot is a free slot a person can book (ARRANQUE §4, SRC-CITA).
// It references the same (area_id, queue_id) pair as its gestión; there is
// no compound service code in the source (SPIKE-01), and no office either:
// the endpoint gives only the time, so office stays explicit null (P-04).
type AppointmentSlot struct {
	Base
	AreaID  string  `json:"area_id"`
	QueueID string  `json:"queue_id"`
	Date    Date    `json:"date"`
	Time    Clock   `json:"time"`
	Office  *string `json:"office"`
}

func (AppointmentSlot) isEntity() {}

// AppointmentDay is a day of one gestión that answers at least one free
// slot (CITA-02). The source has no days endpoint (SPIKE-01 §3): alicante-cli
// learns the days with hueco by walking the gestión's own booking horizon
// one day at a time, and each walked day with hours becomes this entity.
// FreeCount is the number of free hours the day answered, so a person can
// see which day is emptiest without asking every day again.
type AppointmentDay struct {
	Base
	AreaID    string `json:"area_id"`
	QueueID   string `json:"queue_id"`
	Date      Date   `json:"date"`
	FreeCount int    `json:"free_count"`
}

func (AppointmentDay) isEntity() {}

// Appointment is a booked appointment (ARRANQUE §4, SRC-CITA, corrected by
// CITA-03). The source has no compound ÁREA-GESTIÓN code (SPIKE-01 §4): a
// cita is identified by the pair (area_id, queue_id) of its gestión plus the
// cita's own code (codCita of the consulta mapping, verbatim in
// testdata/cita/chunk-QQCODXCQ.js). Every field of the answer is optional:
// the responses of crear, consultar and cancelar are unobserved (they demand
// writing, which CITA-03 never does), so the parser keeps what the body
// gives and leaves the rest explicit null (P-04).
//
// The document the person identified with is never returned in full: the
// mask of model.MaskDocument (*** + the last four characters + *) is applied
// before the answer leaves the parse layer, and the schema under
// schemas/appointment.json enforces that shape. The exact mask shape is not
// frozen yet: TODO(MODEL-01), confirm it against an anonymised citaprevia
// capture before freezing the pattern (it accepts four alphanumerics between
// the asterisks: DNI and NIE end in a letter).
type Appointment struct {
	Base
	AreaID         *string `json:"area_id"`
	QueueID        *string `json:"queue_id"`
	Code           *string `json:"code"`
	Date           *Date   `json:"date"`
	Time           *Clock  `json:"time"`
	Office         *string `json:"office"`
	Status         *string `json:"status"`
	DocumentMasked *string `json:"document_masked"`
}

func (Appointment) isEntity() {}

// MaskDocument masks an identification document the way ARRANQUE §4 drafts
// it: the last four ALPHANUMERIC characters stay readable between asterisks
// (***678Z*), so a person recognizes their own document and no full one ever
// reaches an output. Alphanumerics are filtered first (blanks, dashes and any
// other separator never enter the mask, so the shape the appointment schema
// freezes — *** plus exactly four alphanumerics plus * — always holds:
// review CITA-03, JD-B-010). A document with fewer than four alphanumeric
// characters keeps what it has between the asterisks: a shorter mask still
// says "masked", and the schema pattern describes real documents (DNI, NIE,
// CIF and passport always carry at least four). Callers apply it before a
// document is echoed anywhere — the cita parser and the write previews of
// CITA-03.
func MaskDocument(document string) string {
	var alnum []rune
	for _, r := range strings.TrimSpace(document) {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		if isLower || isUpper || isDigit {
			alnum = append(alnum, r)
		}
	}
	keep := 4
	if len(alnum) < keep {
		keep = len(alnum)
	}
	return "***" + string(alnum[len(alnum)-keep:]) + "*"
}
