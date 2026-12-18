package output

// Handoff is the object of ARRANQUE §6.4: what a person must do themselves
// when the action needs identification or signing that this program never
// performs (P-10).
type Handoff struct {
	Required     bool          `json:"required"`
	Level        string        `json:"level"`
	Methods      []string      `json:"methods"`
	URL          string        `json:"url"`
	Alternatives []Alternative `json:"alternatives"`
	Instructions string        `json:"instructions"`
	ClaveStatus  ClaveStatus   `json:"clave_status"`
	CheckedAt    *string       `json:"checked_at"`
}

// Alternative is one other way to complete the identification or action.
type Alternative struct {
	Method string `json:"method"`
	URL    string `json:"url"`
}

// Level values for Handoff, following the example of ARRANQUE §6.4.
const (
	LevelHigh   = "high"
	LevelMedium = "medium"
	LevelLow    = "low"
)

// Handoff method names used across the catalog and the sede.
const (
	MethodClave       = "clave"
	MethodCertificate = "certificate"
)

// ClaveStatus is the observed state of Cl@ve at CheckedAt.
type ClaveStatus string

// Clave states reported by doctor and by the handoff object.
const (
	ClaveOK       ClaveStatus = "ok"
	ClaveDegraded ClaveStatus = "degraded"
	ClaveDown     ClaveStatus = "down"
	ClaveUnknown  ClaveStatus = "unknown"
)

// IsValidLevel reports whether s is one of the three documented levels.
func IsValidLevel(s string) bool {
	switch s {
	case LevelHigh, LevelMedium, LevelLow:
		return true
	default:
		return false
	}
}

// IsValidClaveStatus reports whether s is one of the four documented states.
func IsValidClaveStatus(s ClaveStatus) bool {
	switch s {
	case ClaveOK, ClaveDegraded, ClaveDown, ClaveUnknown:
		return true
	default:
		return false
	}
}

// NewHandoff builds the handoff of an action the program cannot do on behalf
// of the person. It is the only way to build one: it closes the two enums of
// §6.4, so an unrecognised ClaveStatus becomes ClaveUnknown and an
// unrecognised level becomes LevelHigh. Methods and alternatives are never
// null in JSON: when nil they become empty arrays, so the shape stays stable.
func NewHandoff(url, instructions string, methods []string, level string, status ClaveStatus) Handoff {
	if !IsValidLevel(level) {
		level = LevelHigh
	}
	if !IsValidClaveStatus(status) {
		status = ClaveUnknown
	}
	if methods == nil {
		methods = []string{}
	}
	return Handoff{
		Required:     true,
		Level:        level,
		Methods:      methods,
		URL:          url,
		Alternatives: []Alternative{},
		Instructions: instructions,
		ClaveStatus:  status,
	}
}
