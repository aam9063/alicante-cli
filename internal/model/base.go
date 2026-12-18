package model

import (
	"fmt"
	"time"
)

// Base holds the fields every normalized object carries (ARRANQUE §4): a
// stable id, the source identifier it came from, its URL and the moment the
// data was retrieved. Entity structs embed it, so these four keys are always
// present in their JSON output.
type Base struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	SourceURL   string    `json:"source_url"`
	RetrievedAt time.Time `json:"retrieved_at"`
}

// Validate rejects a Base missing any of the four fields every normalized
// object carries (ARRANQUE §4): a stable id, the source identifier, its URL
// and the moment the data was retrieved. A zero retrieved_at means the field
// was never set, so it is rejected instead of leaking a zero instant into the
// JSON output (P-04).
func (b Base) Validate() error {
	if b.ID == "" {
		return fmt.Errorf("model: entity without id")
	}
	if b.Source == "" {
		return fmt.Errorf("model: entity without source")
	}
	if b.SourceURL == "" {
		return fmt.Errorf("model: entity without source_url")
	}
	if b.RetrievedAt.IsZero() {
		return fmt.Errorf("model: entity without retrieved_at")
	}
	return nil
}

// Entity is any normalized object of ARRANQUE §4 that can travel inside the
// response envelope of §6.1. The interface is sealed by isEntity, which only
// the entity structs of this package implement: that keeps the envelope
// statically typed, so no type escape reaches the JSON output (P-04, AGENTS
// §5.1). The envelope itself, its Meta and the handoff object are owned by
// internal/output; this package only carries the data that goes inside them.
type Entity interface {
	// Validate rejects an entity whose base fields (ARRANQUE §4) are not
	// complete, so the base contract holds in code and not only by
	// convention. Every entity embeds Base, which implements it.
	Validate() error

	isEntity()
}
