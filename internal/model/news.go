package model

import "time"

// NewsItem is one municipal news entry of the portal listing (ARRANQUE §4,
// SRC-NEWS). The summary and the published date stay nullable: the listing
// gives what it gives, and nothing is guessed in (P-04).
type NewsItem struct {
	Base
	Title       string     `json:"title"`
	Summary     *string    `json:"summary"`
	PublishedAt *time.Time `json:"published_at"`
	URL         string     `json:"url"`
}

func (NewsItem) isEntity() {}

// Event is one entry of the municipal agenda (ARRANQUE §4, SRC-NEWS).
// StartsAt and EndsAt are the ISO-8601 instants the page publishes in the
// content attribute of its date range; StartTime and EndTime are the free
// text hours the page writes (« - 10:00 h»), kept as published (P-04). A
// long-running event carries both; a single-day event may carry only
// StartsAt.
type Event struct {
	Base
	Title       string     `json:"title"`
	Category    *string    `json:"category"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	StartTime   *string    `json:"start_time"`
	EndTime     *string    `json:"end_time"`
	Description *string    `json:"description"`
	URL         string     `json:"url"`
}

func (Event) isEntity() {}
