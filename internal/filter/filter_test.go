package filter

import "testing"

// TestFoldDropsCaseAccentsAndValencianDiacritics pins the pliegue of
// ARRANQUE §5.4 (UX-03 S3): a plain query folds to the same token as the
// accented Spanish and the Valencian spellings, so `inhabil` finds
// `inhabiles` and `inhàbils` alike.
func TestFoldDropsCaseAccentsAndValencianDiacritics(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"Inhábiles", "inhabiles"},
		{"inhàbils", "inhabils"},
		{"INHABIL", "inhabil"},
		{"Cita Previa", "cita previa"},
		{"citación", "citacion"},
		{"año", "ano"},
		{"ç", "c"},
		{"ordenanza", "ordenanza"},
	} {
		if got := Fold(tc.in); got != tc.want {
			t.Errorf("Fold(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestMatchEveryTokenMustBeFound pins the AND of the query: every token has
// to appear somewhere in the searchable texts of one entry, whatever the
// order and the field the tokens land in. A token must start a word: a prefix
// is what a person typing expects, and «cita» must not drag in «Licitaciones»
// from the middle of a word (so «ali cante» no longer matches «alicante»).
func TestMatchEveryTokenMustBeFound(t *testing.T) {
	entry := []string{"inhabiles", "holidays", "Días inhábiles en Alicante"}
	for _, query := range []string{"inhabil", "INHABIL", "inhabíl", "inhabil inhàbil", "alicante"} {
		if !Match(query, entry...) {
			t.Errorf("Match(%q) = false, want true (folding and per-token AND)", query)
		}
	}
	for _, query := range []string{"tramitar", "citacion cita", "holidays incompleta"} {
		if Match(query, entry...) {
			t.Errorf("Match(%q) = true, want false", query)
		}
	}
}

// TestMatchEmptyQueryMatchesNothing: an empty query is not a match-all; the
// caller answers a missing text before calling.
func TestMatchEmptyQueryMatchesNothing(t *testing.T) {
	if Match("", "inhabiles") {
		t.Error("an empty query matched; it must match nothing")
	}
	if Match("   ", "inhabiles") {
		t.Error("a blank query matched; it must match nothing")
	}
}

// TestMatchRequiresAWordStart pins the rule that a token must start a word: a
// prefix is what a person typing expects, and a match in the middle of a word
// would drag «Licitaciones» into a search for «cita». These cases fail if the
// rule ever loosens back to plain substring matching.
func TestMatchRequiresAWordStart(t *testing.T) {
	if !Match("terra", "las terrazas") {
		t.Error("a prefix of a word must match")
	}
	if Match("habil", "Días inhábiles") {
		t.Error("a token in the middle of a word must not match")
	}
	if Match("cita", "Licitaciones de contratos") {
		t.Error("«cita» must not match the middle of «Licitaciones»")
	}
	if !Match("cita", "Cita previa: huecos") {
		t.Error("a token that starts a word must match")
	}
}
