package model

import "time"

// PharmacyDuty is a night or holiday guard service of a pharmacy (ARRANQUE
// §4). The duty may cross midnight: To earlier than From means the service
// ends the following day. Source and retrieved_at are the common Base fields.
type PharmacyDuty struct {
	Base
	Date    Date     `json:"date"`
	From    Clock    `json:"from"`
	To      Clock    `json:"to"`
	Zone    string   `json:"zone"`
	Name    string   `json:"name"`
	Address *string  `json:"address"`
	Phone   *string  `json:"phone"`
	Lat     *float64 `json:"lat"`
	Lon     *float64 `json:"lon"`
}

func (PharmacyDuty) isEntity() {}

// EcoShift is the shift of an ecopunto (ARRANQUE §4, SRC-ECO).
type EcoShift string

// The shifts of an ecopunto.
const (
	ShiftMorning   EcoShift = "morning"
	ShiftAfternoon EcoShift = "afternoon"
)

// EcoPoint is a mobile ecopunto shift: every day in a different place
// (ARRANQUE §4, SRC-ECO).
type EcoPoint struct {
	Base
	Date     Date     `json:"date"`
	Shift    EcoShift `json:"shift"`
	Location string   `json:"location"`
	District *string  `json:"district"`
	Accepted []string `json:"accepted"`
}

func (EcoPoint) isEntity() {}

// WaterOutage is a cut in the water supply announced by the concessionaire
// (ARRANQUE §4). It is handed off, never requested directly (P-03).
type WaterOutage struct {
	Base
	Streets []string   `json:"streets"`
	From    *time.Time `json:"from"`
	To      *time.Time `json:"to"`
	Reason  *string    `json:"reason"`
	URL     *string    `json:"url"`
}

func (WaterOutage) isEntity() {}
