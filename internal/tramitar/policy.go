// Package tramitar holds the safeguards and the phases of the tramitar mode
// (ARRANQUE §5.5, P-13) as pure code: no browser, no network, no process
// execution and no clock.
//
// Every list the safeguards depend on lives in this file: the forbidden field
// terms, the signature and presenting buttons (Spanish and Valencian), the
// identification domains and the phases of `status`. No flag, argument or
// prompt can relax them: the guards here accept no confirmation for the
// signature rule and no override for the forbidden fields; the only caller
// input they take is the sede domains of the trámite, which can only widen the
// set of pages considered inside the sede, never the identification rule.
package tramitar

import (
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// URLVerdict is what the policy thinks of a page before anything touches it.
type URLVerdict string

// URL verdicts. The identification verdict is evaluated first: every path of
// w2.alicante.es is identification except the observed sports subtree
// /ciudadano/deportes/…, which is sede only when the trámite declares
// w2.alicante.es and outside otherwise; every path of bpm.alicante.es is
// identification except the observed tramitador page
// /OAC/TramitadorExt.jsp with a non-empty h session parameter (the entry URL
// without h redirects straight to Cl@ve/AutoFirma), which is sede only when
// the trámite declares bpm.alicante.es and outside otherwise; anything that
// is neither is outside and stops the session.
const (
	URLIdentification URLVerdict = "identification"
	URLSede           URLVerdict = "sede"
	URLOutside        URLVerdict = "outside"
)

// ButtonKind classifies a button label before it can be pressed.
type ButtonKind string

// Button kinds. A signature button is never pressed, not even with --confirm;
// a presenting button demands --confirm; the rest only navigates.
const (
	ButtonNavigation ButtonKind = "navigation"
	ButtonPresenting ButtonKind = "presenting"
	ButtonSignature  ButtonKind = "signature"
)

// Session lifetime: 20 minutes by default, accepted between 5 and 60
// (ARRANQUE §5.5, safeguard 7).
const (
	DefaultSessionMinutes = 20
	MinSessionMinutes     = 5
	MaxSessionMinutes     = 60
)

// redactedMarker replaces a connection URL that cannot be reduced to its
// scheme and host.
const redactedMarker = "(oculta)"

// The identification side of the policy: the citizen platform w2.alicante.es
// (the entry screen and every other path except the observed sports subtree
// /ciudadano/deportes/…, DEP-08), the OAC tramitador bpm.alicante.es (the
// clean entry URL redirects to identification; only the observed
// /OAC/TramitadorExt.jsp with a non-empty h session parameter is the
// authenticated sede page, TRAMITA-05), the Cl@ve and FNMT hosts, any host or
// path that names eIDAS or AutoFirma, and the loopback hosts where AutoFirma
// signs locally.
const (
	w2Host           = "w2.alicante.es"
	w2SportsPath     = "/ciudadano/deportes/"
	bpmHost          = "bpm.alicante.es"
	bpmTramitadorJSP = "/OAC/TramitadorExt.jsp"
)

var (
	identificationSuffixes = []string{"clave.gob.es", "fnmt.gob.es", "fnmt.es"}
	identificationMarkers  = []string{"eidas", "autofirma"}
	loopbackHosts          = []string{"localhost", "127.0.0.1", "::1"}
)

// forbiddenFieldTerms are the P-13 rule 2 terms, Spanish and Valencian, one
// source for both the matching (tokenized below) and the plan output.
var forbiddenFieldTerms = []string{
	"contraseña", "contrasenya", "clau d'accés", "password", "passwd",
	"PIN", "PUK", "OTP",
	"código de verificación", "codi de verificació",
	"código SMS", "codi SMS",
	"tarjeta", "targeta", "CVV", "CVC", "IBAN",
	"cuenta bancaria", "compte bancari",
}

// signatureButtonTerms are the P-13 rule 3 labels: the ones the spec names
// plus their Valencian and inflected forms.
var signatureButtonTerms = []string{
	"Firmar", "Signar", "Firma", "Signatura", "Firma electrónica",
	"Signatura electrònica", "AutoFirma", "Cl@ve Firma", "Signature", "Sign",
}

// presentingButtonTerms are the P-13 rule 4 labels, Spanish and Valencian,
// with the noun and gerund forms of the same act so a "Realizar el pago" or an
// "Enviando" button cannot slip past --confirm.
var presentingButtonTerms = []string{
	"enviar", "presentar", "registrar", "solicitar", "sol·licitar",
	"confirmar", "finalizar", "finalitzar", "tramitar", "pagar",
	"aceptar", "acceptar",
	"pago", "pagament", "envío", "envio", "enviando", "enviament",
	"presentación", "presentacio", "solicitud", "sollicitud",
	"confirmación", "confirmacio", "finalización", "finalitzacio",
	"tramitación", "tramitacio", "aceptación", "acceptacio",
}

// Forbidden autocomplete values, by the HTML autofill vocabulary: passwords,
// one-time codes and the whole card family (`cc-*`).
var forbiddenAutocompletes = []string{"current-password", "new-password", "one-time-code"}

const forbiddenAutocompletePrefix = "cc-"

// safeguards are the ten rules of ARRANQUE §5.5, one sentence each, in the
// order the spec lists them.
var safeguards = []string{
	"1. En dominios de identificación no se lee el DOM, no se escribe y no se hacen capturas.",
	"2. Nunca se escribe en campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN, aunque el agente lo pida (se detectan por tipo, nombre, etiqueta y autocomplete).",
	"3. Nunca se pulsan botones de firma (Firmar, AutoFirma, Cl@ve Firma, Sign).",
	"4. Los botones que presentan (enviar, presentar, registrar, solicitar, confirmar, finalizar, tramitar, pagar, aceptar) exigen --confirm. Sin él: código 2 confirmation_required y una captura de lo que se va a presentar para enseñarla.",
	"5. Adjuntar archivos lo hace la persona en la ventana.",
	"6. Fuera de los dominios de la sede del trámite, la sesión pasa a outside y no hace nada más.",
	"7. La URL de conexión del navegador (en Browserbase lleva una clave) nunca sale en la salida: vive en un fichero 0600 que close borra con el perfil y las capturas. Una sesión caducada (20 minutos por defecto, de 5 a 60) se cierra sola.",
	"8. Los campos del formulario no están escritos a mano: se leen en vivo (etiqueta, tipo, opciones, obligatorio), porque detrás de Cl@ve no se puede mirar sin identificarse y las sedes cambian.",
	"9. Una acción por comando, sin bucles ni reintentos de clic. Si un clic no cambia la página, se dice y se para.",
	"10. Sin navegador disponible: código 6 browser_unavailable y el handoff, que siempre funciona.",
}

// tokenized patterns, built once from the term lists so the displayed list
// and the matcher can never drift apart.
var (
	forbiddenPatterns  = tokenizeAll(forbiddenFieldTerms)
	signaturePatterns  = tokenizeAll(signatureButtonTerms)
	presentingPatterns = tokenizeAll(presentingButtonTerms)
)

// Safeguards returns a copy of the ten safeguard sentences of ARRANQUE §5.5.
func Safeguards() []string { return append([]string(nil), safeguards...) }

// IdentificationDomains returns a copy of the descriptive rules that make a
// page an identification page: suffixes, markers, w2.alicante.es (every path
// except the observed sports subtree /ciudadano/deportes/, which is sede only
// when the trámite declares w2.alicante.es), bpm.alicante.es (every path
// except /OAC/TramitadorExt.jsp with a non-empty h session parameter, which
// is sede only when the trámite declares bpm.alicante.es) and the loopback
// hosts when the path names AutoFirma (the local signing service); a loopback
// that is not AutoFirma is the sede of the trámite if the trámite declares
// it, outside otherwise.
func IdentificationDomains() []string {
	out := make([]string, 0, len(identificationSuffixes)+len(identificationMarkers)+len(loopbackHosts)+3)
	out = append(out, identificationSuffixes...)
	for _, m := range identificationMarkers {
		out = append(out, "*"+m+"*")
	}
	out = append(out, w2Host+" (todo camino salvo el subárbol "+w2SportsPath+", que solo es sede si el trámite declara w2.alicante.es)")
	out = append(out, bpmHost+" (todo camino salvo "+bpmTramitadorJSP+" con el parámetro h no vacío, que solo es sede si el trámite declara bpm.alicante.es)")
	out = append(out, "loopback (localhost, 127.0.0.1, ::1) solo con una ruta que nombra AutoFirma (afirma)")
	return out
}

// SignatureButtons returns a copy of the signature button labels.
func SignatureButtons() []string { return append([]string(nil), signatureButtonTerms...) }

// PresentingButtons returns a copy of the presenting button labels.
func PresentingButtons() []string { return append([]string(nil), presentingButtonTerms...) }

// ForbiddenFieldTerms returns a copy of the forbidden field terms.
func ForbiddenFieldTerms() []string { return append([]string(nil), forbiddenFieldTerms...) }

// ClassifyURL decides what a page is for the policy. Anything that is not an
// identification page or a page of the trámite's sede is outside.
func ClassifyURL(rawURL string, sedeDomains []string) URLVerdict {
	trimmed := strings.TrimSpace(rawURL)
	u, err := url.Parse(trimmed)
	if err != nil || u == nil || u.Scheme == "" || u.Hostname() == "" {
		if isMalformedBPMURL(trimmed) {
			return URLIdentification
		}
		return URLOutside
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return URLOutside
	}
	host := normalizeHost(u.Hostname())
	if host == "" {
		return URLOutside
	}
	if isIdentification(host, u.Path, u.EscapedPath(), u.RawQuery) {
		return URLIdentification
	}
	if matchesSede(host, sedeDomains) {
		return URLSede
	}
	return URLOutside
}

// GuardRead rejects reading the DOM on identification and outside pages.
func GuardRead(rawURL string, sedeDomains []string) error {
	return guardURL(rawURL, sedeDomains)
}

// GuardShot rejects screenshots on identification and outside pages.
func GuardShot(rawURL string, sedeDomains []string) error {
	return guardURL(rawURL, sedeDomains)
}

// GuardWrite checks the page and then every field against rule 2 and rule 5
// of the safeguards. There is no override: the forbidden fields are the
// person's to fill in the window, never the agent's.
func GuardWrite(rawURL string, sedeDomains []string, fields ...Field) error {
	if err := guardURL(rawURL, sedeDomains); err != nil {
		return err
	}
	for _, f := range fields {
		if err := CheckField(f); err != nil {
			return err
		}
	}
	return nil
}

// GuardClick checks the page and then the button against rule 3 and rule 4:
// signature buttons are never pressed, presenting buttons demand confirm.
func GuardClick(rawURL string, sedeDomains []string, label string, confirm bool) error {
	if err := guardURL(rawURL, sedeDomains); err != nil {
		return err
	}
	switch ClassifyButton(label) {
	case ButtonSignature:
		return errs.Newf(errs.TypeSignatureButton,
			"El botón «%s» es de firma: no lo pulsa el CLI nunca; firma tú en la ventana.",
			strings.TrimSpace(label))
	case ButtonPresenting:
		if !confirm {
			return errs.Newf(errs.TypeConfirmationRequired,
				"El botón «%s» presenta el trámite: sin --confirm no se pulsa. Revisa la captura de lo que se va a presentar y repite con --confirm.",
				strings.TrimSpace(label))
		}
	}
	return nil
}

// Field is what the live page says about an input (rule 8): the policy never
// hardcodes form fields, it only judges the ones read from the DOM. Ref is an
// opaque handle of the caller and is not inspected here.
type Field struct {
	Ref          string
	Type         string
	Name         string
	Label        string
	Autocomplete string
}

// CheckField rejects the forbidden fields of rule 2 (by type, name, label and
// autocomplete) and the file inputs of rule 5. The message names the field
// but never carries a value.
func CheckField(f Field) error {
	label := strings.TrimSpace(f.Label)
	if label == "" {
		label = strings.TrimSpace(f.Name)
	}
	if label == "" {
		label = "(sin etiqueta)"
	}
	if fieldForbidden(f) {
		return errs.Newf(errs.TypeForbiddenField,
			"El campo «%s» no se puede rellenar: los campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN los escribe la persona en la ventana.",
			label)
	}
	if strings.EqualFold(strings.TrimSpace(f.Type), "file") {
		return errs.Newf(errs.TypePersonActionRequired,
			"El campo «%s» es de adjuntar archivos: los adjuntos los pone la persona en la ventana.",
			label)
	}
	return nil
}

// ClassifyButton classifies a button label: signature first (a "Firmar y
// presentar" button is a signature button), then presenting, else navigation.
func ClassifyButton(label string) ButtonKind {
	tokens := tokenize(label)
	if matchesAny(tokens, signaturePatterns) {
		return ButtonSignature
	}
	if matchesAny(tokens, presentingPatterns) {
		return ButtonPresenting
	}
	return ButtonNavigation
}

// SessionTTL resolves the session lifetime: minutes == 0 means the default 20,
// and anything outside 5..60 is a usage error.
func SessionTTL(minutes int) (time.Duration, error) {
	if minutes == 0 {
		return DefaultSessionMinutes * time.Minute, nil
	}
	if minutes < MinSessionMinutes || minutes > MaxSessionMinutes {
		return 0, errs.Newf(errs.TypeUsage,
			"La caducidad de la sesión son %d minutos por defecto, entre %d y %d; %d no vale.",
			DefaultSessionMinutes, MinSessionMinutes, MaxSessionMinutes, minutes)
	}
	return time.Duration(minutes) * time.Minute, nil
}

// RedactConnectionURL keeps the scheme and host of a browser connection URL
// and drops userinfo, path, query and fragment: in Browserbase the query
// carries the key, and the connection URL never goes out in the output
// (safeguard 7). Anything that cannot be reduced to scheme and host becomes
// the marker (oculta).
func RedactConnectionURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil || u.Scheme == "" || u.Host == "" {
		return redactedMarker
	}
	return u.Scheme + "://" + u.Host
}

// Tokenize folds and splits a label or a URL path the way every matcher of
// the policy does: lowercase, accents folded to their plain forms, the
// Valencian middle dot joined ("sol·licitar" reads "sollicitar"), combining
// marks dropped, and split on anything that is not a letter. Matching is by
// whole words, never by accident inside another word. It is exported so the
// phase rule of internal/browser shares the exact same tokenizer instead of
// re-implementing it (and drifting away from it).
func Tokenize(s string) []string { return tokenize(s) }

// urlPattern matches a ws://, wss://, http:// or https:// URL inside
// arbitrary text: from the scheme up to the first character that prose or an
// error message typically puts after a URL (whitespace, quotes, brackets or
// punctuation). Cutting early is the conservative side: everything from the
// scheme to the cut (path and query, where the token lives) is replaced.
var urlPattern = regexp.MustCompile(`(?i)\b(?:wss?|https?)://[^\s"'<>\[\](){},;]+`)

// RedactURLs replaces every ws://, wss://, http:// or https:// URL found
// inside arbitrary text with the same scheme and host redaction as
// RedactConnectionURL: userinfo, path, query and fragment are dropped, and a
// URL that cannot be reduced to scheme and host becomes (oculta). It is for
// diagnostics built from an error (a cdp dial failure, a browser start
// failure): the text may reach stderr, the connection URL never does
// (safeguard 7).
func RedactURLs(text string) string {
	return urlPattern.ReplaceAllStringFunc(text, RedactConnectionURL)
}

// Phase is the phase `status` reports for a session (ARRANQUE §5.5).
type Phase string

// The six phases of `status`.
const (
	PhaseIdentification Phase = "identification"
	PhaseForm           Phase = "form"
	PhaseSignature      Phase = "signature"
	PhaseReceipt        Phase = "receipt"
	PhasePage           Phase = "page"
	PhaseOutside        Phase = "outside"
)

// PhaseInfo is what a phase means for the person and for the CLI.
type PhaseInfo struct {
	Phase            Phase
	Next             string
	MessageForPerson string
	MayReadDOM       bool
	MayWrite         bool
	MayShot          bool
}

var phaseInfos = map[Phase]PhaseInfo{
	PhaseIdentification: {
		Phase:            PhaseIdentification,
		Next:             "La persona se identifica en la ventana (Cl@ve, certificado o AutoFirma); el CLI no lee, no escribe y no hace capturas.",
		MessageForPerson: "Identifícate tú en la ventana con Cl@ve, certificado o AutoFirma. Mientras te identificas no miro ni escribo nada.",
	},
	PhaseForm: {
		Phase:            PhaseForm,
		Next:             "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
		MessageForPerson: "Ya estás identificado. Dime qué datos pongo en cada campo o rellénalos tú; los campos se leen de la página y no se guardan.",
		MayReadDOM:       true,
		MayWrite:         true,
		MayShot:          true,
	},
	PhaseSignature: {
		Phase:            PhaseSignature,
		Next:             "La persona firma en la ventana; el CLI nunca pulsa un botón de firma.",
		MessageForPerson: "Te toca firmar a ti en la ventana. Yo no pulso botones de firma.",
		MayReadDOM:       true,
		MayShot:          true,
	},
	PhaseReceipt: {
		Phase:            PhaseReceipt,
		Next:             "El trámite está presentado; guarda el justificante que muestra la ventana.",
		MessageForPerson: "Ya está presentado. Guárdate el justificante que muestra la ventana.",
		MayReadDOM:       true,
		MayShot:          true,
	},
	PhasePage: {
		Phase:            PhasePage,
		Next:             "Esta página de la sede no tiene formulario: se lee y se para aquí.",
		MessageForPerson: "Esta página de la sede no tiene formulario; aquí solo se lee.",
		MayReadDOM:       true,
		MayShot:          true,
	},
	PhaseOutside: {
		Phase:            PhaseOutside,
		Next:             "La página está fuera de los dominios de la sede del trámite: la sesión pasa a outside y no se hace nada más.",
		MessageForPerson: "El navegador se ha ido a otra web. Paro aquí y te pregunto antes de hacer nada más.",
	},
}

// Phases returns the six phases of `status` in the order of ARRANQUE §5.5.
func Phases() []Phase {
	return []Phase{
		PhaseIdentification, PhaseForm, PhaseSignature,
		PhaseReceipt, PhasePage, PhaseOutside,
	}
}

// Info returns the meaning of a phase; an unknown phase behaves like outside
// (nothing allowed), never like a phase where the CLI could act.
func Info(p Phase) PhaseInfo {
	if info, ok := phaseInfos[p]; ok {
		return info
	}
	return phaseInfos[PhaseOutside]
}

// guardURL applies the page verdict: identification is the person's, outside
// stops the session.
func guardURL(rawURL string, sedeDomains []string) error {
	switch ClassifyURL(rawURL, sedeDomains) {
	case URLIdentification:
		return errs.New(errs.TypePersonActionRequired,
			"La página es un dominio de identificación (Cl@ve, eIDAS, FNMT, AutoFirma): identifícate o firma tú en la ventana. Aquí no se lee, no se escribe y no se hacen capturas.")
	case URLOutside:
		return errs.New(errs.TypeOutsideSede,
			"La página está fuera de los dominios de la sede de este trámite: la sesión pasa a outside y no se hace nada más.")
	}
	return nil
}

// normalizeHost lowercases a host and drops a trailing dot.
func normalizeHost(host string) string {
	h := strings.ToLower(strings.TrimSpace(host))
	return strings.TrimSuffix(h, ".")
}

// isIdentification reports whether a host (and path) is an identification
// page. The rule is deliberately conservative: anything that names a signing
// tool or an identity provider is identification even if it sits on a sede
// domain. Every path of w2.alicante.es is identification except the observed
// sports subtree /ciudadano/deportes/… (DEP-08): that subtree is not
// identification by itself, so it falls through to the sede rule and is sede
// only when the trámite declares w2.alicante.es, outside otherwise. The
// exception is by path segment: /ciudadano/deportes bare and
// /ciudadano/deportes-fake/ stay identification. Traversal and encoded
// segments never enter the sports subtree (JD-A-002): the path is cleaned
// before the prefix test and any path with dot segments or encoded dots,
// slashes or backslashes stays identification. Every path of bpm.alicante.es
// is identification except the observed tramitador page
// /OAC/TramitadorExt.jsp carrying a non-empty h session parameter (TRAMITA-05,
// L2/L4): the clean entry URL without h redirects straight to Cl@ve/AutoFirma,
// so it is identification; with h it falls through to the sede rule (sede
// only when the trámite declares bpm.alicante.es, outside otherwise). Any
// other bpm path — the raw and escaped paths must be exactly
// /OAC/TramitadorExt.jsp, so a trailing or doubled slash, another case or any
// encoded or backslash variant is another path (JD-A-002) —, a malformed
// query, dot segments or encoded dots, slashes or backslashes stay
// identification. The identification markers
// (eidas, autofirma) apply to the host and to the lowercased path, for every
// host: "autofirma" in a path is the local signing service even on a loopback
// or a sede domain that serves it, and also inside the sports subtree. A
// loopback host is identification also when its path names AutoFirma (the
// local signing service, substring "afirma"); a loopback that is not
// AutoFirma belongs to the sede when the trámite declares it and is outside
// otherwise (TRAMITA-02, L3).
func isIdentification(host, rawPath, escapedPath, rawQuery string) bool {
	lp := strings.ToLower(rawPath)
	if host == bpmHost && !isBPMTramitadorPage(rawPath, escapedPath, rawQuery) {
		return true
	}
	if host == w2Host && !isW2SportsPath(lp, strings.ToLower(escapedPath)) {
		return true
	}
	for _, suffix := range identificationSuffixes {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	for _, marker := range identificationMarkers {
		if strings.Contains(host, marker) || strings.Contains(lp, marker) {
			return true
		}
	}
	for _, lb := range loopbackHosts {
		if host == lb && strings.Contains(lp, "afirma") {
			return true
		}
	}
	return false
}

// isBPMTramitadorPage reports whether a URL of bpm.alicante.es is the
// observed authenticated tramitador page: the path exactly
// /OAC/TramitadorExt.jsp and a query with a non-empty h parameter. The test is
// strict (JD-A-002): both the raw path and its escaped form must be exactly
// that path, so a trailing or doubled slash, another case, a backslash, dot
// segments or any percent-encoded spelling of it are never the tramitador
// page (path.Clean accepted the first three) and stay identification; a
// malformed query (an invalid escape or an unescaped semicolon, which
// url.ParseQuery refuses) is not the page either, so that stays identification
// too.
func isBPMTramitadorPage(rawPath, escapedPath, rawQuery string) bool {
	if rawPath != bpmTramitadorJSP || escapedPath != bpmTramitadorJSP {
		return false
	}
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return false
	}
	return strings.TrimSpace(values.Get("h")) != ""
}

// isMalformedBPMURL reports whether a URL that url.Parse refused still names
// the bpm.alicante.es host with an http(s) scheme: a malformed URL of the
// tramitador host stays identification instead of falling to outside. Only
// the bpm host gets this fallback: a malformed URL of w2.alicante.es or of any
// other host is outside, and the asymmetry is safe on both sides, because
// outside refuses every read, write, click and capture exactly like
// identification does (guardURL): no page is touched either way.
func isMalformedBPMURL(raw string) bool {
	lower := strings.ToLower(strings.TrimSpace(raw))
	var rest string
	switch {
	case strings.HasPrefix(lower, "https://"):
		rest = lower[len("https://"):]
	case strings.HasPrefix(lower, "http://"):
		rest = lower[len("http://"):]
	default:
		return false
	}
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		rest = rest[:i]
	}
	if at := strings.LastIndex(rest, "@"); at >= 0 {
		rest = rest[at+1:]
	}
	if rest == "" || strings.HasPrefix(rest, "[") {
		return false
	}
	if i := strings.LastIndex(rest, ":"); i >= 0 {
		rest = rest[:i]
	}
	return normalizeHost(rest) == bpmHost
}

// isW2SportsPath reports whether a path of w2.alicante.es is the observed
// sports subtree /ciudadano/deportes/… (DEP-08). The test is conservative
// (JD-A-002): a path with dot segments, or whose escaped form carries an
// encoded dot, slash or backslash, is never the sports subtree, so it stays
// identification. Otherwise the cleaned path decides, keeping the boundary:
// /ciudadano/deportes bare is identification and only /ciudadano/deportes/ or
// a path under it is the sports subtree.
func isW2SportsPath(lp, escapedPath string) bool {
	if strings.ContainsRune(escapedPath, '\\') {
		return false
	}
	for _, enc := range []string{"%2e", "%2f", "%5c"} {
		if strings.Contains(escapedPath, enc) {
			return false
		}
	}
	if hasDotSegments(lp) {
		return false
	}
	cleaned := path.Clean(lp)
	if strings.HasPrefix(cleaned, w2SportsPath) {
		return true
	}
	return cleaned == strings.TrimSuffix(w2SportsPath, "/") && strings.HasSuffix(lp, "/")
}

// hasDotSegments reports whether a slash-separated path carries a "." or
// ".." segment.
func hasDotSegments(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." {
			return true
		}
	}
	return false
}

// matchesSede reports whether the host belongs to one of the trámite's sede
// domains. An entry may be a bare domain, a host with port, a URL or a
// dot-prefixed domain; it matches exactly or as a subdomain, never as a
// string prefix (bpm.alicante.es.evil.example is not bpm.alicante.es).
func matchesSede(host string, sedeDomains []string) bool {
	for _, raw := range sedeDomains {
		d := strings.ToLower(strings.TrimSpace(raw))
		if d == "" {
			continue
		}
		if strings.Contains(d, "://") {
			u, err := url.Parse(d)
			if err != nil || u.Hostname() == "" {
				continue
			}
			d = u.Hostname()
		}
		if i := strings.IndexAny(d, ":/"); i >= 0 {
			d = d[:i]
		}
		d = strings.TrimSuffix(strings.TrimPrefix(d, "."), ".")
		if d == "" {
			continue
		}
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

// fieldForbidden applies rule 2 to the four signals of a field: type, name,
// label and autocomplete.
func fieldForbidden(f Field) bool {
	if strings.EqualFold(strings.TrimSpace(f.Type), "password") {
		return true
	}
	ac := strings.ToLower(strings.TrimSpace(f.Autocomplete))
	if ac != "" {
		for _, bad := range forbiddenAutocompletes {
			if ac == bad {
				return true
			}
		}
		if strings.HasPrefix(ac, forbiddenAutocompletePrefix) {
			return true
		}
	}
	if matchesAny(tokenize(f.Name), forbiddenPatterns) {
		return true
	}
	if matchesAny(tokenize(f.Label), forbiddenPatterns) {
		return true
	}
	return false
}

// tokenizeAll tokenizes every term of a list.
func tokenizeAll(terms []string) [][]string {
	out := make([][]string, 0, len(terms))
	for _, term := range terms {
		if tokens := tokenize(term); len(tokens) > 0 {
			out = append(out, tokens)
		}
	}
	return out
}

// matchesAny reports whether any pattern occurs in the token list.
func matchesAny(tokens []string, patterns [][]string) bool {
	for _, pattern := range patterns {
		if containsPattern(tokens, pattern) {
			return true
		}
	}
	return false
}

// containsPattern reports whether pattern occurs as a contiguous subsequence
// of tokens.
func containsPattern(tokens, pattern []string) bool {
	if len(pattern) == 0 || len(tokens) < len(pattern) {
		return false
	}
	for i := 0; i+len(pattern) <= len(tokens); i++ {
		if matchAt(tokens[i:], pattern) {
			return true
		}
	}
	return false
}

func matchAt(tokens, pattern []string) bool {
	for i, p := range pattern {
		if tokens[i] != p {
			return false
		}
	}
	return true
}

// tokenize folds a label (lowercase, accents dropped, the Valencian middle
// dot joined so "sol·licitar" reads "sollicitar") and splits it on anything
// that is not a letter, so matching is by whole words and never by accident
// inside another word.
func tokenize(s string) []string {
	var tokens []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			tokens = append(tokens, b.String())
			b.Reset()
		}
	}
	for _, r := range strings.ToLower(s) {
		if r == '·' || r == '•' {
			// The Valencian middle dot joins the word: sol·licitar.
			continue
		}
		if unicode.Is(unicode.Mn, r) {
			// Combining marks (a decomposed ñ or ò) belong to the letter
			// before them: dropping them keeps "Contra" + n + U+0303 + "a"
			// as one token, contrasena.
			continue
		}
		if folded, ok := foldAccent(r); ok {
			r = folded
		}
		if unicode.IsLetter(r) {
			b.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return tokens
}

// foldAccent maps the accented letters of Spanish, Valencian and Catalan to
// their plain forms; ok is false for any other rune.
func foldAccent(r rune) (rune, bool) {
	switch r {
	case 'à', 'á', 'â', 'ä', 'ã', 'å':
		return 'a', true
	case 'è', 'é', 'ê', 'ë':
		return 'e', true
	case 'ì', 'í', 'î', 'ï':
		return 'i', true
	case 'ò', 'ó', 'ô', 'ö', 'õ':
		return 'o', true
	case 'ù', 'ú', 'û', 'ü':
		return 'u', true
	case 'ç':
		return 'c', true
	case 'ñ':
		return 'n', true
	}
	return r, false
}
