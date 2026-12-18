package tui

// This file pins the tramitar session screen of TRAMITA-07: the screen the
// `tramitar` row (alias of `do`, D-01) opens below the index. The seam is
// the Sessions interface; the stand-in here answers synchronously, so the
// tests prove what the screen sent and what it shows without touching
// internal/app, the data dir of the owner, a browser or the network.

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/output"
	tea "github.com/charmbracelet/bubbletea"
)

// fakeSessionID is the identifier of the canned session: the shape start
// answers (32 lowercase hex characters), so a session that pretends to be
// another one would be caught.
const fakeSessionID = "0123456789abcdef0123456789abcdef"

// phaseAnchor carries the phase type the app results serve without naming
// internal/tramitar: internal/tui may use the types of internal/app and
// never import internal/tramitar (AGENTS.md §5.1).
var phaseAnchor = app.TramitarSession{}.Phase

// phaseOf converts a phase name to the phase type of the app results
// through the anchored type of phaseAnchor.
func phaseOf[T ~string](name string, _ T) T { return T(name) }

// catalogEntry is the one trámite the fake catalog serves.
func catalogEntry() app.TramitarEntry {
	summary := "Certificado de empadronamiento con navegador"
	return app.TramitarEntry{
		ID:            "empadronamiento",
		Name:          "Empadronamiento",
		Summary:       &summary,
		StartURL:      "https://sede.alicante.es/empadronamiento",
		SedeDomains:   []string{"sede.alicante.es"},
		DataToPrepare: []string{"DNI", "domicilio actual"},
	}
}

// sessionOf is the canned session in the phase and provider asked.
func sessionOf(phase, provider string) app.TramitarSession {
	s := app.TramitarSession{
		ID:          fakeSessionID,
		TramiteID:   "empadronamiento",
		TramiteName: "Certificado de empadronamiento",
		Provider:    provider,
		ExpiresAt:   "2026-12-18T10:30:00+01:00",
		TTLMinutes:  20,
	}
	s.Phase = phaseOf(phase, phaseAnchor)
	return s
}

// formStatus is the canned status of a form phase: two showable fields, one
// password field the screen must never show, and two buttons.
func formStatus() app.TramitarStatusResult {
	return app.TramitarStatusResult{
		Session:          sessionOf("form", "local"),
		PageURL:          "https://sede.alicante.es/OAC/TramitadorExt.jsp",
		Next:             "Rellena los campos del formulario y revisa, con una captura, el botón que presenta antes de pulsarlo con --confirm.",
		MessageForPerson: "Ya estás identificado. Dime qué datos pongo en cada campo o rellénalos tú.",
		MayReadDOM:       true,
		MayWrite:         true,
		MayShot:          true,
		Fields: []app.TramitarField{
			{Ref: "ciudad_nombre", Tag: "input", Type: "text", Name: "nombre", Label: "Nombre", Required: true},
			{Ref: "ciudad_apellido", Tag: "input", Type: "text", Name: "apellido", Label: "Apellido"},
			{Ref: "ciudad_pin", Tag: "input", Type: "password", Name: "pin", Label: "Contraseña", Autocomplete: "current-password"},
		},
		Buttons: []app.TramitarButton{
			{Label: "Enviar solicitud", Ref: "b_enviar"},
			{Label: "Guardar borrador", Ref: "b_guardar"},
		},
	}
}

// quietStatus is the canned status of a phase where the page is not read:
// no fields, no buttons, and the message of the moment for the person.
func quietStatus(phase, message string) app.TramitarStatusResult {
	return app.TramitarStatusResult{
		Session:          sessionOf(phase, "local"),
		Next:             "El CLI se para aquí: la persona sigue en la ventana.",
		MessageForPerson: message,
	}
}

// fakeClick is one click the screen sent: the text of the button and
// whether it carried the confirmation of the person.
type fakeClick struct {
	text    string
	confirm bool
}

// fakeSessions is the stand-in of the Sessions seam: canned answers and a
// record of the calls, so every test proves what the screen asked for.
type fakeSessions struct {
	listRes   app.TramitarListResult
	listErr   error
	startRes  app.TramitarStartResult
	startErr  error
	statusRes app.TramitarStatusResult
	statusErr error
	actionRes app.TramitarActionResultEnvelope
	fillErr   error
	clickErr  error
	shotErr   error
	closeErr  error

	fills       []string
	clicks      []fakeClick
	statusCalls int
	shotCalls   int
	closeCalls  int
}

func (f *fakeSessions) List(context.Context) (app.TramitarListResult, error) {
	return f.listRes, f.listErr
}

func (f *fakeSessions) Start(_ context.Context, q app.TramitarStartQuery) (app.TramitarStartResult, error) {
	return f.startRes, f.startErr
}

func (f *fakeSessions) Status(context.Context, app.TramitarSessionQuery) (app.TramitarStatusResult, error) {
	f.statusCalls++
	return f.statusRes, f.statusErr
}

func (f *fakeSessions) Fill(_ context.Context, q app.TramitarFillQuery) (app.TramitarActionResultEnvelope, error) {
	f.fills = append(f.fills, q.Data)
	if f.fillErr != nil {
		return app.TramitarActionResultEnvelope{}, f.fillErr
	}
	return f.actionRes, nil
}

func (f *fakeSessions) Click(_ context.Context, q app.TramitarClickQuery) (app.TramitarActionResultEnvelope, error) {
	f.clicks = append(f.clicks, fakeClick{q.Text, q.Confirm})
	if f.clickErr != nil {
		return app.TramitarActionResultEnvelope{}, f.clickErr
	}
	return f.actionRes, nil
}

func (f *fakeSessions) Shot(context.Context, app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error) {
	f.shotCalls++
	if f.shotErr != nil {
		return app.TramitarActionResultEnvelope{}, f.shotErr
	}
	return f.actionRes, nil
}

func (f *fakeSessions) Close(context.Context, app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error) {
	f.closeCalls++
	if f.closeErr != nil {
		return app.TramitarActionResultEnvelope{}, f.closeErr
	}
	res := f.actionRes
	res.Action.Closed = true
	res.Action.Notice = "Se ha cerrado la sesión y se ha borrado todo: el perfil del navegador, las capturas y el fichero con la URL de conexión."
	return res, nil
}

// liveFake is a fake whose catalog serves one trámite and whose start and
// status answer the given session and status.
func liveFake(status app.TramitarStatusResult) *fakeSessions {
	return &fakeSessions{
		listRes:   app.TramitarListResult{Entries: []app.TramitarEntry{catalogEntry()}},
		startRes:  app.TramitarStartResult{Session: status.Session, Next: status.Next, MessageForPerson: status.MessageForPerson},
		statusRes: status,
	}
}

// settle feeds every command the synchronous fake answers, including the
// ones an answer chains (a start chains the status refresh, an action its
// own), and returns the model the person is left looking at.
func settle(m *homeModel, cmd tea.Cmd) *homeModel {
	for cmd != nil {
		msg := cmd()
		next, nextCmd := m.Update(msg)
		m = next.(*homeModel)
		cmd = nextCmd
	}
	return m
}

// sessionScreen builds the home model with the seam installed at the fixed
// size of the goldens.
func sessionScreen(fake *fakeSessions) *homeModel {
	return NewHome(testSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader()), WithSessions(fake)).(*homeModel)
}

// tramitarSections is the fixture index with the tramitar row of the real
// index (shortcut 3, CITAS Y TRÁMITES), so the reach path of the screen is
// driven the way a person drives it.
func tramitarSections() []Section {
	sections := testSections()
	sections[0].Rows = append(sections[0].Rows, Row{
		Number: 3,
		Keys:   []string{"tramitar"},
		Desc:   "Hacer un trámite con navegador (tú te identificas y firmas)",
	})
	return sections
}

// openSessionScreen opens the tramitar session screen the way load does.
func openSessionScreen(t *testing.T, m *homeModel) *homeModel {
	t.Helper()
	cmd := m.load(tramitarRowKey)
	if cmd == nil {
		t.Fatal("the tramitar row did not open the session screen")
	}
	return settle(m, cmd)
}

// liveSession drives the screen from the catalog into the live session of
// the trámite under the cursor, with the fake answering synchronously.
func liveSession(t *testing.T, fake *fakeSessions) *homeModel {
	t.Helper()
	m := openSessionScreen(t, sessionScreen(fake))
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter did not start the session of the trámite under the cursor")
	}
	return settle(m, cmd)
}

// TestTramitarRowOpensTheSessionScreen: shortcut 3 of the real index, with
// the screen reached from the group of the row (T1).
func TestTramitarRowOpensTheSessionScreen(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := NewHome(tramitarSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader()), WithSessions(liveFake(formStatus()))).(*homeModel)
	typeKeys(m, "3")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.view != viewGroup {
		t.Fatalf("the shortcut did not open the group screen, view is %d", m.view)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter on the tramitar row did not open the session screen")
	}
	m = settle(m, cmd)
	if m.view != viewSession {
		t.Fatalf("enter on the tramitar row did not open the session screen, view is %d", m.view)
	}
	// Enter on the catalog starts the session of the trámite under the cursor.
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	v := m.View()
	for _, want := range []string{"Sesión de tramitar · Certificado de empadronamiento", "Fase: form"} {
		if !strings.Contains(v, want) {
			t.Errorf("the session screen does not show %q:\n%s", want, v)
		}
	}
}

// TestSessionEmptyCatalogIsHonest: with the catalog empty the screen says
// the rule and names the CLI command that lists the identifiers; it never
// invents a trámite and offers no session to start (T1, S3).
func TestSessionEmptyCatalogIsHonest(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	notice := "Ningún trámite está en el catálogo todavía: cada uno entra solo después de recorrerlo de verdad con el propietario identificado."
	fake := &fakeSessions{listRes: app.TramitarListResult{Meta: output.Meta{Notice: &notice}}}
	m := openSessionScreen(t, sessionScreen(fake))
	v := m.View()
	for _, want := range []string{"procedures do list", "propietario identificado"} {
		if !strings.Contains(v, want) {
			t.Errorf("the empty catalog screen does not say %q:\n%s", want, v)
		}
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_ = next.(*homeModel)
	if cmd != nil {
		t.Error("enter on an empty catalog started a session")
	}
}

// TestSessionStartsFromTheCatalog: enter on a trámite opens the session and
// the screen shows what the seam answered — the phase, next and the message
// for the person (T1, S3, S4).
func TestSessionStartsFromTheCatalog(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	m := liveSession(t, fake)
	v := m.View()
	for _, want := range []string{
		fakeSessionID,
		"Trámite: Certificado de empadronamiento (empadronamiento)",
		"Fase: form",
		"Ahora toca: Rellena los campos",
		"Para la persona: Ya estás identificado",
		"[ciudad_nombre] Nombre (input text, obligatorio)",
		"- Enviar solicitud",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("the live session screen does not show %q:\n%s", want, v)
		}
	}
}

// TestSessionPasswordFieldIsNeverShown: a password field of the live read
// never appears on the screen, not by its ref, not by its label (P-13
// rule 2, T1).
func TestSessionPasswordFieldIsNeverShown(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := liveSession(t, liveFake(formStatus()))
	v := m.View()
	for _, banned := range []string{"Contraseña", "ciudad_pin", "password"} {
		if strings.Contains(v, banned) {
			t.Errorf("the session screen shows the forbidden field (%q):\n%s", banned, v)
		}
	}
}

// TestSessionFillNeverEchoesTheValue: fill asks for the ref or label and
// the value, sends the JSON of --data through the seam, and the result
// names the fields filled, never a value (T1, S3).
func TestSessionFillNeverEchoesTheValue(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.actionRes.Action.Filled = []app.TramitarFilledField{{Ref: "ciudad_nombre", Label: "Nombre"}}
	m := liveSession(t, fake)
	typeKeys(m, "f")
	typeKeys(m, "Nombre")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	typeKeys(m, "Ana García")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if len(fake.fills) != 1 || fake.fills[0] != `{"Nombre":"Ana García"}` {
		t.Fatalf("the screen did not send the --data JSON through the seam: %q", fake.fills)
	}
	v := m.View()
	if !strings.Contains(v, "Rellenados: [ciudad_nombre] Nombre") {
		t.Errorf("the screen does not say what was filled:\n%s", v)
	}
	if strings.Contains(v, "Ana") {
		t.Errorf("the screen echoed the value the person gave:\n%s", v)
	}
}

// TestSessionFillForbiddenFieldRejectedHonestly: the rejection of the
// policy behind the seam is shown as it is, without rewriting it (T1, S3).
func TestSessionFillForbiddenFieldRejectedHonestly(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.fillErr = errors.New("El campo «Contraseña» no se puede rellenar: los campos de contraseña, PIN, PUK, OTP, código de verificación, tarjeta, CVV o IBAN los escribe la persona en la ventana.")
	m := liveSession(t, fake)
	typeKeys(m, "f")
	typeKeys(m, "Contraseña")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	typeKeys(m, "secreto")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	v := m.View()
	if !strings.Contains(v, "los campos de contraseña, PIN, PUK, OTP") {
		t.Errorf("the screen does not show the rejection of the forbidden field:\n%s", v)
	}
	if strings.Contains(v, "Rellenados") || strings.Contains(v, "secreto") {
		t.Errorf("the screen pretended the fill went through:\n%s", v)
	}
}

// TestSessionClickAsksThePersonBeforeSending: a click needs the sí of the
// person on the screen itself; without it nothing is sent, with it the
// click goes through the seam with the confirmation (T1, S5).
func TestSessionClickAsksThePersonBeforeSending(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.actionRes.Action.Clicked = "Enviar solicitud"
	fake.actionRes.Action.Changed = true
	m := liveSession(t, fake)
	typeKeys(m, "p")
	typeKeys(m, "Enviar solicitud")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if len(fake.clicks) != 0 {
		t.Fatalf("the screen sent the click before the sí of the person: %v", fake.clicks)
	}
	if v := m.View(); !strings.Contains(v, "¿Pulsar «Enviar solicitud»?") {
		t.Fatalf("the screen does not ask the person:\n%s", v)
	}
	// A no cancels the prompt and nothing is sent.
	typeKeys(m, "n")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if len(fake.clicks) != 0 {
		t.Fatalf("the screen sent the click after a no: %v", fake.clicks)
	}
	if m.sesPrompt != sesPromptNone {
		t.Fatal("a no did not close the prompt")
	}
	// The sí sends the click with the confirmation, the --confirm of the CLI.
	typeKeys(m, "p")
	typeKeys(m, "Enviar solicitud")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	typeKeys(m, "s")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if len(fake.clicks) != 1 || fake.clicks[0] != (fakeClick{"Enviar solicitud", true}) {
		t.Fatalf("the sí of the person did not send the click with the confirmation: %v", fake.clicks)
	}
	if v := m.View(); !strings.Contains(v, "Pulsado «Enviar solicitud»") {
		t.Errorf("the screen does not say what the click did:\n%s", v)
	}
}

// TestSessionSignatureButtonRefusedHonestly: the refusal of the policy — a
// signature button is never pressed — is shown as it is (T1, S5).
func TestSessionSignatureButtonRefusedHonestly(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.clickErr = errors.New("El botón «Firmar» es de firma: no lo pulsa el CLI nunca; firma tú en la ventana.")
	m := liveSession(t, fake)
	typeKeys(m, "p")
	typeKeys(m, "Firmar")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	typeKeys(m, "s")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if v := m.View(); !strings.Contains(v, "es de firma: no lo pulsa el CLI nunca") {
		t.Errorf("the screen does not show the refusal of the signature button:\n%s", v)
	}
}

// TestSessionShotHonestAndCloseWithConfirmation: the capture goes through
// the seam, and closing the session needs its own sí (T1, S3).
func TestSessionShotHonestAndCloseWithConfirmation(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.actionRes.Action.Shot = "/tmp/sesiones/" + fakeSessionID + "/capturas/captura.png"
	m := liveSession(t, fake)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = settle(next.(*homeModel), cmd)
	if fake.shotCalls != 1 {
		t.Fatalf("the capture did not go through the seam, shot calls are %d", fake.shotCalls)
	}
	if v := m.View(); !strings.Contains(v, "Captura guardada en") {
		t.Errorf("the screen does not say where the capture is:\n%s", v)
	}
	// Closing asks first.
	typeKeys(m, "x")
	if v := m.View(); !strings.Contains(v, "¿Cerrar la sesión") {
		t.Fatalf("closing did not ask the person:\n%s", v)
	}
	if fake.closeCalls != 0 {
		t.Fatal("the screen closed the session before the sí of the person")
	}
	typeKeys(m, "s")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if fake.closeCalls != 1 {
		t.Fatalf("the sí did not close the session, close calls are %d", fake.closeCalls)
	}
	if m.sesStage != sesCatalog {
		t.Fatal("a closed session still shows the live screen")
	}
	if v := m.View(); !strings.Contains(v, "ha cerrado la sesión y se ha borrado todo") {
		t.Errorf("the screen does not say the session was closed:\n%s", v)
	}
}

// TestSessionEscBackAndQQuit: esc walks back the way every screen does, q
// quits outside of a prompt and is a character inside one (T2, S7).
func TestSessionEscBackAndQQuit(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := NewHome(tramitarSections(), testUsage, WithoutAnimation(), WithSize(80, 24), WithLoader(testLoader()), WithSessions(liveFake(formStatus()))).(*homeModel)
	typeKeys(m, "3")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	// Inside a prompt, q is a character.
	typeKeys(m, "f")
	typeKeys(m, "q")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = next.(*homeModel)
	if cmd != nil || m.quitting {
		t.Fatal("q inside a prompt quit the program")
	}
	if string(m.sesBuf) != "qq" {
		t.Fatalf("q inside a prompt did not land in the prompt: %q", string(m.sesBuf))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.sesPrompt != sesPromptNone {
		t.Fatal("esc did not close the prompt")
	}
	// esc walks back to the group screen, and then to the home screen.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewGroup {
		t.Fatalf("esc did not return to the group screen, view is %d", m.view)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewHome {
		t.Fatalf("esc did not return to the home screen, view is %d", m.view)
	}
	// q quits from the session screen when no prompt is open.
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil || !next.(*homeModel).quitting {
		t.Fatal("q on the session screen did not quit")
	}
}

// TestSessionCtrlCAlwaysQuits: ctrl+c quits even from inside a prompt (T2).
func TestSessionCtrlCAlwaysQuits(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := liveSession(t, liveFake(formStatus()))
	typeKeys(m, "f")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = next.(*homeModel)
	if cmd == nil || !m.quitting {
		t.Fatal("ctrl+c inside a prompt did not quit")
	}
}

// TestSessionLiveURLOnlyForRemote: the live view URL shows only when the
// session is remote and the URL exists; the interface never launches
// anything, and no URL of connection ever appears (T1, S5).
func TestSessionLiveURLOnlyForRemote(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	status := formStatus()
	status.Session = sessionOf("form", "cdp")
	status.Session.LiveURL = "https://live.browserbase.example/s/abc123"
	m := liveSession(t, liveFake(status))
	if v := m.View(); !strings.Contains(v, "Vista en directo") {
		t.Errorf("the remote session does not show the live view URL:\n%s", v)
	}
	local := liveFake(formStatus())
	m = liveSession(t, local)
	if v := m.View(); strings.Contains(v, "Vista en directo") {
		t.Errorf("a local session shows a live view URL:\n%s", v)
	}
}

// The golden screens of the session at 80x24 (T2, S7), read from the model
// like the other screens below the index: form with fields and buttons from
// the injected fake (remote session, so the live view URL shows),
// identification without fields and with the capture refused, outside,
// receipt, and the honest empty catalog.
func TestSmokeSessionForm80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	status := formStatus()
	status.Session = sessionOf("form", "cdp")
	status.Session.LiveURL = "https://live.browserbase.example/s/abc123"
	m := liveSession(t, liveFake(status))
	checkGolden(t, "smoke-session-form-80x24.txt", m.View())
}

func TestSmokeSessionIdentification80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(quietStatus("identification",
		"Identifícate tú en la ventana con Cl@ve, certificado o AutoFirma. Mientras te identificas no miro ni escribo nada."))
	fake.shotErr = errors.New("El trámite está en identificación (Cl@ve, eIDAS, FNMT, AutoFirma): no se lee, no se escribe y no se hace captura.")
	m := liveSession(t, fake)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	m = settle(next.(*homeModel), cmd)
	checkGolden(t, "smoke-session-identification-80x24.txt", m.View())
}

func TestSmokeSessionOutside80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(quietStatus("outside", "Has salido de la sede: me paro aquí y no hago nada más."))
	m := liveSession(t, fake)
	checkGolden(t, "smoke-session-outside-80x24.txt", m.View())
}

func TestSmokeSessionReceipt80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	status := quietStatus("receipt", "El trámite se ha presentado. Descarga el justificante en la ventana.")
	status.MayReadDOM = true
	status.Buttons = []app.TramitarButton{{Label: "Descargar justificante", Ref: "b_descargar"}}
	m := liveSession(t, liveFake(status))
	checkGolden(t, "smoke-session-receipt-80x24.txt", m.View())
}

func TestSmokeSessionEmptyCatalog80x24(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	notice := "Ningún trámite está en el catálogo todavía: cada uno entra solo después de recorrerlo de verdad con el propietario identificado."
	fake := &fakeSessions{listRes: app.TramitarListResult{Meta: output.Meta{Notice: &notice}}}
	m := openSessionScreen(t, sessionScreen(fake))
	checkGolden(t, "smoke-session-empty-catalog-80x24.txt", m.View())
}

// TestSessionStartErrorShownHonest: a start the seam refuses leaves its
// error on the screen, in the catalog stage, without inventing a session.
func TestSessionStartErrorShownHonest(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	fake.startErr = errors.New("El trámite «empadronamiento» no está en el catálogo.")
	m := openSessionScreen(t, sessionScreen(fake))
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if m.sesStage == sesLive {
		t.Fatal("a refused start left a live session on the screen")
	}
	if v := m.View(); !strings.Contains(v, "no está en el catálogo") {
		t.Errorf("the screen does not show the error of the start:\n%s", v)
	}
}

// TestSessionKeysMatchTheLegend: the keys of a live session do what the
// footer of the screen says — `s` refreshes the status, `r` opens the fill
// prompt (`f` stays as its alias), `p` the click prompt, `c` the capture
// and `x` the close of the session (JD-A-001).
func TestSessionKeysMatchTheLegend(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	m := liveSession(t, fake)
	calls := fake.statusCalls
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("s did not refresh the status")
	}
	m = settle(m, cmd)
	if fake.statusCalls != calls+1 {
		t.Fatalf("s did not refresh the status, calls are %d", fake.statusCalls)
	}
	// r opens the fill prompt, and f stays as its alias.
	typeKeys(m, "r")
	if m.sesPrompt != sesPromptField {
		t.Fatalf("r did not open the fill prompt, prompt is %d", m.sesPrompt)
	}
	if v := m.View(); !strings.Contains(v, "Campo (ref o etiqueta)") {
		t.Errorf("the fill prompt is not on screen after r:\n%s", v)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.sesPrompt != sesPromptNone {
		t.Fatal("esc did not close the prompt")
	}
	typeKeys(m, "f")
	if m.sesPrompt != sesPromptField {
		t.Fatal("f did not open the fill prompt (the alias is gone)")
	}
}

// TestSearchHitTramitarOpensTheSessionScreen: the hit of a search for the
// tramitar row opens the session screen — the same screen the row of the
// index opens — and from it the session of the trámite starts (JD-A-002).
func TestSearchHitTramitarOpensTheSessionScreen(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	res := app.SearchResult{Hits: []app.SearchHit{{
		Type:    app.SearchHitCommand,
		Key:     "tramitar",
		Row:     "tramitar",
		Group:   "CITAS Y TRÁMITES",
		Number:  3,
		Aliases: []string{"tramitar"},
		Short:   "Hacer un trámite con navegador (tú te identificas y firmas)",
	}}}
	m := NewHome(tramitarSections(), testUsage, WithoutAnimation(), WithSize(80, 24),
		WithLoader(testLoader()), WithSearcher(cannedSearcher(res, nil)), WithSessions(liveFake(formStatus()))).(*homeModel)
	m = openSearch(m)
	m = typeSearch(m, "tramitar")
	m = submitSearch(t, m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("enter on the tramitar hit did not open anything")
	}
	m = settle(m, cmd)
	if m.view != viewSession {
		t.Fatalf("the tramitar hit opened view %d, want the session screen", m.view)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if v := m.View(); !strings.Contains(v, "Fase: form") {
		t.Errorf("the session did not start from the hit of the search:\n%s", v)
	}
}

// TestSearchHitTramitarWithoutSeamStaysHonest: a model without the sessions
// seam keeps the behaviour it always had — the hit falls back to the
// summary of the row with the note of the loader, never a pretended session
// screen (JD-A-002).
func TestSearchHitTramitarWithoutSeamStaysHonest(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	res := app.SearchResult{Hits: []app.SearchHit{{
		Type:    app.SearchHitCommand,
		Key:     "tramitar",
		Row:     "tramitar",
		Group:   "CITAS Y TRÁMITES",
		Number:  3,
		Aliases: []string{"tramitar"},
		Short:   "Hacer un trámite con navegador (tú te identificas y firmas)",
	}}}
	m := NewHome(tramitarSections(), testUsage, WithoutAnimation(), WithSize(80, 24),
		WithLoader(testLoader()), WithSearcher(cannedSearcher(res, nil))).(*homeModel)
	m = openSearch(m)
	m = typeSearch(m, "tramitar")
	m = submitSearch(t, m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	if m.view != viewNode {
		t.Fatalf("without the seam the hit opened view %d, want the fallback screen", m.view)
	}
	if v := m.View(); !strings.Contains(v, "sin pantalla para tramitar") {
		t.Errorf("the fallback lost the note of the loader:\n%s", v)
	}
}

// sessionFromHome drives the screen the way a person does from the home
// screen: the shortcut of the row, the group and the session screen, with
// the session of the trámite started. esc from it returns to the group.
func sessionFromHome(t *testing.T, fake *fakeSessions) *homeModel {
	t.Helper()
	m := NewHome(tramitarSections(), testUsage, WithoutAnimation(), WithSize(80, 24),
		WithLoader(testLoader()), WithSessions(fake)).(*homeModel)
	typeKeys(m, "3")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	return m
}

// TestSessionLateAnswerAfterReEntryIsDropped: a status answer that arrives
// after the person left the session screen and opened it again is dropped —
// it never lands on the visit that did not ask for it (JD-A-005).
func TestSessionLateAnswerAfterReEntryIsDropped(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	late := formStatus()
	late.Next = "LA RESPUESTA TARDE"
	fake := liveFake(late)
	m := sessionFromHome(t, fake)
	// A status refresh left in flight…
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	m = next.(*homeModel)
	if cmd == nil {
		t.Fatal("s did not refresh the status")
	}
	// …the person leaves the screen and opens it again.
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewGroup {
		t.Fatalf("esc did not return to the group screen, view is %d", m.view)
	}
	next, reopen := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), reopen)
	if m.view != viewSession {
		t.Fatalf("re-entering did not open the session screen, view is %d", m.view)
	}
	// The answer of the old visit arrives now: it must be dropped.
	next, _ = m.Update(cmd)
	m = next.(*homeModel)
	if v := m.View(); strings.Contains(v, "LA RESPUESTA TARDE") {
		t.Errorf("the late answer landed on the new visit:\n%s", v)
	}
}

// TestSessionReEntryNamesThePreviousSession: a session a previous visit
// opened does not disappear — on re-entry the screen says it in one honest
// line that names the CLI commands that consult it or close it (JD-A-006).
func TestSessionReEntryNamesThePreviousSession(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	fake := liveFake(formStatus())
	m := sessionFromHome(t, fake)
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.view != viewGroup {
		t.Fatalf("esc did not return to the group screen, view is %d", m.view)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = settle(next.(*homeModel), cmd)
	v := m.View()
	for _, want := range []string{
		"visita anterior",
		fakeSessionID,
		"alicante procedures do status " + fakeSessionID,
		"alicante procedures do close " + fakeSessionID,
	} {
		if !strings.Contains(v, want) {
			t.Errorf("the re-entry screen does not say %q:\n%s", want, v)
		}
	}
}
