package model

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

// Appointment is a booked appointment (ARRANQUE §4, SRC-CITA). The document
// the person identified with is never returned in full: it arrives masked,
// and the schema under schemas/appointment.json enforces that mask.
//
// The type still carries code and service_code, the shape ARRANQUE §4
// drafted, although the source has no compound code (SPIKE-01): no command
// answers with this type yet, the retention is deliberate and pinned by
// the contract test (TestAppointmentOldShapeIsRetainedUntilCITA03), and
// correcting it to the real (area_id, queue_id) pair is CITA-03's. This is
// the single place that states the rule; TODO(MODEL-01): the exact mask shape
// must be confirmed against an anonymised citaprevia capture before the
// pattern is frozen, so for now it accepts four alphanumerics between the
// asterisks (DNI and NIE end in a letter).
type Appointment struct {
	Base
	Code           string  `json:"code"`
	ServiceCode    string  `json:"service_code"`
	Date           Date    `json:"date"`
	Time           Clock   `json:"time"`
	Office         string  `json:"office"`
	Status         string  `json:"status"`
	DocumentMasked *string `json:"document_masked"`
}

func (Appointment) isEntity() {}
