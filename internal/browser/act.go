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

// terminateTimeout bounds the best-effort browser close of Terminate
// (browser.go).
const terminateTimeout = 3 * time.Second

// settleJS is the settle probe: a body-existence check so the caller reads
// the phase of the page the click navigated to. It runs only on a sede page
// (JD-A-005): on an identification or outside page no script touches the
// page at all.
const settleJS = `(() => document.body !== null)()`

// Fill writes value into the field with the given ref, after the policy
// allows the page and the field (GuardWrite with the live Field: rule 2 and
// rule 5 of the safeguards; the forbidden fields are the person's, and the
// file inputs too). On a page in signature phase — by its URL act, by a
// signature button or by the observed signature markers (TRAMITA-05, L2/L4) —
// Fill refuses ANY write with the same typed signature-button error Click
// refuses with, before any field is read or written (JD-A-001): the invariant
// is symmetric with Click. The ref is the opaque handle of the last live
// read: Fill re-reads the fields first, so the write always lands on what the
// page says now, and fails when the ref no longer exists. The fill
// re-verifies inside the page that the element at the ref's index is still
// the judged field (same tag, type, name, autocomplete and label, JD-A-001):
// if the page changed between the read and the write, nothing is written and
// a typed Spanish error says so.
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
	if err := s.refuseSignaturePage(url); err != nil {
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
	status, err := runJS[string](s.ctx, fillJS(index, live, value))
	if err != nil {
		return s.browserGone(err)
	}
	switch status {
	case "ok":
		return nil
	case "missing":
		return errs.New(errs.TypeNotFound,
			"El campo ya no está en la página: la página cambió desde la lectura; lee los campos de nuevo y usa su ref. No se ha escrito nada.")
	default:
		return errs.New(errs.TypeNotFound,
			"El campo cambió en la página desde la lectura: no se escribe sobre un campo distinto del que se leyó y se juzgó. Lee los campos de nuevo y usa su ref.")
	}
}

// fillJS writes the value into the element at index of the shared editable
// list, but only after re-verifying inside the page that the element is
// still the one Fields judged (tag, type, name, autocomplete and the label
// computed with the shared labelOf, JD-A-001). If the element is gone it
// returns "missing", if it no longer matches "mismatch": in both cases
// nothing is written. The value and the judged attributes travel
// JSON-encoded, never by string concatenation.
func fillJS(index int, judged Field, value string) string {
	encoded, _ := json.Marshal(value)
	tag, _ := json.Marshal(judged.Tag)
	typ, _ := json.Marshal(judged.Type)
	name, _ := json.Marshal(judged.Name)
	ac, _ := json.Marshal(judged.Autocomplete)
	label, _ := json.Marshal(judged.Label)
	return fmt.Sprintf(`(() => {
%s
  const el = editable[%d];
  if (!el) return 'missing';
  const t = (el.getAttribute('type') || (el.tagName === 'INPUT' ? 'text' : '')).toLowerCase();
  if (el.tagName.toLowerCase() !== %s
      || t !== %s
      || (el.name || '') !== %s
      || (el.getAttribute('autocomplete') || '') !== %s
      || labelOf(el) !== %s) {
    return 'mismatch';
  }
  el.focus();
  el.value = %s;
  el.dispatchEvent(new Event('input', {bubbles: true}));
  el.dispatchEvent(new Event('change', {bubbles: true}));
  return 'ok';
})()`, editableJS, index, string(tag), string(typ), string(name), string(ac), string(label), string(encoded))
}

// refuseSignaturePage refuses any action on a page in signature phase with
// the typed signature-button error: the person signs or seals in the window
// and the CLI neither presses the buttons of that page nor writes its fields.
// The three signatures are the ones Fill and Click share: the act named by
// the URL path (phaseFromPath), any signature button on the page
// (ClassifyButton) and, only on a session whose trámite declares a signature
// (NeedsSignature, JD-A-004), the observed markers of the signature page
// («Firma con sello de órgano», «Firmado N de M»). The page verdict of the
// policy comes first, so an identification or outside page keeps answering
// its own typed error (safeguards 1 and 6).
func (s *Session) refuseSignaturePage(url string) error {
	if err := s.guardSedeRead(url); err != nil {
		return err
	}
	if phase, ok := phaseFromPath(url); ok && phase == tramitar.PhaseSignature {
		return signaturePhaseError()
	}
	buttons, err := s.Buttons()
	if err != nil {
		return err
	}
	for _, b := range buttons {
		if tramitar.ClassifyButton(b.Label) == tramitar.ButtonSignature {
			return signaturePhaseError()
		}
	}
	if s.needsSignature {
		markers, err := s.signatureMarkers()
		if err != nil {
			return err
		}
		if markers.isSignature() {
			return signaturePhaseError()
		}
	}
	return nil
}

// Click presses the button whose label matches, after the policy allows the
// page and the button (GuardClick: signature buttons are never pressed,
// presenting buttons demand --confirm). On a page already in PhaseSignature —
// by its URL act, by a signature button or, on a session whose trámite
// declares a signature (NeedsSignature, JD-A-004), by the observed signature
// markers «Firma con sello de órgano» / «Firmado N de M» (TRAMITA-05, L2/L4) —
// Click refuses ANY button with the typed signature-button error before
// evaluating the click script: the person signs or seals in the window and
// the CLI never presses it. Without a matching visible button it is not_found.
// It answers whether the page changed, decided with the URL and the guarded
// text signature of the sede page (JD-A-003), never with the URL alone: a POST
// that comes back to the same URL (the usual TramitadorExt.jsp) changes the
// page without changing the URL.
func (s *Session) Click(label string, confirm bool) (bool, error) {
	if err := s.alive(); err != nil {
		return false, err
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return false, errs.New(errs.TypeUsage, "Falta el botón que hay que pulsar: lee los botones de la página y usa su texto.")
	}
	url, err := s.CurrentURL()
	if err != nil {
		return false, err
	}
	if err := tramitar.GuardClick(url, s.sede, label, confirm); err != nil {
		return false, err
	}
	if phase, ok := phaseFromPath(url); ok && phase == tramitar.PhaseSignature {
		return false, signaturePhaseError()
	}
	buttons, err := s.Buttons()
	if err != nil {
		return false, err
	}
	for _, b := range buttons {
		if tramitar.ClassifyButton(b.Label) == tramitar.ButtonSignature {
			return false, signaturePhaseError()
		}
	}
	index := -1
	for i, b := range buttons {
		if strings.EqualFold(strings.TrimSpace(b.Label), label) {
			index = i
			break
		}
	}
	if index < 0 {
		return false, errs.Newf(errs.TypeNotFound,
			"No hay ningún botón «%s» visible en la página: lee los botones de nuevo con la sesión.", label)
	}
	// The identity of the page before the click: the page is a sede page
	// here (GuardClick refused anything else), so this DOM read is the
	// policy's to allow. The URL alone is not a verdict (JD-A-003). The
	// sub-second window between GuardClick and this probe is closed the
	// same way the reads of Fields and Buttons close theirs (TRAMITA-04,
	// JD-A-R2-001): the URL is re-classified at the moment of the read, and
	// a page that navigated to an identification screen or out of the sede
	// is not read — the typed error comes back with nothing pressed.
	beforeURL, err := s.guardSedeReadNow()
	if err != nil {
		return false, err
	}
	before, err := runJS[*pageSignature](s.ctx, signatureJS)
	if err != nil {
		return false, s.browserGone(err)
	}
	if s.needsSignature && before != nil && (before.OrganSeal || before.SignedCount) {
		return false, signaturePhaseError()
	}
	status, err := runJS[string](s.ctx, clickJS(index, label))
	if err != nil {
		return false, s.browserGone(err)
	}
	switch status {
	case "ok":
	case "missing":
		return false, errs.Newf(errs.TypeNotFound,
			"No hay ningún botón «%s» visible en la página: la página cambió desde la lectura; lee los botones de nuevo con la sesión. No se ha pulsado nada.", label)
	default:
		return false, errs.New(errs.TypeNotFound,
			"El botón cambió en la página desde la lectura: no se pulsa un botón distinto del que se leyó y se juzgó. Lee los botones de nuevo con la sesión.")
	}
	// One action per command (safeguard 9): the click is pressed once and
	// the session waits, bounded, for the page to be ready again, so the
	// caller reads the phase of the new page. A navigation that does not
	// settle is not retried: the caller sees the old phase and stops. The
	// wait itself touches the page, so it runs only when the landed page is
	// a sede page (JD-A-005): on an identification or outside page nothing
	// more is evaluated at all.
	waitCtx, waitCancel := context.WithTimeout(s.ctx, clickSettleTimeout)
	defer waitCancel()
	current, err := locateURL(s.ctx)
	if err != nil {
		return false, s.browserGone(err)
	}
	if tramitar.ClassifyURL(current, s.sede) != tramitar.URLSede {
		// The click landed on an identification or outside page: the DOM is
		// not ours to read (safeguards 1 and 6), so the identity of the page
		// cannot be compared; a click that leaves the sede is a change.
		return true, nil
	}
	_, _ = runJS[bool](waitCtx, settleJS)
	// The settle probe is another window in which a navigation must not be
	// read (TRAMITA-04, JD-A-R2-001; JD-A-003, ronda de corrección de
	// RES-01): the URL is re-classified immediately after the probe, before
	// any further read — if the page left the sede while it settled, the
	// signature below is not evaluated either. The press already happened,
	// so the verdict of a click that left the sede stays the one above: a
	// change. Honest limit, stated here once for the whole package: the
	// guard-then-evaluate window is inherent to any script evaluation — a
	// navigation that lands between the classification and the eval is a
	// race no classification can close, in this probe and in every other
	// one — and what the classification on both sides does is narrow that
	// window to the instant between two adjacent statements: on an
	// identification or outside page nothing is evaluated at all.
	afterURL, err := locateURL(s.ctx)
	if err != nil {
		return false, s.browserGone(err)
	}
	if tramitar.ClassifyURL(afterURL, s.sede) != tramitar.URLSede {
		return true, nil
	}
	after, err := runJS[*pageSignature](s.ctx, signatureJS)
	if err != nil {
		return false, s.browserGone(err)
	}
	if before == nil || after == nil {
		// A page without body cannot be proven identical to another one:
		// the honest verdict is a change.
		return true, nil
	}
	before.URL, after.URL = beforeURL, afterURL
	return *before != *after, nil
}

// signaturePhaseError is the typed refusal of a signature page: the person
// signs or seals in the window and the CLI never presses any of its buttons
// nor writes its fields (Fill shares this refusal with Click, JD-A-001).
func signaturePhaseError() error {
	return errs.New(errs.TypeSignatureButton,
		"La página es de firma con sello de órgano: la persona firma o sella el documento en la ventana y el CLI nunca pulsa sus botones ni escribe en sus campos.")
}

// pageSignature is the identity of a sede page: its URL and the length and
// rolling hash of document.body.innerText, plus the two observed signature
// marker booleans (TRAMITA-05, L2/L4), read before and after a click on the
// sede page only (JD-A-003). Comparable with ==.
type pageSignature struct {
	URL         string `json:"url"`
	Length      int    `json:"length"`
	Hash        int    `json:"hash"`
	OrganSeal   bool   `json:"organSeal"`
	SignedCount bool   `json:"signedCount"`
}

// signatureJS reads the identity of the page: the length and a rolling hash
// of document.body.innerText, and the two observed signature marker booleans
// computed from the title and the visible text (never the page text itself,
// TRAMITA-05 L2/L4). It runs on a sede page only: on an identification or
// outside page no script touches the page (safeguards 1 and 6). It returns
// null on a page without body.
const signatureJS = `(() => {
  const body = document.body;
  if (body === null) return null;
  const text = body.innerText || '';
  let h = 7;
  for (let i = 0; i < text.length; i++) {
    h = (h * 31 + text.charCodeAt(i)) | 0;
  }` + signatureMarkerJS + `
  return {length: text.length, hash: h, organSeal: organSeal, signedCount: signedCount};
})()`

// clickJS presses the button at index of the visible button list, but only
// after verifying inside the page that the element's visible label is still
// the judged one: trimmed, lowercased, accents folded (NFD, the same folds
// the policy's tokenizer applies) and the Valencian middle dot joined. If it
// no longer matches it returns "mismatch" and nothing is clicked (JD-A-007).
func clickJS(index int, label string) string {
	encoded, _ := json.Marshal(label)
	return fmt.Sprintf(`(() => {
  const els = [...document.querySelectorAll('button,input[type="submit"]')]
    .filter(el => !el.disabled && el.offsetParent !== null);
  const el = els[%d];
  if (!el) return 'missing';
  const norm = (s) => s.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/[·•]/g, '').trim();
  const seen = el.tagName === 'BUTTON' ? el.textContent : (el.value || el.textContent || '');
  if (norm(seen) !== norm(%s)) return 'mismatch';
  el.click();
  return 'ok';
})()`, index, string(encoded))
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
