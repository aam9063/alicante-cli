// Package output renders the result envelopes of alicante-cli: the success
// envelope of ARRANQUE §6.1, the JSONL variant, and the diagnostics stream.
// By contract the result goes to stdout and diagnostics go to stderr; every
// render function takes an explicit writer so tests can capture both streams.
//
// The package is a leaf: it knows no sources, no store and no clock. Freshness
// is computed from an explicit now, never from time.Now inside the package.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// SchemaVersion is the version stamped on every response envelope (P-09).
const SchemaVersion = "1"

// Meta carries the provenance and freshness of a response (ARRANQUE §6.1,
// P-04 and P-08). Fields that the source does not provide stay null.
type Meta struct {
	Source      string  `json:"source"`
	SourceURL   string  `json:"source_url"`
	RetrievedAt string  `json:"retrieved_at"`
	PublishedAt *string `json:"published_at"`
	AgeSeconds  *int64  `json:"age_seconds"`
	// Stale is owned by the app layer: it applies each source's TTL when it
	// builds the Meta. WithAge only computes AgeSeconds and must not touch
	// Stale, so freshness cannot be made to lie by combining both.
	Stale       bool    `json:"stale"`
	License     *string `json:"license"`
	Attribution string  `json:"attribution"`
	Notice      *string `json:"notice"`
}

// WithAge returns a copy of m with AgeSeconds computed from retrievedAt and
// now. When retrievedAt cannot be parsed, AgeSeconds is nil (unknown). A
// negative age, which would mean clock skew, clamps to zero.
func (m Meta) WithAge(now time.Time) Meta {
	ts, err := time.Parse(time.RFC3339, m.RetrievedAt)
	if err != nil {
		m.AgeSeconds = nil
		return m
	}
	age := now.Sub(ts)
	if age < 0 {
		age = 0
	}
	seconds := int64(age / time.Second)
	m.AgeSeconds = &seconds
	return m
}

// Envelope is the success response of ARRANQUE §6.1. Data holds one
// pre-encoded JSON value per item, so the package stays independent of
// internal/model (which is written in another worktree).
type Envelope struct {
	SchemaVersion string            `json:"schema_version"`
	Data          []json.RawMessage `json:"data"`
	Meta          Meta              `json:"meta"`
}

func newEncoder(w io.Writer, indent string) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if indent != "" {
		enc.SetIndent("", indent)
	}
	return enc
}

// JSON renders env as a single JSON value with a trailing newline. The
// schema_version is always forced to SchemaVersion and a nil data list renders
// as an empty array, so the shape never depends on the caller. Each data item
// is compacted into a fresh copy, so the caller's slice and its backing
// array are never mutated.
func JSON(w io.Writer, env Envelope) error {
	env.SchemaVersion = SchemaVersion
	if env.Data == nil {
		env.Data = []json.RawMessage{}
	}
	items := make([]json.RawMessage, len(env.Data))
	for i, item := range env.Data {
		var compact bytes.Buffer
		if err := json.Compact(&compact, item); err != nil {
			return fmt.Errorf("output: data item %d is not valid JSON: %w", i, err)
		}
		items[i] = compact.Bytes()
	}
	env.Data = items
	var buf bytes.Buffer
	if err := newEncoder(&buf, "  ").Encode(env); err != nil {
		return fmt.Errorf("output: encoding envelope: %w", err)
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// JSONL renders one complete envelope per line (owner decision, CORE-01):
// {"schema_version":"1","data":[<one item>],"meta":{...}}. Every line explains
// itself, so an agent that starts reading mid-stream still sees source,
// retrieved_at, age_seconds and stale (P-08); the repetition of meta per line
// is deliberate. The shape of ARRANQUE §6.1 is kept: data stays an array of
// one element, so schemas/envelope.json keeps validating each line. The meta
// block — including the age, computed once by the caller with WithAge — is
// taken from the single Meta of the batch, so lines of the same batch never
// disagree. Each data item is compacted into a fresh copy, so the caller's
// slice and its backing array are never mutated. An envelope without data
// writes nothing; the caller still exits 0.
func JSONL(w io.Writer, env Envelope) error {
	line := Envelope{SchemaVersion: SchemaVersion, Meta: env.Meta}
	for i, item := range env.Data {
		var compact bytes.Buffer
		if err := json.Compact(&compact, item); err != nil {
			return fmt.Errorf("output: data item %d is not valid JSON: %w", i, err)
		}
		line.Data = []json.RawMessage{compact.Bytes()}
		var buf bytes.Buffer
		if err := newEncoder(&buf, "").Encode(line); err != nil {
			return fmt.Errorf("output: encoding JSONL line: %w", err)
		}
		if _, err := w.Write(buf.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

// Warnf writes one diagnostic line to w, which is stderr in production.
// Diagnostics never go to stdout (S9).
func Warnf(w io.Writer, format string, args ...any) error {
	if !strings.HasSuffix(format, "\n") {
		format += "\n"
	}
	_, err := fmt.Fprintf(w, format, args...)
	return err
}

// Diagf writes one diagnostic line to the process stderr.
func Diagf(format string, args ...any) error {
	return Warnf(os.Stderr, format, args...)
}
