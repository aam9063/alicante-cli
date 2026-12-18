package model

import "time"

// SportsFamily is the family of a sports activity (ARRANQUE §4,
// SRC-DEP-WEB).
type SportsFamily string

// The families of a sports activity.
const (
	FamilyAcuatica  SportsFamily = "acuatica"
	FamilySala      SportsFamily = "sala"
	FamilyAireLibre SportsFamily = "aire_libre"
	FamilyAdaptada  SportsFamily = "adaptada"
	FamilyMayores   SportsFamily = "mayores"
)

// SportsEnrolment is how a person enters an activity (ARRANQUE §4).
type SportsEnrolment string

// The enrolment forms of a sports activity.
const (
	EnrolmentSorteo  SportsEnrolment = "sorteo"
	EnrolmentDirecta SportsEnrolment = "directa"
)

// SportsActivity is a course or activity of the municipal sports program
// (ARRANQUE §4, SRC-DEP-WEB). Price carries the ordinance that sets it.
type SportsActivity struct {
	Base
	Season         *string          `json:"season"`
	Name           string           `json:"name"`
	Family         *SportsFamily    `json:"family"`
	MinAge         *int             `json:"min_age"`
	MaxAge         *int             `json:"max_age"`
	Level          *string          `json:"level"`
	Facility       *string          `json:"facility"`
	Days           []string         `json:"days"`
	Time           *string          `json:"time"`
	Price          *float64         `json:"price"`
	PriceOrdinance *string          `json:"price_ordinance"`
	BonusNote      *string          `json:"bonus_note"`
	Enrolment      *SportsEnrolment `json:"enrolment"`
}

func (SportsActivity) isEntity() {}

// SportsWindowKind is what a sports window opens for (ARRANQUE §4).
type SportsWindowKind string

// The kinds of sports window.
const (
	WindowPreinscripcion   SportsWindowKind = "preinscripcion"
	WindowSorteo           SportsWindowKind = "sorteo"
	WindowMatricula        SportsWindowKind = "matricula"
	WindowRenovacion       SportsWindowKind = "renovacion"
	WindowReservaTemporada SportsWindowKind = "reserva_temporada"
	WindowInscripcionEsc   SportsWindowKind = "inscripcion_escolar"
	WindowSubvencion       SportsWindowKind = "subvencion"
)

// SportsAudience is who a sports window addresses (ARRANQUE §4). The Deporte
// Escolar never stores or shows athlete names (AGENTS §5.1).
type SportsAudience string

// The audiences of a sports window.
const (
	AudiencePersonas  SportsAudience = "personas"
	AudienceMenores   SportsAudience = "menores"
	AudienceEntidades SportsAudience = "entidades"
)

// SportsWindow is an enrolment, draw, booking or grant period of the sports
// program (ARRANQUE §4, SRC-DEP-WEB, SRC-DEP-ESC, SRC-DEP-ENT). The
// source_url of §4 is the common Base field.
type SportsWindow struct {
	Base
	Kind        SportsWindowKind `json:"kind"`
	Audience    *SportsAudience  `json:"audience"`
	From        *time.Time       `json:"from"`
	To          *time.Time       `json:"to"`
	OpensAtTime *Clock           `json:"opens_at_time"`
}

func (SportsWindow) isEntity() {}

// TrackSchedulePeriod is which schedule applies to a facility day (ARRANQUE
// §4, SRC-DEP-PISTA).
type TrackSchedulePeriod string

// The schedule periods of a sports facility.
const (
	PeriodGeneral  TrackSchedulePeriod = "general"
	PeriodVerano   TrackSchedulePeriod = "verano"
	PeriodFestivo  TrackSchedulePeriod = "festivo"
	PeriodEspecial TrackSchedulePeriod = "especial"
)

// TrackAccess is how a person can enter a facility (ARRANQUE §4).
type TrackAccess string

// The access modes of a sports facility.
const (
	TrackAccessFederado TrackAccess = "federado"
	TrackAccessEntidad  TrackAccess = "entidad"
	TrackAccessEntrada  TrackAccess = "entrada"
	TrackAccessAbono    TrackAccess = "abono"
)

// TrackClosure is a closure of a sports facility: competitions, works or
// notices, always with its date and its source (ARRANQUE §4).
type TrackClosure struct {
	Date      *Date  `json:"date"`
	Reason    string `json:"reason"`
	SourceURL string `json:"source_url"`
}

// TrackStatus is the state of an athletics track or similar facility on a
// day (ARRANQUE §4, SRC-DEP-PISTA). OpenNow is null when the source does not
// tell.
type TrackStatus struct {
	Base
	Date            Date                 `json:"date"`
	OpenNow         *bool                `json:"open_now"`
	HoursToday      []string             `json:"hours_today"`
	SchedulePeriod  *TrackSchedulePeriod `json:"schedule_period"`
	Closures        []TrackClosure       `json:"closures"`
	ProtocolVersion *Date                `json:"protocol_version"`
	Access          []TrackAccess        `json:"access"`
	SourceURLs      []string             `json:"source_urls"`
}

func (TrackStatus) isEntity() {}

// SportsFacilityKind is the kind of a municipal sports facility (ARRANQUE
// §4).
type SportsFacilityKind string

// The kinds of sports facility.
const (
	FKPiscina       SportsFacilityKind = "piscina"
	FKPabellon      SportsFacilityKind = "pabellon"
	FKPolideportivo SportsFacilityKind = "polideportivo"
	FKCampo         SportsFacilityKind = "campo"
	FKPistas        SportsFacilityKind = "pistas"
	FKEstadio       SportsFacilityKind = "estadio"
)

// SportsFacility is a municipal sports facility (ARRANQUE §4, SRC-DEP-WEB).
type SportsFacility struct {
	Base
	Name           string              `json:"name"`
	Kind           *SportsFacilityKind `json:"kind"`
	Address        *string             `json:"address"`
	Phone          *string             `json:"phone"`
	Hours          []string            `json:"hours"`
	BookableOnline *bool               `json:"bookable_online"`
	RulesURL       *string             `json:"rules_url"`
}

func (SportsFacility) isEntity() {}
