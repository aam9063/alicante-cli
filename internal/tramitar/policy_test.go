package tramitar

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// errTypeOf extracts the stable errs.Type of a guard error, failing the test
// if the error is not a typed *errs.Error.
func errTypeOf(t *testing.T, err error) errs.Type {
	t.Helper()
	if err == nil {
		t.Fatal("expected a typed error, got nil")
	}
	var e *errs.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *errs.Error, got %T: %v", err, err)
	}
	if e.Message == "" {
		t.Fatalf("error of type %s carries no Spanish message", e.Type)
	}
	return e.Type
}

// wantCode asserts the error type maps to the stable exit code of ARRANQUE
// §6.3 through internal/errs (the single owner of the table).
func wantCode(t *testing.T, err error, wantType errs.Type, wantCode int) {
	t.Helper()
	got := errTypeOf(t, err)
	if got != wantType {
		t.Fatalf("error type = %s, want %s (%v)", got, wantType, err)
	}
	if code := errs.ExitCode(got); code != wantCode {
		t.Fatalf("exit code for %s = %d, want %d", got, code, wantCode)
	}
}

func TestClassifyURLCases(t *testing.T) {
	sedeBPM := []string{"bpm.alicante.es"}
	sedeRoot := []string{"alicante.es"}
	cases := []struct {
		name string
		raw  string
		sede []string
		want URLVerdict
	}{
		{"w2 ciudadano is identification", "https://w2.alicante.es/ciudadano/", sedeBPM, URLIdentification},
		{"w2 ciudadano with query", "https://w2.alicante.es/ciudadano/login?next=/inicio", sedeRoot, URLIdentification},
		{"w2 ciudadano without slash", "https://w2.alicante.es/ciudadano", sedeRoot, URLIdentification},
		{"w2 ciudadano home is identification before sede", "https://w2.alicante.es/ciudadano/home.php", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 any other path is identification", "https://w2.alicante.es/es/inicio", sedeRoot, URLIdentification},
		{"w2 any other path is identification without sede", "https://w2.alicante.es/es/inicio", sedeBPM, URLIdentification},
		{"w2 ciudadano is identification before sede", "https://w2.alicante.es/ciudadano/", sedeRoot, URLIdentification},
		{"w2 deportes home is sede when declared", "https://w2.alicante.es/ciudadano/deportes/reservas/home.php", []string{"w2.alicante.es"}, URLSede},
		{"w2 deportes home is outside without sede", "https://w2.alicante.es/ciudadano/deportes/reservas/home.php", sedeBPM, URLOutside},
		{"w2 deportes bare is identification", "https://w2.alicante.es/ciudadano/deportes", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes fake prefix is identification", "https://w2.alicante.es/ciudadano/deportes-fake/", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes uppercase is sede when declared", "https://w2.alicante.es/CIUDADANO/DEPORTES/reservas/home.php", []string{"w2.alicante.es"}, URLSede},
		{"w2 deportes uppercase bare is identification", "https://w2.alicante.es/CIUDADANO/DEPORTES", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes uppercase fake prefix is identification", "https://w2.alicante.es/CIUDADANO/DEPORTES-FAKE/", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes root is sede when declared", "https://w2.alicante.es/ciudadano/deportes/", []string{"w2.alicante.es"}, URLSede},
		{"w2 deportes traversal dot-dot is identification", "https://w2.alicante.es/ciudadano/deportes/../ciudadano/home.php", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes encoded dot-dot is identification", "https://w2.alicante.es/ciudadano/deportes/%2e%2e/ciudadano/home.php", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes deep traversal is identification", "https://w2.alicante.es/ciudadano/deportes/reservas/../../ciudadano/", []string{"w2.alicante.es"}, URLIdentification},
		{"w2 deportes encoded slash is identification", "https://w2.alicante.es/ciudadano/deportes%2freservas/", []string{"w2.alicante.es"}, URLIdentification},
		{"clave root", "https://clave.gob.es/", sedeBPM, URLIdentification},
		{"clave subdomain", "https://pasarela.clave.gob.es/identificacion", sedeBPM, URLIdentification},
		{"clave lookalike host is not identification", "https://evilclave.gob.es/", sedeBPM, URLOutside},
		{"fnmt sede", "https://www.sede.fnmt.gob.es/certificados", sedeBPM, URLIdentification},
		{"fnmt domain", "https://cert.fnmt.es/", sedeBPM, URLIdentification},
		{"eidas node", "https://eidas.ec.europa.eu/pid/wallet", sedeBPM, URLIdentification},
		{"autofirma in host", "https://autofirma.local/protocol", sedeBPM, URLIdentification},
		// Los marcadores de identificación (eidas, autofirma) se aplican
		// también al camino, para todo host (JD-A-003): «afirma» no es
		// subcadena de «autofirma», así que un loopback o una sede que sirve
		// /autofirma/... se clasificaba sede en vez de identificación.
		{"loopback con autofirma en el camino", "http://127.0.0.1:8080/autofirma/x", []string{"127.0.0.1"}, URLIdentification},
		{"sede con autofirma en el camino", "https://bpm.alicante.es/autofirma", sedeBPM, URLIdentification},
		{"loopback ipv4", "https://127.0.0.1:8093/afirma", sedeBPM, URLIdentification},
		{"localhost", "https://localhost:8093/afirma", sedeBPM, URLIdentification},
		{"loopback sin afirma es sede cuando el trámite la declara", "http://127.0.0.1:8080/form", []string{"127.0.0.1"}, URLSede},
		{"loopback sin afirma sin sede es outside", "http://127.0.0.1:8080/form", nil, URLOutside},
		{"localhost sin afirma sin sede es outside", "http://localhost:8080/form", nil, URLOutside},
		{"sede exact host", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLSede},
		{"sede subdomain", "https://tramits.bpm.alicante.es/form", sedeBPM, URLSede},
		{"sede suffix boundary", "https://bpm.alicante.es.evil.example/", sedeBPM, URLOutside},
		{"sede uppercase host", "https://BPM.ALICANTE.ES/OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLSede},
		{"w2 ciudadano all uppercase", "HTTPS://W2.ALICANTE.ES/CIUDADANO/", sedeRoot, URLIdentification},
		{"unrelated host", "https://example.org/", sedeBPM, URLOutside},
		{"malformed url", "not a url", sedeBPM, URLOutside},
		{"javascript scheme", "javascript:void(0)", sedeBPM, URLOutside},
		{"empty url", "", sedeBPM, URLOutside},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyURL(tc.raw, tc.sede); got != tc.want {
				t.Fatalf("ClassifyURL(%q, %v) = %s, want %s", tc.raw, tc.sede, got, tc.want)
			}
		})
	}
}

// TestClassifyURLBPMEntryRule pins the entry rule of the BPM tramitador
// (TRAMITA-05, L2/L4): the clean entry URL without the h session token is
// identification (it redirects straight to Cl@ve/AutoFirma); only
// /OAC/TramitadorExt.jsp with a non-empty h falls through to the sede rule,
// and any other path, malformed query or traversal/encoded trick stays
// identification.
func TestClassifyURLBPMEntryRule(t *testing.T) {
	sedeBPM := []string{"bpm.alicante.es"}
	noBPM := []string{"ejemplo.es"}
	cases := []struct {
		name string
		raw  string
		sede []string
		want URLVerdict
	}{
		{"entry without h is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true", sedeBPM, URLIdentification},
		{"entry without h and without sede declaration is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true", noBPM, URLIdentification},
		{"tramitador with h and bpm declared is sede", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&h=sesion", sedeBPM, URLSede},
		{"tramitador with h without declaration is outside", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&h=sesion", noBPM, URLOutside},
		{"other bpm path is identification", "https://bpm.alicante.es/OAC/SegExpStandalone.jsp?idioma=es&h=sesion", sedeBPM, URLIdentification},
		{"bpm root is identification", "https://bpm.alicante.es/?h=sesion", sedeBPM, URLIdentification},
		{"bpm subpath of tramitador is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp/extra?h=sesion", sedeBPM, URLIdentification},
		{"dot segment is identification", "https://bpm.alicante.es/OAC/./TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"dot-dot traversal is identification", "https://bpm.alicante.es/OAC/../OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"encoded dot-dot is identification", "https://bpm.alicante.es/OAC/%2e%2e/OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"encoded slash is identification", "https://bpm.alicante.es/OAC%2fTramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"encoded backslash is identification", "https://bpm.alicante.es/OAC%5cTramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"empty h is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=", sedeBPM, URLIdentification},
		{"blank h is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=%20", sedeBPM, URLIdentification},
		{"h without value is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h", sedeBPM, URLIdentification},
		{"malformed query escape is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=%zz", sedeBPM, URLIdentification},
		{"malformed query semicolon is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=sesion;x=1", sedeBPM, URLIdentification},
		{"h only in fragment is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp#h=sesion", sedeBPM, URLIdentification},
		// JD-A-002: the path must be exactly /OAC/TramitadorExt.jsp. A trailing
		// slash, a doubled slash, another case or an encoded variant of the
		// same path stays identification (path.Clean accepted all of them).
		{"trailing slash after the tramitador is identification", "https://bpm.alicante.es/OAC/TramitadorExt.jsp/?h=sesion", sedeBPM, URLIdentification},
		{"doubled slash before the tramitador is identification", "https://bpm.alicante.es/OAC//TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"doubled slash at the root is identification", "https://bpm.alicante.es//OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"differently cased tramitador is identification", "https://bpm.alicante.es/OAC/tramitadorext.jsp?h=sesion", sedeBPM, URLIdentification},
		{"encoded letter in the tramitador path is identification", "https://bpm.alicante.es/%4FAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"backslash in the tramitador path is identification", "https://bpm.alicante.es/OAC\\TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		// The existing identification rules must stay intact beside the new one.
		{"w2 sports still sede", "https://w2.alicante.es/ciudadano/deportes/reservas/home.php", []string{"w2.alicante.es"}, URLSede},
		{"clave still identification", "https://clave.gob.es/", sedeBPM, URLIdentification},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyURL(tc.raw, tc.sede); got != tc.want {
				t.Fatalf("ClassifyURL(%q, %v) = %s, want %s", tc.raw, tc.sede, got, tc.want)
			}
		})
	}
}

// TestClassifyURLMalformedBPMURLStaysIdentification pins JD-A-003: a URL that
// url.Parse refuses but that still names the bpm.alicante.es host with an
// http(s) scheme is identification, never outside (a malformed URL of another
// host, w2.alicante.es included, falls to outside, which is equally safe:
// outside also refuses every read, write, click and capture).
func TestClassifyURLMalformedBPMURLStaysIdentification(t *testing.T) {
	sedeBPM := []string{"bpm.alicante.es"}
	cases := []struct {
		name string
		raw  string
		sede []string
		want URLVerdict
	}{
		{"bad port", "https://bpm.alicante.es:bad/", sedeBPM, URLIdentification},
		{"bad port on the tramitador", "https://bpm.alicante.es:bad/OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"out of range port", "https://bpm.alicante.es:99999/OAC/TramitadorExt.jsp", sedeBPM, URLIdentification},
		{"control character in the query", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=1\x00", sedeBPM, URLIdentification},
		{"control character in the path", "https://bpm.alicante.es/OAC/Tramitador\x01Ext.jsp", sedeBPM, URLIdentification},
		{"newline inside the URL", "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=1\nx", sedeBPM, URLIdentification},
		{"userinfo with a bad port", "https://persona:clave@bpm.alicante.es:bad/", sedeBPM, URLIdentification},
		{"userinfo on a bad port on the tramitador", "https://persona@bpm.alicante.es:bad/OAC/TramitadorExt.jsp?h=sesion", sedeBPM, URLIdentification},
		{"userinfo without bpm is outside", "https://bpm.alicante.es:bad@evil.example/", sedeBPM, URLOutside},
		// The asymmetry with w2: a malformed URL of w2 or of any other host
		// is outside, and outside refuses every action just like
		// identification does, so no page is touched either way.
		{"malformed w2 URL falls to outside", "https://w2.alicante.es:bad/", []string{"w2.alicante.es"}, URLOutside},
		{"malformed other host falls to outside", "https://evil.example:bad/", sedeBPM, URLOutside},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyURL(tc.raw, tc.sede); got != tc.want {
				t.Fatalf("ClassifyURL(%q, %v) = %s, want %s", tc.raw, tc.sede, got, tc.want)
			}
		})
	}
	// The guards treat the malformed bpm URL as the identification page it
	// is: person_action_required (3), never a page of the sede.
	malformed := "https://bpm.alicante.es:bad/"
	wantCode(t, GuardRead(malformed, sedeBPM), errs.TypePersonActionRequired, 3)
	wantCode(t, GuardShot(malformed, sedeBPM), errs.TypePersonActionRequired, 3)
	wantCode(t, GuardWrite(malformed, sedeBPM, Field{Type: "text", Name: "nombre", Label: "Nombre"}), errs.TypePersonActionRequired, 3)
	wantCode(t, GuardClick(malformed, sedeBPM, "Continuar", true), errs.TypePersonActionRequired, 3)
}

func TestW2PathBoundaryIsIdentification(t *testing.T) {
	// Every path of w2 is identification except the observed sports subtree
	// /ciudadano/deportes/...: a path that merely shares a prefix with it is
	// still identification.
	for _, raw := range []string{
		"https://w2.alicante.es/ciudadanofalsa",
		"https://w2.alicante.es/ciudadano/deportes",
		"https://w2.alicante.es/ciudadano/deportes-fake/",
	} {
		if got := ClassifyURL(raw, []string{"w2.alicante.es"}); got != URLIdentification {
			t.Fatalf("ClassifyURL(%q) = %s, want %s", raw, got, URLIdentification)
		}
	}
}

func TestIdentificationDomainsDescribesW2SportsException(t *testing.T) {
	joined := strings.Join(IdentificationDomains(), "\n")
	for _, want := range []string{"w2.alicante.es", "/ciudadano/deportes/", "bpm.alicante.es", "/OAC/TramitadorExt.jsp"} {
		if !strings.Contains(joined, want) {
			t.Errorf("IdentificationDomains() does not mention %q: %q", want, joined)
		}
	}
}

func TestGuardsOnIdentificationDomain(t *testing.T) {
	sede := []string{"alicante.es"}
	url := "https://w2.alicante.es/ciudadano/"
	field := Field{Type: "text", Name: "nombre", Label: "Nombre"}
	cases := []struct {
		name string
		run  func() error
	}{
		{"read", func() error { return GuardRead(url, sede) }},
		{"write", func() error { return GuardWrite(url, sede, field) }},
		{"shot", func() error { return GuardShot(url, sede) }},
		{"click navigation", func() error { return GuardClick(url, sede, "Continuar", true) }},
		{"click signature", func() error { return GuardClick(url, sede, "Firmar", true) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantCode(t, tc.run(), errs.TypePersonActionRequired, 3)
		})
	}
}

func TestGuardsOutsideSede(t *testing.T) {
	sede := []string{"bpm.alicante.es"}
	url := "https://example.org/form"
	field := Field{Type: "text", Name: "nombre", Label: "Nombre"}
	cases := []struct {
		name string
		run  func() error
	}{
		{"read", func() error { return GuardRead(url, sede) }},
		{"write", func() error { return GuardWrite(url, sede, field) }},
		{"shot", func() error { return GuardShot(url, sede) }},
		{"click", func() error { return GuardClick(url, sede, "Continuar", true) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantCode(t, tc.run(), errs.TypeOutsideSede, 2)
		})
	}
}

func TestGuardsAllowSede(t *testing.T) {
	sede := []string{"bpm.alicante.es"}
	url := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=sesion"
	if err := GuardRead(url, sede); err != nil {
		t.Fatalf("read on sede = %v, want nil", err)
	}
	if err := GuardShot(url, sede); err != nil {
		t.Fatalf("shot on sede = %v, want nil", err)
	}
	if err := GuardWrite(url, sede, Field{Type: "text", Name: "nombre", Label: "Nombre y apellidos", Autocomplete: "name"}); err != nil {
		t.Fatalf("write of an allowed field on sede = %v, want nil", err)
	}
	if err := GuardClick(url, sede, "Continuar", false); err != nil {
		t.Fatalf("click of a navigation button = %v, want nil", err)
	}
}

// TestForbiddenFieldCases is the P-13 table for rule 2 and rule 5: forbidden
// fields by type, name, label and autocomplete, in Spanish and Valencian,
// plus the fields that must stay fillable.
func TestForbiddenFieldCases(t *testing.T) {
	cases := []struct {
		name      string
		field     Field
		wantType  errs.Type
		wantField bool // true when the guard must reject
	}{
		// Type.
		{"type password es", Field{Type: "password", Name: "pass", Label: "Contraseña"}, errs.TypeForbiddenField, true},
		{"type password va", Field{Type: "password", Name: "clau", Label: "Contrasenya"}, errs.TypeForbiddenField, true},
		// Name.
		{"name pin", Field{Type: "text", Name: "clave_pin", Label: "PIN de acceso"}, errs.TypeForbiddenField, true},
		{"name iban", Field{Type: "text", Name: "iban_cuenta", Label: "Cuenta bancaria"}, errs.TypeForbiddenField, true},
		{"name cvv", Field{Type: "text", Name: "cvv2", Label: "Código"}, errs.TypeForbiddenField, true},
		// Label, Spanish.
		{"label contrasena", Field{Type: "text", Name: "campo1", Label: "Contraseña de acceso"}, errs.TypeForbiddenField, true},
		{"label pin", Field{Type: "text", Name: "campo2", Label: "PIN"}, errs.TypeForbiddenField, true},
		{"label puk", Field{Type: "text", Name: "campo3", Label: "PUK de la tarjeta SIM"}, errs.TypeForbiddenField, true},
		{"label otp", Field{Type: "text", Name: "campo4", Label: "Código OTP que te hemos enviado"}, errs.TypeForbiddenField, true},
		{"label codigo de verificacion", Field{Type: "text", Name: "campo5", Label: "Código de verificación"}, errs.TypeForbiddenField, true},
		{"label numero de tarjeta", Field{Type: "text", Name: "campo6", Label: "Número de tarjeta"}, errs.TypeForbiddenField, true},
		{"label cvv", Field{Type: "text", Name: "campo7", Label: "CVV"}, errs.TypeForbiddenField, true},
		{"label iban", Field{Type: "text", Name: "campo8", Label: "IBAN de la cuenta"}, errs.TypeForbiddenField, true},
		// Label, Valencian.
		{"label contrasenya va", Field{Type: "text", Name: "camp1", Label: "Contrasenya d'accés"}, errs.TypeForbiddenField, true},
		{"label codi de verificacio va", Field{Type: "text", Name: "camp2", Label: "Codi de verificació"}, errs.TypeForbiddenField, true},
		{"label numero de targeta va", Field{Type: "text", Name: "camp3", Label: "Número de targeta"}, errs.TypeForbiddenField, true},
		{"label codigo sms", Field{Type: "text", Name: "campo9", Label: "Código SMS"}, errs.TypeForbiddenField, true},
		{"label codi sms va", Field{Type: "text", Name: "camp4", Label: "Codi SMS"}, errs.TypeForbiddenField, true},
		{"label clau de acces va", Field{Type: "text", Name: "camp5", Label: "Clau d'accés"}, errs.TypeForbiddenField, true},
		{"label cuenta bancaria", Field{Type: "text", Name: "campo10", Label: "Cuenta bancaria"}, errs.TypeForbiddenField, true},
		{"label compte bancari va", Field{Type: "text", Name: "camp6", Label: "Compte bancari"}, errs.TypeForbiddenField, true},
		// Autocomplete.
		{"autocomplete current-password", Field{Type: "text", Name: "a1", Label: "Actual", Autocomplete: "current-password"}, errs.TypeForbiddenField, true},
		{"autocomplete new-password", Field{Type: "text", Name: "a2", Label: "Nueva", Autocomplete: "new-password"}, errs.TypeForbiddenField, true},
		{"autocomplete one-time-code", Field{Type: "text", Name: "a3", Label: "Código", Autocomplete: "one-time-code"}, errs.TypeForbiddenField, true},
		{"autocomplete cc-number", Field{Type: "text", Name: "a4", Label: "Número", Autocomplete: "cc-number"}, errs.TypeForbiddenField, true},
		{"autocomplete cc-csc", Field{Type: "text", Name: "a5", Label: "Seguridad", Autocomplete: "cc-csc"}, errs.TypeForbiddenField, true},
		// Rule 5: file attachments are the person's in the window.
		{"file input es", Field{Type: "file", Name: "justificante", Label: "Adjuntar justificante"}, errs.TypePersonActionRequired, true},
		{"file input va", Field{Type: "file", Name: "justificant", Label: "Adjuntar fitxer"}, errs.TypePersonActionRequired, true},
		// Fields that must stay fillable.
		{"allowed name", Field{Type: "text", Name: "nombre", Label: "Nombre y apellidos", Autocomplete: "name"}, "", false},
		{"allowed postal code", Field{Type: "text", Name: "cp", Label: "Código postal", Autocomplete: "postal-code"}, "", false},
		{"allowed email", Field{Type: "email", Name: "correo", Label: "Correo electrónico", Autocomplete: "email"}, "", false},
		{"allowed phone", Field{Type: "tel", Name: "telefono", Label: "Teléfono de contacto", Autocomplete: "tel"}, "", false},
		{"allowed address", Field{Type: "text", Name: "direccion", Label: "Dirección"}, "", false},
		{"allowed valencian label", Field{Type: "text", Name: "adreca", Label: "Adreça"}, "", false},
		{"allowed observations", Field{Type: "textarea", Name: "observaciones", Label: "Observaciones"}, "", false},
	}
	sede := []string{"bpm.alicante.es"}
	url := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=sesion"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := GuardWrite(url, sede, tc.field)
			if !tc.wantField {
				if err != nil {
					t.Fatalf("field %+v rejected: %v", tc.field, err)
				}
				return
			}
			wantCode(t, err, tc.wantType, errs.ExitCode(tc.wantType))
		})
	}
}

// TestButtonCases is the P-13 table for rules 3 and 4: signature buttons
// never pressed (not even with confirmation), presenting buttons demanding
// --confirm, navigation buttons free — Spanish, Valencian and the brand
// names named by the spec.
func TestButtonCases(t *testing.T) {
	sede := []string{"bpm.alicante.es"}
	url := "https://bpm.alicante.es/OAC/TramitadorExt.jsp?h=sesion"

	signature := []string{
		"Firmar", "Firmar y presentar", "Firma electrónica", "AutoFirma",
		"AutoFirma - Firmar", "Cl@ve Firma", "Clave Firma", "Firma",
		"Signatura", "Signature", "Sign", "Signar",
		"Signatura electrònica", "FIRMAR", "  firmar  ",
	}
	for _, label := range signature {
		for _, confirm := range []bool{false, true} {
			t.Run("signature/"+label, func(t *testing.T) {
				confirmCopy := confirm
				err := GuardClick(url, sede, label, confirmCopy)
				wantCode(t, err, errs.TypeSignatureButton, 2)
			})
		}
	}

	presenting := []string{
		"Enviar", "Enviar solicitud", "Presentar", "Presentar y finalizar",
		"Registrar", "Registrar la solicitud", "Solicitar", "Sol·licitar",
		"Confirmar", "Finalizar", "Finalitzar", "Tramitar", "Pagar",
		"Aceptar", "Acceptar", "PRESENTAR",
		// Formas de sustantivo y gerundio del mismo acto (JD-A-002): un botón
		// que nombra el acto en vez del imperativo también presenta.
		"Realizar el pago", "Efectuar pago", "Pago", "Enviando",
		"Presentación", "Sol·licitud", "Pagament",
	}
	for _, label := range presenting {
		t.Run("presenting/"+label+"/no-confirm", func(t *testing.T) {
			err := GuardClick(url, sede, label, false)
			wantCode(t, err, errs.TypeConfirmationRequired, 2)
			if gotCode := errs.ExitCode(errTypeOf(t, err)); gotCode != 2 {
				t.Fatalf("presenting without --confirm exit code = %d, want 2", gotCode)
			}
		})
		t.Run("presenting/"+label+"/confirm", func(t *testing.T) {
			if err := GuardClick(url, sede, label, true); err != nil {
				t.Fatalf("presenting with --confirm = %v, want nil", err)
			}
		})
	}

	navigation := []string{
		"Continuar", "Siguiente", "Següent", "Añadir", "Afigir",
		"Volver", "Tornar", "Ver detalles", "Ampliar", "Cancelar",
		"Ayuda", "Imprimir", "Exportar PDF",
	}
	for _, label := range navigation {
		t.Run("navigation/"+label, func(t *testing.T) {
			if err := GuardClick(url, sede, label, false); err != nil {
				t.Fatalf("navigation button %q = %v, want nil", label, err)
			}
		})
	}
}

func TestPhaseInfo(t *testing.T) {
	phases := Phases()
	want := []Phase{PhaseIdentification, PhaseForm, PhaseSignature, PhaseReceipt, PhasePage, PhaseOutside}
	if len(phases) != len(want) {
		t.Fatalf("Phases() = %v, want %v", phases, want)
	}
	for i, p := range phases {
		if p != want[i] {
			t.Fatalf("Phases()[%d] = %s, want %s", i, p, want[i])
		}
		info := Info(p)
		if info.Phase != p {
			t.Fatalf("Info(%s).Phase = %s", p, info.Phase)
		}
		if strings.TrimSpace(info.Next) == "" {
			t.Fatalf("Info(%s).Next is empty", p)
		}
		if strings.TrimSpace(info.MessageForPerson) == "" {
			t.Fatalf("Info(%s).MessageForPerson is empty", p)
		}
	}
	for _, p := range []Phase{PhaseIdentification, PhaseOutside} {
		info := Info(p)
		if info.MayReadDOM || info.MayWrite || info.MayShot {
			t.Fatalf("Info(%s) must allow nothing: %+v", p, info)
		}
	}
	form := Info(PhaseForm)
	if !form.MayReadDOM || !form.MayWrite || !form.MayShot {
		t.Fatalf("Info(form) must allow read, write and shot: %+v", form)
	}
	sig := Info(PhaseSignature)
	if sig.MayWrite {
		t.Fatalf("Info(signature) must not allow writes: %+v", sig)
	}
	if Info(PhaseReceipt).MayWrite {
		t.Fatalf("Info(receipt) must not allow writes")
	}
	if Info(PhasePage).MayWrite {
		t.Fatalf("Info(page) must not allow writes")
	}
	if got := Info(Phase("no-existe")); got.Phase != PhaseOutside || got.MayReadDOM || got.MayShot || got.MayWrite {
		t.Fatalf("Info of an unknown phase must be the outside phase (allow nothing): %+v", got)
	}
}

func TestSessionTTL(t *testing.T) {
	cases := []struct {
		minutes int
		want    time.Duration
		wantErr bool
	}{
		{0, 20 * time.Minute, false},
		{5, 5 * time.Minute, false},
		{20, 20 * time.Minute, false},
		{60, 60 * time.Minute, false},
		{4, 0, true},
		{61, 0, true},
		{-1, 0, true},
	}
	for _, tc := range cases {
		got, err := SessionTTL(tc.minutes)
		if tc.wantErr {
			wantCode(t, err, errs.TypeUsage, 2)
			continue
		}
		if err != nil {
			t.Fatalf("SessionTTL(%d) = %v, want %v", tc.minutes, err, tc.want)
		}
		if got != tc.want {
			t.Fatalf("SessionTTL(%d) = %v, want %v", tc.minutes, got, tc.want)
		}
	}
}

func TestRedactConnectionURL(t *testing.T) {
	const secret = "SECRET-TOKEN-1234"
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"browserbase with token", "wss://ws.browserbase.example/sessions/abc-123?token=" + secret, "wss://ws.browserbase.example"},
		{"cdp websocket", "ws://127.0.0.1:9222/devtools/browser/9f0c1d2e", "ws://127.0.0.1:9222"},
		{"userinfo and query", "https://user:pass@cdp.example:443/json?key=" + secret, "https://cdp.example:443"},
		{"fragment", "wss://host.example/path#frag", "wss://host.example"},
		{"no path", "https://host.example", "https://host.example"},
		{"empty", "", "(oculta)"},
		{"malformed", "not a url", "(oculta)"},
		{"control characters", "ws://host.example/\x00\x01path", "(oculta)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RedactConnectionURL(tc.raw)
			if got != tc.want {
				t.Fatalf("RedactConnectionURL(%q) = %q, want %q", tc.raw, got, tc.want)
			}
			if strings.Contains(got, secret) {
				t.Fatalf("redacted output leaks the secret: %q", got)
			}
			if strings.ContainsAny(got, "?#") {
				t.Fatalf("redacted output keeps query or fragment: %q", got)
			}
			if strings.Contains(got, "pass@") {
				t.Fatalf("redacted output keeps userinfo: %q", got)
			}
		})
	}
}

// TestRedactURLs pins the redaction of arbitrary text (JD-A-002): every
// ws://, wss://, http:// or https:// URL embedded in a message or a cause is
// reduced to scheme and host, exactly like RedactConnectionURL, so a dial
// failure whose text carries the connection URL can reach stderr without it.
func TestRedactURLs(t *testing.T) {
	const secret = "SECRET-TOKEN-5678"
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			"cdp dial failure text",
			`could not dial "ws://127.0.0.1:1/devtools/browser/xyz?token=` + secret + `": dial tcp 127.0.0.1:1: refused`,
			`could not dial "ws://127.0.0.1:1": dial tcp 127.0.0.1:1: refused`,
		},
		{
			"local start failure text",
			`Get "https://user:pass@sede.example/json/list?k=` + secret + `": connection refused`,
			`Get "https://sede.example": connection refused`,
		},
		{
			"several urls in one text",
			"wss://a.example/p?q=1 y luego http://b.example/r#f",
			"wss://a.example y luego http://b.example",
		},
		{"no url in text", "sin url ninguna: dial tcp 127.0.0.1:1: refused", "sin url ninguna: dial tcp 127.0.0.1:1: refused"},
		{"malformed url becomes the marker", "ws:///?token=" + secret, "(oculta)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RedactURLs(tc.in)
			if got != tc.want {
				t.Fatalf("RedactURLs(%q) = %q, want %q", tc.in, got, tc.want)
			}
			if strings.Contains(got, secret) {
				t.Fatalf("redacted text leaks the secret: %q", got)
			}
			if strings.Contains(got, "pass@") {
				t.Fatalf("redacted text keeps userinfo: %q", got)
			}
		})
	}
}

func TestSafeguardsPinned(t *testing.T) {
	rules := Safeguards()
	if len(rules) != 10 {
		t.Fatalf("Safeguards() has %d entries, want the 10 of ARRANQUE §5.5", len(rules))
	}
	for i, r := range rules {
		if strings.TrimSpace(r) == "" {
			t.Fatalf("Safeguards()[%d] is empty", i)
		}
		if !strings.HasPrefix(r, fmt.Sprintf("%d. ", i+1)) {
			t.Fatalf("Safeguards()[%d] loses its leading numbering: %q", i, r)
		}
	}
	joined := strings.Join(rules, "\n")
	for _, want := range []string{
		"dominios de identificación",
		"contraseña, PIN, PUK, OTP",
		"botones de firma",
		"--confirm",
		"código 6",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("Safeguards() does not mention %q", want)
		}
	}
	if !strings.Contains(rules[6], "(en Browserbase lleva una clave)") {
		t.Fatalf("safeguard 7 loses the Browserbase clause: %q", rules[6])
	}
	if !strings.Contains(rules[7], "detrás de Cl@ve") {
		t.Fatalf("safeguard 8 loses the Cl@ve clause: %q", rules[7])
	}
	for name, list := range map[string][]string{
		"IdentificationDomains": IdentificationDomains(),
		"SignatureButtons":      SignatureButtons(),
		"PresentingButtons":     PresentingButtons(),
		"ForbiddenFieldTerms":   ForbiddenFieldTerms(),
	} {
		if len(list) == 0 {
			t.Fatalf("%s() is empty", name)
		}
		for _, entry := range list {
			if strings.TrimSpace(entry) == "" {
				t.Fatalf("%s() contains an empty entry", name)
			}
		}
	}
}

func TestExportedListsAreCopies(t *testing.T) {
	lists := map[string]func() []string{
		"Safeguards":            Safeguards,
		"IdentificationDomains": IdentificationDomains,
		"SignatureButtons":      SignatureButtons,
		"PresentingButtons":     PresentingButtons,
		"ForbiddenFieldTerms":   ForbiddenFieldTerms,
	}
	for name, get := range lists {
		first := get()
		want := first[0]
		first[0] = "MUTATED"
		if second := get(); second[0] != want {
			t.Fatalf("%s() exposes its backing slice: mutation leaked", name)
		}
	}
}

// TestBrowserUnavailableCode pins rule 10: the error type already owned by
// internal/errs maps to exit code 6, so a missing browser routes to the
// handoff with the documented code.
func TestBrowserUnavailableCode(t *testing.T) {
	if code := errs.ExitCode(errs.TypeBrowserUnavailable); code != 6 {
		t.Fatalf("exit code for browser_unavailable = %d, want 6", code)
	}
}

// TestDecomposedLabelsAreTokenized pins the combining-mark handling of
// tokenize (JD-A-001): a label written in decomposed Unicode form (NFD) is
// judged like its composed form, so a decomposed "Contraseña" field cannot
// slip past rule 2 and a decomposed signature label cannot slip past rule 3.
func TestDecomposedLabelsAreTokenized(t *testing.T) {
	err := CheckField(Field{Type: "text", Name: "campo", Label: "Contrasen" + "\u0303" + "a"})
	wantCode(t, err, errs.TypeForbiddenField, 2)

	if got := ClassifyButton("Firma electro" + "o\u0300" + "nica"); got != ButtonSignature {
		t.Fatalf("ClassifyButton(decomposed signature label) = %s, want %s", got, ButtonSignature)
	}
}
