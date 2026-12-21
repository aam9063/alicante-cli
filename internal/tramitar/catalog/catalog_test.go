package catalog

import (
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// validEntry is an entry that passes every invariant of Validate: it is the
// shape a real walkthrough produces, with a https start URL and at least one
// sede domain. The id and the name are openly fictional: no real trámite is
// registered here, the registry stays empty until a real walkthrough.
func validEntry() Entry {
	return Entry{
		ID:              "tramen-de-prueba",
		Name:            "Trámite de prueba",
		Summary:         "Un trámite ficticio para probar la forma, nunca registrado.",
		StartURL:        "https://sede.ejemplo.es/tramite",
		SedeDomains:     []string{"sede.ejemplo.es"},
		NeedsSignature:  true,
		DataToPrepare:   []string{"el DNI de la persona", "el recibo de domicilio"},
		ExpectedButtons: []string{"Enviar"},
	}
}

// TestAllServesTheThreeWalkedEntries pins the three real trámites that entered
// the catalog after the owner's walkthroughs: the two of Deportes on
// 2026-12-18 (DEP-08) and the certificado de empadronamiento on 2026-12-21
// (TRAMITA-05), in a deterministic order by id, each with a https start URL,
// sede domains and passing Validate.
func TestAllServesTheThreeWalkedEntries(t *testing.T) {
	all := All()
	wantIDs := []string{"deportes-inscripcion-actividades", "deportes-reserva-instalaciones", "empadronamiento"}
	if len(all) != len(wantIDs) {
		t.Fatalf("the catalog holds %d entries, want %d: %v", len(all), len(wantIDs), wantIDs)
	}
	wantStart := map[string]string{
		"deportes-reserva-instalaciones":   "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/",
		"deportes-inscripcion-actividades": "https://w2.alicante.es/ciudadano/deportes/reservas/actividades/",
		"empadronamiento":                  "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true",
	}
	for i, e := range all {
		if e.ID != wantIDs[i] {
			t.Errorf("entry %d is %q, want %q (deterministic order by id)", i, e.ID, wantIDs[i])
		}
		if !strings.HasPrefix(e.StartURL, "https://") {
			t.Errorf("entry %q start URL is not https: %q", e.ID, e.StartURL)
		}
		if want := wantStart[e.ID]; want != "" && e.StartURL != want {
			t.Errorf("entry %q start URL = %q, want %q", e.ID, e.StartURL, want)
		}
		if len(e.SedeDomains) == 0 {
			t.Errorf("entry %q has no sede domains", e.ID)
		}
		if err := e.Validate(); err != nil {
			t.Errorf("entry %q does not validate: %v", e.ID, err)
		}
	}
}

// TestLookupOfTheRealCatalog: the three walked entries are found by their
// exact id, and an unknown id answers the zero entry and false.
func TestLookupOfTheRealCatalog(t *testing.T) {
	for _, id := range []string{"deportes-reserva-instalaciones", "deportes-inscripcion-actividades", "empadronamiento"} {
		e, ok := Lookup(id)
		if !ok || e.ID != id {
			t.Errorf("Lookup(%q) = %v, %v; want the entry", id, e, ok)
		}
	}
	e, ok := Lookup("tramen-de-prueba")
	if ok {
		t.Fatalf("Lookup answered %v for an unknown id", e)
	}
	if e.ID != "" || e.Name != "" {
		t.Errorf("the zero entry carries data: %v", e)
	}
}

// TestLookupMatchesWholeIDOnly pins the match rule over a hand-built slice
// through the same helper Lookup calls, so the rule is provable while the
// registry is still empty: the whole id, exact, never a prefix and never
// case-folded, and an empty id never matches.
func TestLookupMatchesWholeIDOnly(t *testing.T) {
	entries := []Entry{validEntry()}
	e, ok := lookupIn(entries, "tramen-de-prueba")
	if !ok || e.ID != "tramen-de-prueba" {
		t.Errorf("the exact id must be found, got ok=%v entry=%v", ok, e)
	}
	if _, ok := lookupIn(entries, "tramen-de-prue"); ok {
		t.Error("a prefix of the id must not be found: matching is by the whole id")
	}
	if _, ok := lookupIn(entries, "TRAMEN-DE-PRUEBA"); ok {
		t.Error("the id must not be matched case-folded")
	}
	if _, ok := lookupIn(entries, ""); ok {
		t.Error("an empty id must not be found")
	}
}

// TestEmpadronamientoEntryFollowsTheWalkthrough pins the entry the owner
// walked for real on 2026-12-21 (TRAMITA-05): the BPM tramitador of the
// certificado de empadronamiento, on bpm.alicante.es, with the observed
// buttons, the two identification methods and the signature the person does.
func TestEmpadronamientoEntryFollowsTheWalkthrough(t *testing.T) {
	e, ok := Lookup("empadronamiento")
	if !ok {
		t.Fatal("the catalog does not carry the empadronamiento entry")
	}
	if e.Name != "Certificado de empadronamiento" {
		t.Errorf("name = %q, want the observed name of the trámite", e.Name)
	}
	if strings.TrimSpace(e.Summary) == "" {
		t.Error("the entry carries no one-line summary")
	}
	wantStart := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true"
	if e.StartURL != wantStart {
		t.Errorf("start URL = %q, want %q", e.StartURL, wantStart)
	}
	if len(e.SedeDomains) != 1 || e.SedeDomains[0] != "bpm.alicante.es" {
		t.Errorf("sede domains = %v, want [bpm.alicante.es]", e.SedeDomains)
	}
	if !e.NeedsSignature {
		t.Error("needs signature = false, want true: the trámite ends in the firma con sello de órgano")
	}
	wantButtons := []string{"Retroceder", "Cerrar", "Guardar", "Siguiente"}
	if strings.Join(e.ExpectedButtons, "|") != strings.Join(wantButtons, "|") {
		t.Errorf("expected buttons = %v, want the observed %v", e.ExpectedButtons, wantButtons)
	}
	wantMethods := []string{MethodClave, MethodCertificate}
	if strings.Join(e.Methods, "|") != strings.Join(wantMethods, "|") {
		t.Errorf("methods = %v, want %v", e.Methods, wantMethods)
	}
	if len(e.DataToPrepare) == 0 {
		t.Error("the entry carries no data to prepare")
	}
}

// TestValidateAcceptsACompleteEntry: the shape a real walkthrough produces
// validates.
func TestValidateAcceptsACompleteEntry(t *testing.T) {
	if err := validEntry().Validate(); err != nil {
		t.Fatalf("a complete entry must validate, got: %v", err)
	}
}

// TestValidateAcceptsOptionalFields: an entry without the optional
// identification domains, without data to prepare and without expected
// buttons still validates: only the four invariants are required.
func TestValidateAcceptsOptionalFields(t *testing.T) {
	e := Entry{
		ID:          "tramen-de-prueba",
		Name:        "Trámite de prueba",
		StartURL:    "https://sede.ejemplo.es/tramite",
		SedeDomains: []string{"sede.ejemplo.es"},
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("an entry without optional fields must validate, got: %v", err)
	}
}

func TestValidateRejectsAnEmptyID(t *testing.T) {
	e := validEntry()
	e.ID = ""
	err := e.Validate()
	if err == nil {
		t.Fatal("an entry without id must not validate")
	}
	if errs.ExitCode(errs.TypeInternal) != 1 {
		t.Fatal("the probe needs the internal type to stay code 1")
	}
}

func TestValidateRejectsAnEmptyName(t *testing.T) {
	e := validEntry()
	e.Name = "   "
	if err := e.Validate(); err == nil {
		t.Fatal("an entry without a name must not validate")
	}
}

func TestValidateRejectsANonHTTPSStartURL(t *testing.T) {
	for _, bad := range []string{
		"http://sede.ejemplo.es/tramite",
		"sede.ejemplo.es/tramite",
		"ftp://sede.ejemplo.es/tramite",
		"",
	} {
		e := validEntry()
		e.StartURL = bad
		if err := e.Validate(); err == nil {
			t.Errorf("start URL %q must not validate: the entry starts on https", bad)
		}
	}
}

func TestValidateRejectsAStartURLWithoutHost(t *testing.T) {
	e := validEntry()
	e.StartURL = "https://"
	if err := e.Validate(); err == nil {
		t.Error("a start URL without host must not validate")
	}
}

func TestValidateRejectsNoSedeDomain(t *testing.T) {
	e := validEntry()
	e.SedeDomains = nil
	if err := e.Validate(); err == nil {
		t.Error("an entry without sede domains must not validate: the policy needs them for the outside rule")
	}
	e.SedeDomains = []string{"   "}
	if err := e.Validate(); err == nil {
		t.Error("an entry whose only sede domain is blank must not validate")
	}
}

// TestValidateAcceptsDeclaredMethodsAndAlternatives: an entry that declares
// its identification methods and alternatives (the values a real walkthrough
// can name) validates when every method is one of the allowed and every
// alternative URL is https.
func TestValidateAcceptsDeclaredMethodsAndAlternatives(t *testing.T) {
	e := validEntry()
	e.Methods = []string{MethodCertificate, MethodClave}
	e.Alternatives = []Alternative{
		{Method: MethodCertificate, URL: "https://sede.ejemplo.es/con-certificado"},
		{Method: MethodClave},
	}
	if err := e.Validate(); err != nil {
		t.Fatalf("an entry with valid methods and alternatives must validate, got: %v", err)
	}
}

func TestValidateRejectsAnUnknownMethod(t *testing.T) {
	e := validEntry()
	e.Methods = []string{MethodClave, "token"}
	if err := e.Validate(); err == nil {
		t.Error("a method outside clave/certificate must not validate")
	}
}

func TestValidateRejectsAnUnknownAlternativeMethod(t *testing.T) {
	e := validEntry()
	e.Alternatives = []Alternative{{Method: "app"}}
	if err := e.Validate(); err == nil {
		t.Error("an alternative whose method is outside clave/certificate must not validate")
	}
}

func TestValidateRejectsAnAlternativeWithoutHTTPS(t *testing.T) {
	for _, bad := range []string{
		"http://sede.ejemplo.es",
		"sede.ejemplo.es",
		"https://",
	} {
		e := validEntry()
		e.Alternatives = []Alternative{{Method: MethodClave, URL: bad}}
		if err := e.Validate(); err == nil {
			t.Errorf("an alternative URL %q must not validate: it has to be https with host", bad)
		}
	}
}
