package browser

// The read side of the session: phase, fields and buttons, all of them read
// live from the page (safeguard 8 of ARRANQUE §5.5: the fields are never
// hardcoded, they are read from the DOM because the sedes change and behind
// Cl@ve nothing may be looked at without identifying).
//
// The phase rule (Phase) is, in order:
//
//  1. The URL verdict of the policy decides first, without reading anything:
//     an identification page (tramitar.ClassifyURL → URLIdentification) is
//     PhaseIdentification and an outside page is PhaseOutside; on both the
//     guards below refuse every further action.
//  2. On a sede page the DOM is read (GuardRead passes there by definition,
//     and it is called anyway: the policy owns the decision), and the phase
//     derives from the page, in this order:
//     a. the URL path, lowercased and stripped of query and fragment, names the act
//     (JD-A-004): a whole token of the policy's tokenizer (tramitar.Tokenize)
//     from {firma, firmar, signar, signatura, sign} → PhaseSignature; from
//     {justificante, justificant, resguardo, receipt} → PhaseReceipt. Whole
//     tokens, never substrings: "/confirmacion" and "/asignacion" contain
//     neither a whole "firma" nor a whole "sign" token, so they are
//     ordinary sede pages;
//     b. otherwise, any button label that tramitar.ClassifyButton calls a
//     signature button → PhaseSignature;
//     c. otherwise, on a session whose trámite declares a signature
//     (NeedsSignature, JD-A-004), the observed signature markers of the page
//     (document title or visible text matching «Firma con sello de órgano»
//     or «Firmado N de M», sent to Go only as booleans, never page text,
//     TRAMITA-05 L2/L4) → PhaseSignature, even when the URL carries no
//     signature token and the button is «Siguiente». On any other session the
//     markers are not probed at all, so a page whose text happens to carry
//     those words stays the ordinary page it is;
//     d. otherwise, the page has editable fields (input, select or textarea
//     that is not hidden and not disabled) → PhaseForm;
//     e. otherwise → PhasePage (a sede page without a form).
import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/chromedp/chromedp"

	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// Field is what the live page says about an input, for the caller and for the
// policy: Ref is an opaque handle of this package (position of the element
// among the editable fields of the current page, "f0", "f1", ...), Type, Name
// and Autocomplete go to tramitar.CheckField through GuardWrite, and Options
// and Required describe select elements and the HTML required attribute.
type Field struct {
	Ref          string   `json:"ref"`
	Tag          string   `json:"tag"`
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	Label        string   `json:"label"`
	Autocomplete string   `json:"autocomplete"`
	Required     bool     `json:"required"`
	Options      []string `json:"options,omitempty"`
}

// Button is a visible button or submit input of the page; Label is what the
// person sees and what GuardClick judges.
type Button struct {
	Label string `json:"label"`
	Ref   string `json:"ref"`
}

// phasePathTokens maps the tokens of the lowercased URL path (folded and
// split by the policy's tokenizer, shared through tramitar.Tokenize) to the
// phase they name. The path is the act itself: the guard for the phase it
// carries is the policy's.
var phasePathTokens = []struct {
	tokens []string
	phase  tramitar.Phase
}{
	{[]string{"firma", "firmar", "signar", "signatura", "sign"}, tramitar.PhaseSignature},
	{[]string{"justificante", "justificant", "resguardo", "receipt"}, tramitar.PhaseReceipt},
}

// phaseFromPath applies the path rule of the phase: it strips the query and
// the fragment of the URL, folds and splits the lowercased path with
// tramitar.Tokenize, and reports the phase of the first whole token that
// names an act. ok is false when no token names one: the caller goes on to
// the buttons and the fields of the page.
func phaseFromPath(raw string) (tramitar.Phase, bool) {
	tokens := tramitar.Tokenize(pathOf(raw))
	for _, m := range phasePathTokens {
		for _, token := range tokens {
			for _, want := range m.tokens {
				if token == want {
					return m.phase, true
				}
			}
		}
	}
	return "", false
}

// signatureMarkers are the two observed markers of the signature page of the
// BPM tramitador (TRAMITA-05, L2/L4): «Firma con sello de órgano» and
// «Firmado N de M». Only booleans cross from the page to Go, never the page
// text (safeguard 1 and P-13).
type signatureMarkers struct {
	OrganSeal   bool `json:"organSeal"`
	SignedCount bool `json:"signedCount"`
}

// isSignature reports whether the page carries either observed marker; the
// marker page is PhaseSignature and its buttons are never pressed.
func (m signatureMarkers) isSignature() bool { return m.OrganSeal || m.SignedCount }

// signatureMarkerJS is the shared marker computation spliced into both the
// page identity probe (signatureJS) and the phase marker probe
// (signatureMarkersJS): the title and the visible text are tested against
// the two observed markers and only booleans are returned.
const signatureMarkerJS = `
  const markerText = (document.title || '') + '\n' + text;
  const organSeal = /firma con sello de [óo]rgano/i.test(markerText);
  const signedCount = /firmado\s+\d+\s+de\s+\d+/i.test(markerText);`

// signatureMarkersJS reads only the two marker booleans of the current page.
func signatureMarkersJS() string {
	return `(() => {
  const body = document.body;
  const text = body === null ? '' : (body.innerText || '');` + signatureMarkerJS + `
  return {organSeal: organSeal, signedCount: signedCount};
})()`
}

// signatureMarkers reads the observed signature markers of the current page
// live: on an identification or outside page GuardRead refuses the read, and
// the markers only mean the signature phase on a session whose trámite
// declares a signature (NeedsSignature, JD-A-004), so the callers probe them
// only there.
func (s *Session) signatureMarkers() (signatureMarkers, error) {
	if err := s.alive(); err != nil {
		return signatureMarkers{}, err
	}
	url, err := s.CurrentURL()
	if err != nil {
		return signatureMarkers{}, err
	}
	if err := tramitar.GuardRead(url, s.sede); err != nil {
		return signatureMarkers{}, err
	}
	raw, err := runJS[signatureMarkers](s.ctx, signatureMarkersJS())
	if err != nil {
		return signatureMarkers{}, s.browserGone(err)
	}
	return raw, nil
}

// Phase reports the phase of the current page. It reads the DOM only on a
// sede page: an identification or outside page is decided by the URL alone
// and nothing is read there.
func (s *Session) Phase() (tramitar.Phase, error) {
	if err := s.alive(); err != nil {
		return "", err
	}
	url, err := s.CurrentURL()
	if err != nil {
		return "", err
	}
	switch tramitar.ClassifyURL(url, s.sede) {
	case tramitar.URLIdentification:
		// Nothing is read here: the person is identifying (safeguard 1).
		return tramitar.PhaseIdentification, nil
	case tramitar.URLOutside:
		return tramitar.PhaseOutside, nil
	}
	// Sede page: the read of the DOM below is the policy's to allow.
	if err := tramitar.GuardRead(url, s.sede); err != nil {
		return "", err
	}
	phase, ok := phaseFromPath(url)
	if ok {
		return phase, nil
	}
	buttons, err := s.Buttons()
	if err != nil {
		return "", err
	}
	for _, b := range buttons {
		if tramitar.ClassifyButton(b.Label) == tramitar.ButtonSignature {
			return tramitar.PhaseSignature, nil
		}
	}
	// The observed markers only speak on a session whose trámite declares a
	// signature (JD-A-004): on any other session the probe does not run, so a
	// conflicting text can never turn an ordinary page into the signature
	// phase.
	if s.needsSignature {
		markers, err := s.signatureMarkers()
		if err != nil {
			return "", err
		}
		if markers.isSignature() {
			return tramitar.PhaseSignature, nil
		}
	}
	fields, err := s.Fields()
	if err != nil {
		return "", err
	}
	if len(fields) > 0 {
		return tramitar.PhaseForm, nil
	}
	return tramitar.PhasePage, nil
}

// Fields reads the editable fields of the current page live. On an
// identification or outside page GuardRead refuses the read
// (person_action_required / outside_sede). The URL is re-classified at the
// moment of the read (TRAMITA-04, JD-A-R2-001): the guard runs on the URL
// as it is now, not on the verdict of an instant ago.
func (s *Session) Fields() ([]Field, error) {
	if err := s.alive(); err != nil {
		return nil, err
	}
	url, err := s.CurrentURL()
	if err != nil {
		return nil, err
	}
	if err := tramitar.GuardRead(url, s.sede); err != nil {
		return nil, err
	}
	raw, err := runJS[[]domField](s.ctx, fieldsJS())
	if err != nil {
		return nil, s.browserGone(err)
	}
	out := make([]Field, 0, len(raw))
	for i, f := range raw {
		out = append(out, Field{
			Ref:          fmt.Sprintf("f%d", i),
			Tag:          f.Tag,
			Type:         f.Type,
			Name:         f.Name,
			Label:        f.Label,
			Autocomplete: f.Autocomplete,
			Required:     f.Required,
			Options:      f.Options,
		})
	}
	return out, nil
}

// Buttons reads the visible buttons of the current page (button elements and
// submit inputs), with the label the person sees. On an identification or
// outside page GuardRead refuses the read. The URL is re-classified at the
// moment of the read (TRAMITA-04, JD-A-R2-001), the same window Fields
// closes.
func (s *Session) Buttons() ([]Button, error) {
	if err := s.alive(); err != nil {
		return nil, err
	}
	url, err := s.CurrentURL()
	if err != nil {
		return nil, err
	}
	if err := tramitar.GuardRead(url, s.sede); err != nil {
		return nil, err
	}
	raw, err := runJS[[]string](s.ctx, buttonsJS())
	if err != nil {
		return nil, s.browserGone(err)
	}
	out := make([]Button, 0, len(raw))
	for i, label := range raw {
		out = append(out, Button{Label: label, Ref: fmt.Sprintf("b%d", i)})
	}
	return out, nil
}

// guardSedeRead re-classifies a URL at the moment of a DOM read
// (TRAMITA-04, JD-A-R2-001): the guards of an action ran on the URL of an
// instant ago, and a page that navigated in the sub-second window since —
// to a Cl@ve identification screen, or out of the sede — must not be read.
// The decision is the policy's own guard, so the typed error is the one it
// always answers (person_action_required for identification, outside_sede
// for outside), never a local copy of it.
func (s *Session) guardSedeRead(rawURL string) error {
	return tramitar.GuardRead(rawURL, s.sede)
}

// guardSedeReadNow reads the URL of the page as it is right now and
// re-classifies it for a DOM read: the caller evaluates no script until
// this guard passes. The fresh URL comes back for the caller's bookkeeping.
func (s *Session) guardSedeReadNow() (string, error) {
	url, err := locateURL(s.ctx)
	if err != nil {
		return "", s.browserGone(err)
	}
	if err := s.guardSedeRead(url); err != nil {
		return "", err
	}
	return url, nil
}

// domField mirrors one row of fieldsJS; the JSON keys are fixed by the script.
type domField struct {
	Tag          string   `json:"tag"`
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	Label        string   `json:"label"`
	Autocomplete string   `json:"autocomplete"`
	Required     bool     `json:"required"`
	Options      []string `json:"options"`
}

// fieldsJS collects the editable fields of the page with the shared
// collection of editableJS: Fields and Fill must judge and write exactly the
// same element list (JD-A-001).
func fieldsJS() string {
	return `(() => {
` + editableJS + `
  return editable.map(el => {
    const opts = el.tagName === 'SELECT'
      ? [...el.querySelectorAll('option')].map(o => o.textContent.trim()).filter(t => t !== '')
      : [];
    return {
      tag: el.tagName.toLowerCase(),
      type: (el.getAttribute('type') || (el.tagName === 'INPUT' ? 'text' : '')).toLowerCase(),
      name: el.name || '',
      label: labelOf(el),
      autocomplete: el.getAttribute('autocomplete') || '',
      required: el.required === true,
      options: opts
    };
  });
})()`
}

// editableJS is the element collection and the label computation that Fields
// and Fill share (JD-A-001): the same visibility check (offsetParent, so a
// display:none input is invisible to both), the same type exclusions and the
// same label fallbacks (bound label, aria-label, placeholder, name). It is
// not a valid expression on its own: fieldsJS and fillJS splice it inside
// their own IIFE.
const editableJS = `
  const editable = [...document.querySelectorAll('input,select,textarea')]
    .filter(el => {
      if (el.disabled) return false;
      const t = (el.getAttribute('type') || (el.tagName === 'INPUT' ? 'text' : '')).toLowerCase();
      if (['hidden', 'submit', 'button', 'image', 'reset'].includes(t)) return false;
      return el.offsetParent !== null || el.tagName === 'SELECT';
    });
  const labelOf = (el) => {
    let label = '';
    if (el.id) {
      const lab = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
      if (lab) label = lab.textContent.trim();
    }
    if (!label) label = (el.getAttribute('aria-label') || '').trim();
    if (!label) label = (el.getAttribute('placeholder') || '').trim();
    if (!label) label = el.name || '';
    return label;
  };`

// buttonsJS collects the visible buttons: button elements and submit inputs.
func buttonsJS() string {
	return `(() => {
  const els = [...document.querySelectorAll('button,input[type="submit"]')]
    .filter(el => !el.disabled && el.offsetParent !== null);
  return els.map(el => (el.tagName === 'BUTTON'
    ? el.textContent.trim()
    : (el.value || el.textContent || '').trim()));
})()`
}

// locateURL reads the live URL of the page over the DevTools protocol: the
// one seam every URL read of this package goes through — CurrentURL, the
// re-classification before and after the settle wait, the read-time guard —
// so a test can replace it and pin which reads the policy allows. Reading
// the URL is not a DOM read: the policy decides what may be done with it.
var locateURL = func(ctx context.Context) (string, error) {
	return chromedp.Run(ctx, chromedp.Location())
}

// evaluateJS is the seam through which every script of this package reaches
// the page (JD-A-005): Fields, Buttons, Fill, the signature probes before
// and after a click and the settle probe all evaluate through it, so a test
// can replace it and pin that, when the policy classifies the page as
// identification or outside, no script is evaluated at all. Production
// evaluates with ReturnByValue and answers the raw JSON value of the
// script.
var evaluateJS = func(ctx context.Context, script string) (json.RawMessage, error) {
	return chromedp.Run(ctx, chromedp.Evaluate[json.RawMessage](script))
}

// runJS evaluates one script through the evaluateJS seam and decodes its
// returned JSON value into T. The script must always return a value of the
// shape T (the field and button scripts return arrays, the fill script a
// string, the click script a string and the settle probe a boolean); a
// script that returns null decodes into the nil of T when T can be nil.
func runJS[T any](ctx context.Context, script string) (T, error) {
	raw, err := evaluateJS(ctx, script)
	if err != nil {
		var zero T
		return zero, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		var zero T
		return zero, fmt.Errorf("la respuesta del navegador no se puede leer: %w", err)
	}
	return out, nil
}

// pathOf returns the lowercased path of a URL, with the query and the
// fragment stripped, for the phase tokens (JD-A-004); a URL that does not
// parse has no path.
func pathOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil {
		return ""
	}
	return strings.ToLower(u.Path)
}
