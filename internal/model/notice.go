package model

import "time"

// NoticeCategory is the class of an edict (ARRANQUE §4, SRC-EDICTOS).
type NoticeCategory string

// The edict categories of the tablon de anuncios.
const (
	CategoryMunicipal NoticeCategory = "municipal"
	CategoryOtherBody NoticeCategory = "other_body"
)

// Notice is an edict of the tablon de anuncios (ARRANQUE §4, SRC-EDICTOS).
// The expediente is extracted only when it comes in the title; the original
// title is always kept in RawTitle (P-04).
type Notice struct {
	Base
	Title       string         `json:"title"`
	Category    NoticeCategory `json:"category"`
	PublishedAt *time.Time     `json:"published_at"`
	URL         string         `json:"url"`
	Expediente  *string        `json:"expediente"`
	RawTitle    string         `json:"raw_title"`
}

func (Notice) isEntity() {}
