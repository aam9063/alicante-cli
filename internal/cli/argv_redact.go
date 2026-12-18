package cli

import "strings"

// This file implements the redaction of the startup debug line (DEUDA-01,
// JD-A-001): with ALICANTE_DEBUG on, Main repeats the argv on stderr, and a
// secret flag value — the MCP bearer token of `mcp --http --token …` — must
// never reach the captured log. The line keeps its usefulness for every
// argument that carries no secret.

// secretFlagMarkers are the fragments that mark a flag name as
// secret-bearing: the exact flag of the CLI today (--token) and, defensively,
// any long flag whose name carries one of these fragments.
var secretFlagMarkers = []string{"token", "secret", "password", "passwd", "apikey", "credential"}

// redactArgv returns a copy of argv with the value of every secret-bearing
// flag masked as `***`: both the separated form (`--token SECRET`) and the
// inline one (`--token=SECRET`). A separated value is the next argument,
// exactly what the flag parser consumes, so the masking follows the parse
// even when the value looks like another flag. Every other argument travels
// untouched, and the output never reuses the input slice.
func redactArgv(args []string) []string {
	out := make([]string, len(args))
	maskNext := false
	for i, a := range args {
		if maskNext {
			out[i] = "***"
			maskNext = false
			continue
		}
		out[i] = a
		name, value, inline, ok := flagOf(a)
		if !ok || !secretFlag(name) {
			continue
		}
		if inline {
			out[i] = a[:len(a)-len(value)] + "***"
			continue
		}
		// Separated form: the value is the next argument, if one follows.
		maskNext = i+1 < len(args)
	}
	return out
}

// flagOf splits a long-flag argument into its name and, when it carries one,
// its inline value: `--token=x` → `token`, `x`, true; `--token` → `token`,
// “, false. Short flags and the `--` end-of-flags marker are not flags of
// this shape and report false.
func flagOf(a string) (name, value string, inline, ok bool) {
	if !strings.HasPrefix(a, "--") || len(a) <= 2 {
		return "", "", false, false
	}
	body := a[2:]
	if i := strings.IndexByte(body, '='); i >= 0 {
		return body[:i], body[i+1:], true, body[:i] != ""
	}
	return body, "", false, body != ""
}

// secretFlag reports whether a flag name carries a secret, case-insensitively
// and ignoring word separators, so `--api-key` and `--API_TOKEN` match.
func secretFlag(name string) bool {
	normalized := strings.ToLower(name)
	normalized = strings.Map(func(r rune) rune {
		if r == '-' || r == '_' {
			return -1
		}
		return r
	}, normalized)
	for _, marker := range secretFlagMarkers {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}
