package model

// AppointmentService is a bookable service of the citaprevia system
// (ARRANQUE §4, SRC-CITA). Code follows the ÁREA-GESTIÓN form of the source.
type AppointmentService struct {
	Base
	Code        string  `json:"code"` // ÁREA-GESTIÓN
	Area        string  `json:"area"`
	Name        string  `json:"name"`
	Office      *string `json:"office"`
	PhoneOnly   bool    `json:"phone_only"`
	DaysAhead   *int    `json:"days_ahead"`
	NeedsReason bool    `json:"needs_reason"`
}

func (AppointmentService) isEntity() {}

// AppointmentSlot is a free slot a person can book (ARRANQUE §4, SRC-CITA).
type AppointmentSlot struct {
	Base
	ServiceCode string  `json:"service_code"`
	Date        Date    `json:"date"`
	Time        Clock   `json:"time"`
	QueueID     *string `json:"queue_id"`
	Office      string  `json:"office"`
}

func (AppointmentSlot) isEntity() {}

// Appointment is a booked appointment (ARRANQUE §4, SRC-CITA). The document
// the person identified with is never returned in full: it arrives masked,
// and the schema under schemas/appointment.json enforces that mask. This is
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
