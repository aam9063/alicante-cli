package farmacias

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/model"
)

// postalCode is the shape of a Spanish postal code: five digits, the only
// zone vocabulary that goes to pc (SPIKE-12).
var postalCode = regexp.MustCompile(`^\d{5}$`)

// clockShape is the HH:MM form the API publishes from and until with
// (SPIKE-12); a clock that does not match it means the source changed.
var clockShape = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// The two group labels of a roster (SPIKE-12): open names the day the shift
// started relative to the queried day, state says whether the API computed
// the duty as running. Both vocabularies are closed: an unknown value stops
// the parse instead of being guessed into the model.
const (
	openToday     = "today"
	openYesterday = "yesterday"
	stateOpened   = "opened"
	stateClosed   = "closed"
)

// rawEnvelope mirrors the JSON the API answers. The pointers make the
// required structure explicit: a missing data object or a missing pharmacies
// list is a reshaped source, not an empty roster (T1, S8).
type rawEnvelope struct {
	Data *struct {
		QueryDatetime string         `json:"query_datetime"`
		Pharmacies    *[]rawPharmacy `json:"pharmacies"`
	} `json:"data"`
}

// rawPharmacy holds one record of the roster as the API publishes it
// (SPIKE-12). The fields the model does not carry (schedule, image,
// time_in_state, time_to_next_state, is_delegated, alternative_phone) are
// read only so an unknown shape stays decodable; they never reach the model.
type rawPharmacy struct {
	Code             string  `json:"code"`
	Name             string  `json:"name"`
	Location         string  `json:"location"`
	Address          string  `json:"address"`
	PC               string  `json:"pc"`
	Schedule         string  `json:"schedule"`
	From             string  `json:"from"`
	Until            string  `json:"until"`
	Phone            string  `json:"phone"`
	AlternativePhone string  `json:"alternative_phone"`
	Image            string  `json:"image"`
	Open             string  `json:"open"`
	State            string  `json:"state"`
	TimeInState      string  `json:"time_in_state"`
	TimeToNextState  *string `json:"time_to_next_state"`
	IsDelegated      bool    `json:"is_delegated"`
}

// rawLocation is one entry of the catalogue (SPIKE-12).
type rawLocation struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// parseDuties parses one roster body into the normalized model: every
// pharmacy of the capture, each with the day its own shift started (S3), the
// shift the source publishes (from and until with the same wall-clock time:
// 24 hours ending the next day), the zone asked, the telephone only when the
// API gives one, and no coordinates (the API has none, P-04). Anything the
// closed vocabulary or the required shape cannot read stops the parse with
// source_changed.
func parseDuties(body []byte, date model.Date, zone string, retrievedAt time.Time, sourceURL string) (Roster, error) {
	var envelope rawEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return Roster{}, changed(fmt.Sprintf("el turno de guardia no es un objeto con data.pharmacies: %v", err))
	}
	if envelope.Data == nil {
		return Roster{}, changed("el turno de guardia no lleva el sobre data")
	}
	if envelope.Data.Pharmacies == nil {
		return Roster{}, changed("el turno de guardia no lleva la lista pharmacies")
	}
	duties := make([]model.PharmacyDuty, 0, len(*envelope.Data.Pharmacies))
	for i, raw := range *envelope.Data.Pharmacies {
		duty, err := buildDuty(raw, date, zone, retrievedAt, sourceURL, i)
		if err != nil {
			return Roster{}, err
		}
		duties = append(duties, duty)
	}
	return Roster{QueryDatetime: envelope.Data.QueryDatetime, Duties: duties}, nil
}

// buildDuty normalizes one raw record. The day of the duty is the day its
// own shift started: open "today" is the queried day, open "yesterday" is
// the day before (the roster of d carries both groups, SPIKE-12).
func buildDuty(raw rawPharmacy, date model.Date, zone string, retrievedAt time.Time, sourceURL string, position int) (model.PharmacyDuty, error) {
	if strings.TrimSpace(raw.Code) == "" {
		return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %d del turno no lleva código", position))
	}
	name := strings.TrimSpace(raw.Name)
	if name == "" {
		return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %s del turno no lleva nombre", raw.Code))
	}
	if raw.From == "" || raw.Until == "" {
		return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %s del turno no lleva horario", raw.Code))
	}
	for _, clock := range []string{raw.From, raw.Until} {
		if !clockShape.MatchString(clock) {
			return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %s del turno lleva un horario ilegible: %q", raw.Code, clock))
		}
	}
	var day model.Date
	switch raw.Open {
	case openToday:
		day = date
	case openYesterday:
		prev := date.Time().AddDate(0, 0, -1)
		y, m, d := prev.Date()
		day = model.NewDate(y, m, d)
	default:
		return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %s del turno lleva un día de turno desconocido: %q", raw.Code, raw.Open))
	}
	switch raw.State {
	case stateOpened, stateClosed:
	default:
		return model.PharmacyDuty{}, changed(fmt.Sprintf("la farmacia %s del turno lleva un estado desconocido: %q", raw.Code, raw.State))
	}
	var phone *string
	if raw.Phone != "" {
		phone = &raw.Phone
	} else if raw.AlternativePhone != "" {
		phone = &raw.AlternativePhone
	}
	var address *string
	if raw.Address != "" {
		address = &raw.Address
	}
	return model.PharmacyDuty{
		Base: model.Base{
			ID:          fmt.Sprintf("farmacias-%s-%s", day.String(), raw.Code),
			Source:      SourceID,
			SourceURL:   sourceURL,
			RetrievedAt: retrievedAt,
		},
		Date:    day,
		From:    model.Clock(raw.From),
		To:      model.Clock(raw.Until),
		Zone:    zone,
		Name:    name,
		Address: address,
		Phone:   phone,
	}, nil
}

// parseLocations parses the catalogue of localities: a plain JSON array of
// objects with a name and a value. A reshape stops with source_changed.
func parseLocations(body []byte) ([]Location, error) {
	var raw []rawLocation
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, changed(fmt.Sprintf("el catálogo de localidades no es una lista de objetos: %v", err))
	}
	locations := make([]Location, 0, len(raw))
	for i, loc := range raw {
		if strings.TrimSpace(loc.Name) == "" || strings.TrimSpace(loc.Value) == "" {
			return nil, changed(fmt.Sprintf("la localidad %d del catálogo no lleva nombre o valor", i))
		}
		locations = append(locations, Location(loc))
	}
	return locations, nil
}
