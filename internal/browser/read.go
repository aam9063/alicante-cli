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
//     a. the URL path, lowercased, names the act: "firma" or "sign" →
//     PhaseSignature; "justificante" or "receipt" → PhaseReceipt;
//     b. otherwise, any button label that tramitar.ClassifyButton calls a
//     signature button → PhaseSignature;
//     c. otherwise, the page has editable fields (input, select or textarea
//     that is not hidden and not disabled) → PhaseForm;
//     d. otherwise → PhasePage (a sede page without a form).
import (
	"context"
	"fmt"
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

// phasePathMarkers maps a lowercased URL path substring to the phase it
// names. The path is the act itself: the guard for the phase it carries is
// the policy's.
var phasePathMarkers = []struct {
	marker string
	phase  tramitar.Phase
}{
	{"firma", tramitar.PhaseSignature},
	{"sign", tramitar.PhaseSignature},
	{"justificante", tramitar.PhaseReceipt},
	{"receipt", tramitar.PhaseReceipt},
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
	path := pathOf(url)
	for _, m := range phasePathMarkers {
		if strings.Contains(path, m.marker) {
			return m.phase, nil
		}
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
// (person_action_required / outside_sede).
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
// outside page GuardRead refuses the read.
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

// fieldsJS collects the editable fields of the page: input (not hidden, not
// submit-like), select and textarea, not disabled and laid out. The label is
// the one the person reads: the bound label element, else aria-label, else
// the placeholder, else the name.
func fieldsJS() string {
	return `(() => {
  const els = [...document.querySelectorAll('input,select,textarea')]
    .filter(el => {
      if (el.disabled) return false;
      const t = (el.getAttribute('type') || (el.tagName === 'INPUT' ? 'text' : '')).toLowerCase();
      if (['hidden', 'submit', 'button', 'image', 'reset'].includes(t)) return false;
      return el.offsetParent !== null || el.tagName === 'SELECT';
    });
  return els.map(el => {
    let label = '';
    if (el.id) {
      const lab = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
      if (lab) label = lab.textContent.trim();
    }
    if (!label) label = (el.getAttribute('aria-label') || '').trim();
    if (!label) label = (el.getAttribute('placeholder') || '').trim();
    if (!label) label = el.name || '';
    const opts = el.tagName === 'SELECT'
      ? [...el.querySelectorAll('option')].map(o => o.textContent.trim()).filter(t => t !== '')
      : [];
    return {
      tag: el.tagName.toLowerCase(),
      type: (el.getAttribute('type') || '').toLowerCase(),
      name: el.name || '',
      label: label,
      autocomplete: el.getAttribute('autocomplete') || '',
      required: el.required === true,
      options: opts
    };
  });
})()`
}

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

// runJS evaluates one script and decodes its returned value into T. The
// script must always return a value of the shape T (the field and button
// scripts return arrays, the fill script a string, the click script a
// boolean).
func runJS[T any](ctx context.Context, script string) (T, error) {
	return chromedp.Run(ctx, chromedp.Evaluate[T](script))
}

// pathOf returns the lowercased path of a URL, for the phase markers; a URL
// that does not parse has no path.
func pathOf(raw string) string {
	// The policy already classified this URL once; the second parse is
	// pure and keeps the marker rule honest for paths with %-escapes.
	return strings.ToLower(strings.SplitN(raw, "?", 2)[0])
}
