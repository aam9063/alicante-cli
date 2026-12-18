package model

// Facility is a municipal public facility with its opening hours (ARRANQUE
// §4, SRC-EQUIP). Kind follows the source directory vocabulary: biblioteca,
// centro_social, mercado, oficina, deportivo, museo...
type Facility struct {
	Base
	Kind       *string  `json:"kind"`
	Name       string   `json:"name"`
	Address    *string  `json:"address"`
	Phone      *string  `json:"phone"`
	Hours      []string `json:"hours"`
	Exceptions []string `json:"exceptions"`
	MapURL     *string  `json:"map_url"`
}

func (Facility) isEntity() {}

// The wave-6 entities below (mobility, air, beaches) are named by ARRANQUE
// §4 but left open "se define tras SPIKE-07". Until that spike fixes their
// real shape they carry only the fields every object has (§4): id, source,
// source_url and retrieved_at. No field is invented (P-04, L5).

// Stop is a public transport stop (ARRANQUE §4, SRC-MOV). Completed in wave
// 6, after SPIKE-07.
type Stop struct {
	Base
}

func (Stop) isEntity() {}

// Arrival is a bus passing by a stop (ARRANQUE §4, SRC-MOV). Completed in
// wave 6, after SPIKE-07.
type Arrival struct {
	Base
}

func (Arrival) isEntity() {}

// Parking is a municipal concession parking (ARRANQUE §4, SRC-MOV).
// Completed in wave 6, after SPIKE-07.
type Parking struct {
	Base
}

func (Parking) isEntity() {}

// AirReading is an air quality measurement (ARRANQUE §4, SRC-AIRE-M).
// Completed in wave 6, after SPIKE-07.
type AirReading struct {
	Base
}

func (AirReading) isEntity() {}

// Beach is a municipal beach and its daily state (ARRANQUE §4, SRC-PLAYAS).
// Completed in wave 6, after SPIKE-07.
type Beach struct {
	Base
}

func (Beach) isEntity() {}
