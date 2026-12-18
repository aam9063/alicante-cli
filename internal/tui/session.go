package tui

// The tramitar session screen of TRAMITA-07: the screen below the index the
// `tramitar` row (alias of `do`, D-01) opens. It shows a tramitar session
// the way the CLI does — the phase of the moment with next and
// message_for_person, the live fields (ref, label, type, required; never a
// value, never a forbidden field) and the visible buttons — and it carries
// the actions of the session: start with a trámite of the catalog, status,
// fill, click, shot and close. The click asks the person on the screen
// itself, and only her sí reaches the seam as the confirmation — the
// --confirm of the CLI; a signature button is refused by the policy behind
// the seam and the refusal is shown as it is. The live view URL of a
// remote session is shown for the person to open in her own browser: the
// interface never launches a browser or a system command, and the URL of
// connection never appears anywhere (safeguard 7).
//
// The screen holds no business logic of its own: everything goes through
// the Sessions seam, the same door of internal/app the CLI and the MCP use
// (TRAMITA-04). Run installs the default over internal/app; the tests
// inject a stand-in, so no test touches the data dir of the owner, a
// browser or the network. internal/tui never imports internal/tramitar,
// internal/browser or internal/source (AGENTS.md §5.1): phases, fields and
// rejections arrive already judged from internal/app.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	tea "github.com/charmbracelet/bubbletea"
)

// tramitarRowKey is the display key of the `do` row (alias tramitar, D-01):
// the row whose screen below the index is the tramitar session screen.
const tramitarRowKey = "tramitar"

// providerLocal is the provider name of a browser this CLI launched: only
// a remote session carries a live view URL to show.
const providerLocal = "local"

// Sessions is the seam of the tramitar session screen: the catalog plus the
// six session use cases of internal/app (TRAMITA-04), exactly the door the
// CLI and the MCP use. Run installs the default over internal/app; the
// tests inject a stand-in.
type Sessions interface {
	List(ctx context.Context) (app.TramitarListResult, error)
	Start(ctx context.Context, q app.TramitarStartQuery) (app.TramitarStartResult, error)
	Status(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarStatusResult, error)
	Fill(ctx context.Context, q app.TramitarFillQuery) (app.TramitarActionResultEnvelope, error)
	Click(ctx context.Context, q app.TramitarClickQuery) (app.TramitarActionResultEnvelope, error)
	Shot(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error)
	Close(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error)
}

// WithSessions installs the seam of the tramitar session screen (tests).
func WithSessions(s Sessions) Option {
	return func(m *homeModel) { m.sessions = s }
}

// appSessions is the default Sessions over internal/app: the same use cases
// TRAMITA-04 serves the CLI and the MCP, on one App of its own that dies
// with the program.
type appSessions struct {
	a *app.App
}

func (s appSessions) List(ctx context.Context) (app.TramitarListResult, error) {
	return s.a.TramitarList(ctx)
}

func (s appSessions) Start(ctx context.Context, q app.TramitarStartQuery) (app.TramitarStartResult, error) {
	return s.a.TramitarStart(ctx, q)
}

func (s appSessions) Status(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarStatusResult, error) {
	return s.a.TramitarStatus(ctx, q)
}

func (s appSessions) Fill(ctx context.Context, q app.TramitarFillQuery) (app.TramitarActionResultEnvelope, error) {
	return s.a.TramitarFill(ctx, q)
}

func (s appSessions) Click(ctx context.Context, q app.TramitarClickQuery) (app.TramitarActionResultEnvelope, error) {
	return s.a.TramitarClick(ctx, q)
}

func (s appSessions) Shot(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error) {
	return s.a.TramitarShot(ctx, q)
}

func (s appSessions) Close(ctx context.Context, q app.TramitarSessionQuery) (app.TramitarActionResultEnvelope, error) {
	return s.a.TramitarClose(ctx, q)
}

// defaultSessions builds the Sessions Run installs: the use cases of
// internal/app over one App of its own, closed when the program ends.
func defaultSessions() (Sessions, func()) {
	a := app.New("")
	return appSessions{a: a}, func() { _ = a.Close() }
}

// sesStage is the stage of the session screen: the catalog from which a
// session starts, or the live session it opened.
type sesStage int

const (
	sesCatalog sesStage = iota
	sesLive
)

// sesPrompt is the prompt being answered on the session screen, if any.
type sesPrompt int

const (
	sesPromptNone sesPrompt = iota
	sesPromptField
	sesPromptValue
	sesPromptButton
	sesPromptClickConfirm
	sesPromptCloseConfirm
)

// sesKind is the kind of one answer of the seam.
type sesKind int

const (
	sesKindCatalog sesKind = iota
	sesKindStart
	sesKindStatus
	sesKindAction
)

// sesMsg carries one answer of the seam back to the model. seq is the screen
// generation that started the call: any answer that arrives under a newer
// generation — the person left the screen, or the screen was opened again —
// is dropped instead of landing on another one. openTramitar bumps the
// generation itself, so the drop also holds for an answer that arrives
// between leaving the screen and opening it again (JD-A-005).
type sesMsg struct {
	seq    int
	kind   sesKind
	err    error
	list   app.TramitarListResult
	start  app.TramitarStartResult
	status app.TramitarStatusResult
	action app.TramitarActionResultEnvelope
}

// sesRun runs one call of the seam with a bounded context, guarded by the
// screen generation like every other load of the interface.
func (m *homeModel) sesRun(kind sesKind, call func(context.Context, Sessions) (sesMsg, error)) tea.Cmd {
	s := m.sessions
	if s == nil {
		return nil
	}
	m.sesLoading = true
	m.loadSeq++
	seq := m.loadSeq
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), LoadTimeout)
		defer cancel()
		msg, err := call(ctx, s)
		msg.seq, msg.kind, msg.err = seq, kind, err
		return msg
	}
}

// isTramitarRow reports whether the row key opens the session screen: only
// when the seam is installed, so a model without it keeps the usage line it
// always showed.
func (m *homeModel) isTramitarRow(key string) bool {
	return key == tramitarRowKey && m.sessions != nil
}

// openTramitar opens the tramitar session screen for the `tramitar` row (or
// its search hit): the screen starts at the catalog of trámites, honestly,
// and it holds the session it starts. A re-entry starts again at the
// catalog: a session a previous visit opened keeps living on the machine —
// the screen names it in a note with the CLI commands that consult it or
// close it, because hiding it would let its TTL run in silence (JD-A-006).
func (m *homeModel) openTramitar() tea.Cmd {
	previous := m.sesID
	m.push()
	// The explicit bump of the screen generation (push already raises it)
	// pins the guard of sesMsg: an answer of a previous visit is dropped,
	// even if it arrives after this screen has opened again (JD-A-005).
	m.loadSeq++
	m.view = viewSession
	m.sesStage = sesCatalog
	m.cursor, m.offset = 0, 0
	m.sesLoading, m.sesErr, m.sesNote, m.sesAction = false, "", "", ""
	m.sesStatus, m.sesID, m.sesLiveURL = app.TramitarStatusResult{}, "", ""
	m.sesPrevNote = sessionPreviousNote(previous)
	m.closeSessionPrompt()
	return m.loadSessionCatalog()
}

// sessionPreviousNote is the honest line of a re-entry when a previous
// visit left a session behind: the identifier survives the visit, so the
// note names the CLI commands that consult it or close it. Without one
// there is nothing to say (JD-A-006).
func sessionPreviousNote(id string) string {
	if id == "" {
		return ""
	}
	return "De una visita anterior quedó la sesión " + id + ", que puede seguir viva: " +
		"consúltala con `alicante procedures do status " + id + "` o ciérrala con " +
		"`alicante procedures do close " + id + "` (si no, caduca sola)."
}

// loadSessionCatalog reads the catalog of trámites through the seam.
func (m *homeModel) loadSessionCatalog() tea.Cmd {
	return m.sesRun(sesKindCatalog, func(ctx context.Context, s Sessions) (sesMsg, error) {
		res, err := s.List(ctx)
		return sesMsg{list: res}, err
	})
}

// startSession opens the session of the trámite under the cursor: the
// provider and the TTL are the defaults, exactly as
// `alicante procedures do start ID` without flags.
func (m *homeModel) startSession() tea.Cmd {
	if m.sesStage != sesCatalog || m.cursor < 0 || m.cursor >= len(m.sesCatalog.Entries) {
		return nil
	}
	entry := m.sesCatalog.Entries[m.cursor]
	return m.sesRun(sesKindStart, func(ctx context.Context, s Sessions) (sesMsg, error) {
		res, err := s.Start(ctx, app.TramitarStartQuery{ID: entry.ID})
		return sesMsg{start: res}, err
	})
}

// sesStatusCmd re-reads the live state of the session the screen holds.
func (m *homeModel) sesStatusCmd() tea.Cmd {
	id := m.sesID
	if id == "" {
		return nil
	}
	return m.sesRun(sesKindStatus, func(ctx context.Context, s Sessions) (sesMsg, error) {
		res, err := s.Status(ctx, app.TramitarSessionQuery{Session: id})
		return sesMsg{status: res}, err
	})
}

// runSesAction runs fill, click, shot or close through the seam.
func (m *homeModel) runSesAction(call func(context.Context, Sessions) (app.TramitarActionResultEnvelope, error)) tea.Cmd {
	id := m.sesID
	if id == "" {
		return nil
	}
	return m.sesRun(sesKindAction, func(ctx context.Context, s Sessions) (sesMsg, error) {
		res, err := call(ctx, s)
		return sesMsg{action: res}, err
	})
}

// sesLoaded applies one answer of the seam, unless the person already left
// the screen that started the call. A start chains a status refresh, and an
// action chains its own, so the fields and buttons on screen are always the
// ones of the page as it is now.
func (m *homeModel) sesLoaded(msg sesMsg) tea.Cmd {
	if msg.seq != m.loadSeq {
		return nil
	}
	m.sesLoading = false
	if msg.err != nil {
		m.sesErr = msg.err.Error()
		return nil
	}
	m.sesErr = ""
	switch msg.kind {
	case sesKindCatalog:
		m.sesCatalog = msg.list
		m.cursor, m.offset = 0, 0
		m.sesNote = sessionCatalogNote(msg.list)
	case sesKindStart:
		m.sesStage = sesLive
		m.sesID = msg.start.Session.ID
		m.sesLiveURL = msg.start.Session.LiveURL
		m.sesAction = ""
		m.sesStatus = app.TramitarStatusResult{
			Session:          msg.start.Session,
			Next:             msg.start.Next,
			MessageForPerson: msg.start.MessageForPerson,
			Fields:           []app.TramitarField{},
			Buttons:          []app.TramitarButton{},
		}
		return m.sesStatusCmd()
	case sesKindStatus:
		m.sesStatus = msg.status
		if m.sesStatus.Session.ID != "" {
			m.sesID = m.sesStatus.Session.ID
		}
	case sesKindAction:
		a := msg.action.Action
		if a.Closed {
			m.sesStage = sesCatalog
			m.sesID, m.sesLiveURL, m.sesAction = "", "", ""
			m.sesStatus = app.TramitarStatusResult{}
			note := "La sesión se ha cerrado y se ha borrado todo: el perfil del navegador, las capturas y el fichero con la URL de conexión."
			if a.Notice != "" {
				note = a.Notice
			}
			m.sesNote = note
			return nil
		}
		m.sesAction = sessionActionLine(a)
		return m.sesStatusCmd()
	}
	return nil
}

// sessionCatalogNote is the honest note of the catalog: when it is empty it
// carries the rule the use case serves and names the CLI command that lists
// the identifiers, because the catalog grows only with a real walkthrough
// of the owner (TRAMITA-05/DEP-08).
func sessionCatalogNote(res app.TramitarListResult) string {
	if len(res.Entries) > 0 {
		return ""
	}
	note := "Ningún trámite está en el catálogo todavía."
	if res.Meta.Notice != nil && strings.TrimSpace(*res.Meta.Notice) != "" {
		note = strings.TrimSpace(*res.Meta.Notice)
	}
	return note + " Mira los identificadores con: alicante procedures do list"
}

// sessionActionLine says plainly what the last action did, without ever
// echoing a value or a URL of connection (safeguards 2 and 7).
func sessionActionLine(a app.TramitarActionResult) string {
	switch {
	case len(a.Filled) > 0:
		parts := make([]string, 0, len(a.Filled))
		for _, f := range a.Filled {
			parts = append(parts, "["+f.Ref+"] "+f.Label)
		}
		return "Rellenados: " + strings.Join(parts, "; ")
	case a.Clicked != "":
		line := "Pulsado «" + a.Clicked + "»: la página no ha cambiado"
		if a.Changed {
			line = "Pulsado «" + a.Clicked + "»: la página ha cambiado"
		}
		if a.Notice != "" {
			line += " · " + a.Notice
		}
		return line
	case a.Shot != "":
		return "Captura guardada en " + a.Shot
	case a.Closed:
		return "La sesión está cerrada y su directorio borrado."
	}
	return ""
}

// sessionPromptOpen reports whether a prompt of the session screen is open:
// inside one, `q` and `?` are characters of the answer, not keys of the
// interface.
func (m *homeModel) sessionPromptOpen() bool {
	return m.view == viewSession && m.sesPrompt != sesPromptNone
}

// sessionKey handles one key press on the tramitar session screen. In a
// prompt, every printable key is a character of the answer and `q` too;
// outside of one, the movements, esc to go back, the enter that starts a
// session from the catalog, and the letter of each action on a live
// session.
func (m *homeModel) sessionKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.sesPrompt != sesPromptNone {
		return m.sessionPromptKey(msg)
	}
	switch msg.String() {
	case "esc", "backspace":
		if !m.pop() {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	case "enter":
		return m, m.startSession()
	case "up", "k":
		m.step(-1)
		return m, nil
	case "down", "j":
		m.step(1)
		return m, nil
	case "pgup":
		m.offset -= m.bodyHeight()
		if m.offset < 0 {
			m.offset = 0
		}
		return m, nil
	case "pgdown":
		m.offset += m.bodyHeight()
		return m, nil
	}
	if m.sesStage != sesLive {
		return m, nil
	}
	switch msg.String() {
	case "s":
		// The keys say what the footer shows (JD-A-001): s refreshes the
		// status, r opens the fill prompt (f stays as its alias), p the
		// click prompt, c takes the capture and x asks before closing.
		return m, m.sesStatusCmd()
	case "r", "f":
		m.sesPrompt = sesPromptField
		m.sesBuf = nil
		return m, nil
	case "p":
		m.sesPrompt = sesPromptButton
		m.sesBuf = nil
		return m, nil
	case "c":
		return m, m.runSesAction(func(ctx context.Context, s Sessions) (app.TramitarActionResultEnvelope, error) {
			return s.Shot(ctx, app.TramitarSessionQuery{Session: m.sesID})
		})
	case "x":
		m.sesPrompt = sesPromptCloseConfirm
		m.sesBuf = nil
		return m, nil
	}
	return m, nil
}

// sessionPromptKey captures the keys of a prompt: the runes and the space
// are characters of the answer (a `q` too), enter submits and esc cancels.
func (m *homeModel) sessionPromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.closeSessionPrompt()
		return m, nil
	case "enter":
		return m, m.sessionPromptSubmit()
	case "backspace", "ctrl+h":
		if len(m.sesBuf) > 0 {
			m.sesBuf = m.sesBuf[:len(m.sesBuf)-1]
		}
		return m, nil
	}
	if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
		m.sesBuf = append(m.sesBuf, msg.Runes...)
		return m, nil
	}
	return m, nil
}

// sessionPromptSubmit closes one step of a prompt: the field step hands the
// ref to the value step; the value step fills; the button step hands the
// text to the confirmation; and a confirmation only ever acts when the
// person answered sí — the sí she types on the screen is the --confirm of
// the CLI, and without it nothing is sent at all.
func (m *homeModel) sessionPromptSubmit() tea.Cmd {
	text := strings.TrimSpace(string(m.sesBuf))
	switch m.sesPrompt {
	case sesPromptField:
		if text == "" {
			return nil
		}
		m.sesRef = text
		m.sesPrompt = sesPromptValue
		m.sesBuf = nil
		return nil
	case sesPromptValue:
		if text == "" {
			return nil
		}
		field := m.sesRef
		m.closeSessionPrompt()
		data, err := json.Marshal(map[string]string{field: text})
		if err != nil {
			m.sesErr = "No se ha podido preparar el dato: " + err.Error()
			return nil
		}
		return m.runSesAction(func(ctx context.Context, s Sessions) (app.TramitarActionResultEnvelope, error) {
			return s.Fill(ctx, app.TramitarFillQuery{Session: m.sesID, Data: string(data)})
		})
	case sesPromptButton:
		if text == "" {
			return nil
		}
		m.sesRef = text
		m.sesPrompt = sesPromptClickConfirm
		m.sesBuf = nil
		return nil
	case sesPromptClickConfirm:
		confirmed := sessionYes(text)
		button := m.sesRef
		m.closeSessionPrompt()
		if !confirmed {
			return nil
		}
		return m.runSesAction(func(ctx context.Context, s Sessions) (app.TramitarActionResultEnvelope, error) {
			return s.Click(ctx, app.TramitarClickQuery{Session: m.sesID, Text: button, Confirm: true})
		})
	case sesPromptCloseConfirm:
		confirmed := sessionYes(text)
		m.closeSessionPrompt()
		if !confirmed {
			return nil
		}
		return m.runSesAction(func(ctx context.Context, s Sessions) (app.TramitarActionResultEnvelope, error) {
			return s.Close(ctx, app.TramitarSessionQuery{Session: m.sesID})
		})
	}
	return nil
}

// sessionYes answers whether the answer of a confirmation is the sí: s or
// sí, with or without the accent, the same word the CLI asks for.
func sessionYes(text string) bool {
	switch strings.ToLower(text) {
	case "s", "si", "sí":
		return true
	}
	return false
}

// closeSessionPrompt ends a prompt and drops its draft.
func (m *homeModel) closeSessionPrompt() {
	m.sesPrompt = sesPromptNone
	m.sesBuf = nil
	m.sesRef = ""
}

// sessionView renders the tramitar session screen: the catalog of trámites
// from which a session starts, or the live session — the phase with next
// and message_for_person, the fields without any value and without any
// forbidden field, the visible buttons, the live view URL of a remote
// session and what the actions did — with the prompt being answered, if
// any, kept visible at the end.
func (m *homeModel) sessionView() string {
	title := "Tramitar · sesión de trámite"
	if m.sesStage == sesLive {
		title = "Sesión de tramitar · " + m.sesStatus.Session.TramiteName
	}
	header := []string{"", "  " + title, ""}
	var body []string
	cursorRow := 0
	if m.sesLoading {
		body = append(body, "  cargando…")
	}
	if m.sesErr != "" {
		body = append(body, "  "+m.sesErr)
	}
	if m.sesStage == sesCatalog {
		body, cursorRow = m.sessionCatalogBody(body)
	} else {
		body = m.sessionLiveBody(body)
	}
	if m.sesPrompt != sesPromptNone {
		body = append(body, "", "  "+m.sessionPromptLine())
		cursorRow = len(body) - 1
	}
	footer := sessionFooterOf(m)
	height := m.height - len(header) - 1
	if height < 1 {
		height = 1
	}
	start, end := window(cursorRow, m.offset, len(body), height)
	m.offset = start
	return strings.Join(append(header, body[start:end]...), "\n") + "\n" + footer
}

// sessionCatalogBody renders the catalog stage: the honest note and one
// selectable line per trámite, with the cursor row it points at.
func (m *homeModel) sessionCatalogBody(body []string) ([]string, int) {
	cursorRow := 0
	if m.sesPrevNote != "" {
		body = append(body, "  "+m.sesPrevNote)
	}
	if m.sesNote != "" {
		body = append(body, "  "+m.sesNote)
	}
	if m.sesAction != "" {
		body = append(body, "  "+m.sesAction)
	}
	if len(m.sesCatalog.Entries) == 0 {
		return body, cursorRow
	}
	if len(body) > 0 {
		body = append(body, "")
	}
	for i, e := range m.sesCatalog.Entries {
		mark := "  "
		if i == m.cursor {
			mark = "> "
			cursorRow = len(body)
		}
		line := "  " + mark + e.Name
		hint := e.ID
		if e.Summary != nil && strings.TrimSpace(*e.Summary) != "" {
			hint = *e.Summary
		}
		body = append(body, line+"  "+hint)
	}
	return body, cursorRow
}

// sessionLiveBody renders the live session: the session and its phase, next
// and message_for_person, the fields as they are on the page (never a
// value, never a forbidden field), the visible buttons and what the last
// action did.
func (m *homeModel) sessionLiveBody(body []string) []string {
	s := m.sesStatus
	body = append(body,
		"  Trámite: "+s.Session.TramiteName+" ("+s.Session.TramiteID+")",
		"  Sesión: "+s.Session.ID,
		"  Proveedor: "+s.Session.Provider,
		"  Fase: "+string(s.Session.Phase),
	)
	if s.Session.ExpiresAt != "" {
		body = append(body, fmt.Sprintf("  Caduca: %s (%d minutos)", s.Session.ExpiresAt, s.Session.TTLMinutes))
	}
	if s.PageURL != "" {
		body = append(body, "  Página: "+s.PageURL)
	}
	// The live view URL only for a remote session and only when it exists:
	// it is for the person to open in her own browser. The interface never
	// launches anything, and the URL of connection never appears anywhere
	// (safeguard 7).
	if m.sesLiveURL != "" && s.Session.Provider != "" && s.Session.Provider != providerLocal {
		body = append(body, "  Vista en directo (ábrela en tu navegador): "+m.sesLiveURL)
	}
	body = append(body, "")
	if s.Next != "" {
		body = append(body, "  Ahora toca: "+s.Next)
	}
	if s.MessageForPerson != "" {
		body = append(body, "  Para la persona: "+s.MessageForPerson)
	}
	if s.MayReadDOM {
		fields := sessionShowableFields(s.Fields)
		body = append(body, "")
		if len(fields) == 0 {
			body = append(body, "  Campos: (ninguno en la página ahora mismo)")
		} else {
			body = append(body, "  Campos (nunca se enseña un valor):")
			for _, f := range fields {
				body = append(body, "    "+sessionFieldLine(f))
			}
		}
	} else {
		body = append(body, "", "  (en esta fase la página no se lee: nada de campos ni botones)")
	}
	if len(s.Buttons) > 0 {
		body = append(body, "", "  Botones:")
		for _, b := range s.Buttons {
			body = append(body, "    - "+b.Label)
		}
	}
	if m.sesAction != "" {
		body = append(body, "", "  Última acción: "+m.sesAction)
	}
	return body
}

// sessionShowableFields filters the fields of the live read to the ones a
// screen may show: app.TramitarFieldShowable rejects the forbidden fields
// (password, PIN, OTP, card, CVV, IBAN) and the file inputs, so they never
// appear here — the person does those in her own window.
func sessionShowableFields(fields []app.TramitarField) []app.TramitarField {
	out := make([]app.TramitarField, 0, len(fields))
	for _, f := range fields {
		if app.TramitarFieldShowable(f) {
			out = append(out, f)
		}
	}
	return out
}

// sessionFieldLine is one field the way the CLI renders it in status: its
// ref, its label (or its name, or sin etiqueta), its kind and whether it is
// required. The value is never there: it lives only in the window.
func sessionFieldLine(f app.TramitarField) string {
	label := strings.TrimSpace(f.Label)
	if label == "" {
		label = strings.TrimSpace(f.Name)
	}
	if label == "" {
		label = "(sin etiqueta)"
	}
	kind := f.Tag
	if f.Type != "" {
		kind += " " + f.Type
	}
	line := fmt.Sprintf("[%s] %s (%s", f.Ref, label, kind)
	if f.Required {
		line += ", obligatorio"
	}
	line += ")"
	if len(f.Options) > 0 {
		line += fmt.Sprintf(" (opciones: %s)", strings.Join(f.Options, ", "))
	}
	return line
}

// sessionPromptLine is the line of the prompt being answered.
func (m *homeModel) sessionPromptLine() string {
	switch m.sesPrompt {
	case sesPromptField:
		return "Campo (ref o etiqueta): " + string(m.sesBuf) + "█"
	case sesPromptValue:
		return "Valor para «" + m.sesRef + "»: " + string(m.sesBuf) + "█"
	case sesPromptButton:
		return "Botón a pulsar: " + string(m.sesBuf) + "█"
	case sesPromptClickConfirm:
		return "¿Pulsar «" + m.sesRef + "»? Solo si la persona ha dicho sí (s/n): " + string(m.sesBuf) + "█"
	case sesPromptCloseConfirm:
		return "¿Cerrar la sesión y borrar el perfil, las capturas y el fichero de conexión? (s/n): " + string(m.sesBuf) + "█"
	}
	return ""
}

// sessionFooterOf is the hint line of the session screen: what the keys do
// depends on the stage and on the prompt being answered.
func sessionFooterOf(m *homeModel) string {
	if m.sesPrompt != sesPromptNone {
		return "  enter  confirmar       esc  cancelar"
	}
	if m.sesStage == sesCatalog {
		return "  ↑/↓  mover       enter  iniciar la sesión       esc  volver       q  salir"
	}
	return "  s estado · r rellenar · p pulsar · c captura · x cerrar       esc  volver       q  salir"
}
