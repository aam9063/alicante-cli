package depweb

import (
	"strings"
	"testing"
)

// TestParseAccount pins the sign-up facts the trámite sheet publishes
// (SPIKE-15 §8): the platform handoff, what it allows, the exclusion of
// entities, the ten in-person sign-up points and the documentation the
// page requires. Nothing here may name a person: the documentation lines
// name document types, never holders.
func TestParseAccount(t *testing.T) {
	acc, err := parseAccount(capture(t, "alta-usuario.html"))
	if err != nil {
		t.Fatalf("parseAccount: %v", err)
	}
	if acc.PlatformURL != "https://w2.alicante.es/ciudadano/" {
		t.Errorf("platform %q", acc.PlatformURL)
	}
	if len(acc.Allows) != 5 {
		t.Fatalf("the page allows 5 gestiones, parsed %d: %v", len(acc.Allows), acc.Allows)
	}
	if acc.Allows[0] != "Reservas de pistas de pádel." {
		t.Errorf("first permite %q", acc.Allows[0])
	}
	if !strings.Contains(acc.Allows[1], "Playa de San Juan") {
		t.Errorf("second permite %q", acc.Allows[1])
	}
	wantExclusion := "La aplicación no está habilitada para su utilización por parte de entidades deportivas."
	if acc.EntitiesExcluded != wantExclusion {
		t.Errorf("entities excluded %q, want %q", acc.EntitiesExcluded, wantExclusion)
	}
	if len(acc.Points) != 10 {
		t.Fatalf("the page publishes 10 sign-up points, parsed %d: %v", len(acc.Points), acc.Points)
	}
	if acc.Points[0] != `Estadio de Atletismo "Joaquín Villar"` {
		t.Errorf("first point %q", acc.Points[0])
	}
	if acc.Points[len(acc.Points)-1] != "Campo de Fútbol El Cabo" {
		t.Errorf("last point %q", acc.Points[len(acc.Points)-1])
	}
	if len(acc.Documentation) == 0 {
		t.Fatal("the page publishes the documentation to present")
	}
	joined := strings.Join(acc.Documentation, "\n")
	if !strings.Contains(joined, "DNI, NIE ó Pasaporte") {
		t.Errorf("documentation does not carry the adult documents: %q", joined)
	}
	if !strings.Contains(joined, "mayor de edad") || !strings.Contains(joined, "menor de edad") {
		t.Errorf("documentation does not carry the two age cases: %q", joined)
	}
	if !strings.Contains(joined, "acreditar la filiación") {
		t.Errorf("documentation does not carry the minor rule: %q", joined)
	}
	if !strings.Contains(acc.ClubsNote, "oficinas centrales") {
		t.Errorf("clubs note %q", acc.ClubsNote)
	}
}

// TestParseAccountNeverNamesAPerson pins the owner's rule (2026-12-15):
// the sign-up facts name document types and facilities, never a person,
// and never a credential, a PIN or a password.
func TestParseAccountNeverNamesAPerson(t *testing.T) {
	acc, err := parseAccount(capture(t, "alta-usuario.html"))
	if err != nil {
		t.Fatalf("parseAccount: %v", err)
	}
	all := []string{acc.EntitiesExcluded, acc.ClubsNote}
	all = append(all, acc.Allows...)
	all = append(all, acc.Points...)
	for _, s := range all {
		if strings.Contains(s, "[[") {
			t.Errorf("an account fact carries a scrub token: %q", s)
		}
		if strings.Contains(strings.ToLower(s), "contraseña") || strings.Contains(strings.ToLower(s), "pin") {
			t.Errorf("an account fact carries a credential: %q", s)
		}
	}
	// The documentation block is the one place the page itself publishes an
	// institutional address (the élite athlete line sends the Boletín by
	// e-mail): the capture keeps it scrubbed and P-04 keeps the line
	// verbatim, so the credential ban is the rule there, not the token ban.
	for _, s := range acc.Documentation {
		if strings.Contains(strings.ToLower(s), "contraseña") {
			t.Errorf("a documentation line carries a credential: %q", s)
		}
	}
}

// TestParseAccountChangedShape stops with source_changed on a foreign
// body.
func TestParseAccountChangedShape(t *testing.T) {
	if _, err := parseAccount([]byte("<html><body>otro trámite</body></html>")); err == nil {
		t.Fatal("a foreign body must stop with source_changed")
	}
}
