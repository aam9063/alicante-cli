package output

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// This file implements the debug log of AGENTS.md §2 (DEUDA-01 S1):
// `ALICANTE_DEBUG=1` turns on diagnostic lines, and they go to stderr only,
// never to stdout (§5.1: stdout carries the result alone). With the variable
// unset — or with any other value — nothing is written: the stdout of a run
// is byte for byte the one of today and stderr carries exactly what it
// carried. The values that count as enabled are `1` and `true`
// (case-insensitive); anything else is off, so `ALICANTE_DEBUG=0` and
// `ALICANTE_DEBUG=false` do not switch anything on.

// debugEnvVar is the environment variable of AGENTS.md §2.
const debugEnvVar = "ALICANTE_DEBUG"

// debugPrefix names every debug line, so a person can tell the debug stream
// apart from the ordinary diagnostics of Warnf with one glance.
const debugPrefix = "debug: "

// DebugEnabled reports whether the debug log is on: the environment variable
// is read at call time, so a test (or a shell) can turn it on and off without
// rebuilding anything.
func DebugEnabled() bool {
	switch v := os.Getenv(debugEnvVar); strings.ToLower(v) {
	case "1", "true":
		return true
	default:
		return false
	}
}

// Debugf writes one debug line to the process stderr when ALICANTE_DEBUG is
// on, and writes nothing at all when it is off — not even a newline (S1:
// with the variable unset the stderr of today stays byte for byte). The
// format follows Warnf: a missing trailing newline is added. Callers must
// keep personal data and secrets out of the arguments (P-07): URLs travel
// through httpx's redacted form, never raw.
func Debugf(format string, args ...any) {
	DebugfTo(os.Stderr, format, args...)
}

// DebugfTo is Debugf with an explicit writer, for a caller that owns its
// stderr stream (Main receives the two streams of the process, and its
// diagnostics must land in the same stream its other warnings use).
func DebugfTo(w io.Writer, format string, args ...any) {
	if !DebugEnabled() {
		return
	}
	if !strings.HasSuffix(format, "\n") {
		format += "\n"
	}
	_, _ = fmt.Fprintf(w, debugPrefix+format, args...)
}
