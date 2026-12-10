package model

import "time"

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

// Entity is any normalized object of ARRANQUE §4 that can travel inside the
// response envelope of §6.1. The interface is sealed by isEntity, which only
// the entity structs of this package implement: that keeps the envelope
// statically typed, so no type escape reaches the JSON output (P-04, AGENTS
// §5.1). The envelope itself, its Meta and the handoff object are owned by
// internal/output; this package only carries the data that goes inside them.
type Entity interface {
	isEntity()
}
