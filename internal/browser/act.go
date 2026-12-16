package browser

// The action side of the session: fill, click and screenshot. Every action
// goes through the guards of internal/tramitar first (GuardWrite, GuardClick,
// GuardShot), never through a copy of the lists: the policy is the single
// owner of what may be written, pressed and captured.
import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/tramitar"
)

// clickSettleTimeout bounds the wait after a click for the page to be ready
// again; it never retries the click.
const clickSettleTimeout = 5 * time.Second

// Fill writes value into the field with the given ref, after the policy
// allows the page and the field (GuardWrite with the live Field: rule 2 and
// rule 5 of the safeguards; the forbidden fields are the person's, and the
// file inputs too). The ref is the opaque handle of the last live read: Fill
// re-reads the fields first, so the write always lands on what the page says
// now, and fails when the ref no longer exists.
func (s *Session) Fill(ref string, value string) error {
	if err := s.alive(); err != nil {
		return err
	}
	if strings.TrimSpace(ref) == "" {
		return errs.New(errs.TypeUsage, "Falta el campo que hay que rellenar: lee los campos de la página y usa su ref.")
	}
	url, err := s.CurrentURL()
	if err != nil {
		return err
	}
	fields, err := s.Fields()
	if err != nil {
		return err
	}
	index := -1
	var live Field
	for i, f := range fields {
		if f.Ref == ref {
			index, live = i, f
			break
		}
	}
	if index < 0 {
		return errs.New(errs.TypeNotFound,
			"No hay ningún campo con ese ref en la página: lee los campos de nuevo con la sesión y usa su ref.")
	}
	if err := tramitar.GuardWrite(url, s.sede, tramitar.Field{
		Ref:          live.Ref,
		Type:         live.Type,
		Name:         live.Name,
		Label:        live.Label,
		Autocomplete: live.Autocomplete,
	}); err != nil {
		return err
	}
	if _, err := runJS[string](s.ctx, fillJS(index, value)); err != nil {
		return s.browserGone(err)
	}
	return nil
}

// fillJS writes the value into the element at index of the editable list and
// fires the input and change events, like a person's typing. The value
// travels JSON-encoded, never by string concatenation.
func fillJS(index int, value string) string {
	encoded, _ := json.Marshal(value)
	return fmt.Sprintf(`(() => {
  const els = [...document.querySelectorAll('input,select,textarea')]
    .filter(el => !el.disabled && (el.getAttribute('type') || '').toLowerCase() !== 'hidden');
  const el = els[%d];
  if (!el) throw new Error('field gone');
  el.focus();
  el.value = %s;
  el.dispatchEvent(new Event('input', {bubbles: true}));
  el.dispatchEvent(new Event('change', {bubbles: true}));
  return String(el.value.length);
})()`, index, string(encoded))
}

// Click presses the button whose label matches, after the policy allows the
// page and the button (GuardClick: signature buttons are never pressed,
// presenting buttons demand --confirm). Without a matching visible button it
// is not_found.
func (s *Session) Click(label string, confirm bool) error {
	if err := s.alive(); err != nil {
		return err
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return errs.New(errs.TypeUsage, "Falta el botón que hay que pulsar: lee los botones de la página y usa su texto.")
	}
	url, err := s.CurrentURL()
	if err != nil {
		return err
	}
	if err := tramitar.GuardClick(url, s.sede, label, confirm); err != nil {
		return err
	}
	buttons, err := s.Buttons()
	if err != nil {
		return err
	}
	index := -1
	for i, b := range buttons {
		if strings.EqualFold(strings.TrimSpace(b.Label), label) {
			index = i
			break
		}
	}
	if index < 0 {
		return errs.Newf(errs.TypeNotFound,
			"No hay ningún botón «%s» visible en la página: lee los botones de nuevo con la sesión.", label)
	}
	if _, err := runJS[bool](s.ctx, clickJS(index)); err != nil {
		return s.browserGone(err)
	}
	// One action per command (safeguard 9): the click is pressed once and
	// the session waits, bounded, for the page to be ready again, so the
	// caller reads the phase of the new page. A navigation that does not
	// settle is not retried: the caller sees the old phase and stops.
	waitCtx, waitCancel := context.WithTimeout(s.ctx, clickSettleTimeout)
	defer waitCancel()
	_, _ = runJS[bool](waitCtx, `(() => document.body !== null)()`)
	return nil
}

// clickJS presses the button at index of the visible button list.
func clickJS(index int) string {
	return fmt.Sprintf(`(() => {
  const els = [...document.querySelectorAll('button,input[type="submit"]')]
    .filter(el => !el.disabled && el.offsetParent !== null);
  const el = els[%d];
  if (!el) throw new Error('button gone');
  el.click();
  return true;
})()`, index)
}

// Shot saves a PNG of the page at path, after the policy allows it
// (GuardShot: nothing is captured on an identification page or outside the
// sede). The file is written 0600; the caller owns the path and the capture
// cleanup (the session record is TRAMITA-04).
func (s *Session) Shot(path string) error {
	if err := s.alive(); err != nil {
		return err
	}
	if strings.TrimSpace(path) == "" {
		return errs.New(errs.TypeUsage, "Falta el destino de la captura: indica el fichero PNG donde guardarla.")
	}
	url, err := s.CurrentURL()
	if err != nil {
		return err
	}
	if err := tramitar.GuardShot(url, s.sede); err != nil {
		return err
	}
	png, err := chromedp.Run(s.ctx, chromedp.FullScreenshot(90))
	if err != nil {
		return s.browserGone(err)
	}
	if len(png) == 0 {
		return errs.New(errs.TypeBrowserUnavailable, "El navegador no ha devuelto captura ninguna.")
	}
	if err := os.WriteFile(path, png, 0o600); err != nil {
		return errs.Newf(errs.TypeInternal, "No se ha podido guardar la captura en %s.", path)
	}
	return nil
}
