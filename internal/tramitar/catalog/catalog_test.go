package catalog

import (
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

// TestAllStartsEmpty pins the rule of ARRANQUE §5.5: the registry is empty
// until a trámite is walked for real with the identified owner. Nobody may
// add a placeholder or an invented trámite to make a command look alive.
func TestAllStartsEmpty(t *testing.T) {
	all := All()
	if len(all) != 0 {
		t.Fatalf("the catalog holds %d entries, want 0: no trámite enters without a real walkthrough", len(all))
	}
}

// TestLookupOfEmptyCatalog: any id is unknown while the catalog is empty;
// the helper answers Entry{} and false, never a partial entry.
func TestLookupOfEmptyCatalog(t *testing.T) {
	e, ok := Lookup("tramen-de-prueba")
	if ok {
		t.Fatalf("Lookup answered %v for an id of an empty catalog", e)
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
