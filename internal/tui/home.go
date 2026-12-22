package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// view identifies which screen the model shows.
type view int

const (
	viewHome view = iota
	viewHelp
	viewUsage
	viewGroup
	viewNode
	viewSearch
	viewSession
)

// homeFooter is the hint line of the home screen, exactly the footer of the
// index of ARRANQUE §5.4 (S5).
const homeFooter = "  /  buscar en todo       ?  ayuda       q  salir"

// digitCommitDelay is how long the shortcut buffer waits for the next
// digit before it commits on its own, so a two-digit shortcut never eats a
// one-digit one in interactive use.
const digitCommitDelay = 800 * time.Millisecond

// digitTimeout commits the shortcut buffer when the person stops typing.
type digitTimeout struct{}

// Row is one line of the grouped index as the home screen shows it: its TUI
// shortcut number (0 = none), the display names it lists — the Spanish
// aliases of the commands (D-01) — and the one-line description a
// single-name row shows.
type Row struct {
	Number int
	Keys   []string
	Desc   string
}

// Section is one group of the grouped index as the home screen shows it.
type Section struct {
	Title string
	Rows  []Row
}

// homeModel is the home screen: the banner with its reveal, the name in
// block letters, the grouped index and the footer keys. It holds no
// business logic: the sections and the usage lookup come in from the cli
// package through the composition root (AGENTS.md §5.1).
type homeModel struct {
	sections  []Section
	usage     func(string) string
	width     int
	height    int
	nameLines []string
	banner    []string
	revealed  int
	animate   bool
	offset    int
	view      view
	usageLine string
	digits    string
	quitting  bool
	// loader builds the screens below the index; nil keeps the usage line
	// as the only screen of a row.
	loader Loader
	// groupIdx is the group the group screen shows, and cursor the line the
	// cursor of the current screen points at.
	groupIdx int
	cursor   int
	// node is the content of the node screen and loading its pending state.
	node    Node
	loading bool
	// stack holds the screens the person came from, and loadSeq the screen
	// generation a pending loader call belongs to.
	stack   []screenState
	loadSeq int
	// search screen (TUI-03): the searcher the composition root or Run
	// installs, the query being typed, the last answer of the use case and
	// its state.
	search       Searcher
	query        []rune
	searchResult app.SearchResult
	searching    bool
	submitted    bool
	searchErr    string
	// tramitar session screen (TRAMITA-07): the seam of the session use
	// cases, the stage (the catalog or the live session it opened), the
	// state the screen shows and the prompt being answered.
	sessions   Sessions
	sesStage   sesStage
	sesLoading bool
	sesErr     string
	sesNote    string
	sesAction  string
	sesCatalog app.TramitarListResult
	sesStatus  app.TramitarStatusResult
	sesID      string
	sesLiveURL string
	// sesPrevNote is the one-line note of a session a previous visit of the
	// screen left behind (JD-A-006): it names the session and the CLI
	// commands that consult or close it.
	sesPrevNote string
	sesPrompt   sesPrompt
	sesBuf      []rune
	sesRef      string
}

// Option tunes the home screen.
type Option func(*homeModel)

// WithoutAnimation skips the reveal of the banner: the whole drawing is
// there from the first frame. A test uses it to compare deterministic
// output; the interactive reveal stays the default.
func WithoutAnimation() Option {
	return func(m *homeModel) {
		m.animate = false
		if m.banner != nil {
			m.revealed = len(m.banner)
		}
	}
}

// WithSize fixes the terminal size upfront, before the first
// WindowSizeMsg arrives. A test uses it for deterministic output.
func WithSize(w, h int) Option {
	return func(m *homeModel) {
		m.resize(w, h)
	}
}

// NewHome builds the home screen: the banner with its reveal, the name in
// block letters, the grouped index and the footer keys.
func NewHome(sections []Section, usage func(string) string, opts ...Option) tea.Model {
	m := &homeModel{
		sections:  sections,
		usage:     usage,
		animate:   true,
		nameLines: strings.Split(renderName(), "\n"),
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// resize applies a terminal size, and chooses the banner once: the widest
// variant that fits, revealed instantly when the animation is skipped.
func (m *homeModel) resize(w, h int) tea.Cmd {
	m.width, m.height = w, h
	if m.banner == nil && bannerEnabled() {
		if art := bannerArt(w); art != nil {
			m.banner = art
			if m.animate {
				m.revealed = 1
				return tea.Tick(revealInterval, func(time.Time) tea.Msg { return bannerTick{} })
			}
			m.revealed = len(art)
		}
	}
	m.clampOffset()
	return nil
}

// Init starts the program; the reveal begins when the first size arrives.
func (m *homeModel) Init() tea.Cmd {
	return nil
}

// Update handles the messages of the home screen.
func (m *homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m, m.resize(msg.Width, msg.Height)
	case bannerTick:
		if m.banner != nil && m.revealed < len(m.banner) {
			m.revealed++
			if m.revealed < len(m.banner) {
				return m, tea.Tick(revealInterval, func(time.Time) tea.Msg { return bannerTick{} })
			}
		}
		return m, nil
	case digitTimeout:
		m.commitDigits()
		return m, nil
	case nodeMsg:
		m.loaded(msg)
		return m, nil
	case searchMsg:
		m.searchLoaded(msg)
		return m, nil
	case sesMsg:
		return m, m.sesLoaded(msg)
	case tea.KeyMsg:
		return m.keyUpdate(msg)
	}
	return m, nil
}

// keyUpdate handles one key press. q quits from every screen, ? opens the
// help over the current screen, and every other key depends on the screen
// the person is looking at.
func (m *homeModel) keyUpdate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "q":
		// On the search box `q` is a character of the query; on the prompt of
		// the tramitar session screen too. searchKey and sessionKey decide
		// when the results or the answer are already being typed.
		if m.view == viewSearch || m.sessionPromptOpen() {
			break
		}
		m.quitting = true
		return m, tea.Quit
	case "?":
		// In the query box `?` is a character of the query; searchKey takes
		// it like any other one, and so does the prompt of the session
		// screen; the help opens from the home screen (JD-A-006).
		if m.view == viewSearch || m.sessionPromptOpen() {
			break
		}
		m.push()
		m.digits = ""
		m.view = viewHelp
		return m, nil
	}
	if m.view != viewHome {
		return m.screenKey(msg)
	}
	switch msg.String() {
	case "esc", "backspace":
		m.quitting = true
		return m, tea.Quit
	case "/":
		m.digits = ""
		m.openSearch()
		return m, nil
	case "up", "k":
		m.scroll(-1)
		return m, nil
	case "down", "j":
		m.scroll(1)
		return m, nil
	case "pgup":
		m.scroll(-m.bodyHeight())
		return m, nil
	case "pgdown":
		m.scroll(m.bodyHeight())
		return m, nil
	case "enter":
		m.commitDigits()
		return m, nil
	}
	// Digits are shortcuts of the index, so they only count on the home
	// screen: typing one while reading the help or a screen below the index
	// must not open another row behind the person's back.
	if len(msg.Runes) == 1 && msg.Runes[0] >= '0' && msg.Runes[0] <= '9' {
		m.digits += string(msg.Runes[0])
		return m, tea.Tick(digitCommitDelay, func(time.Time) tea.Msg { return digitTimeout{} })
	}
	m.digits = ""
	return m, nil
}

// commitDigits opens the screen of the row whose shortcut the person typed,
// if any: the group it belongs to with that row under the cursor, or its
// usage line when no loader is installed.
func (m *homeModel) commitDigits() {
	n, err := strconv.Atoi(m.digits)
	m.digits = ""
	if err != nil || n <= 0 {
		return
	}
	for gi, s := range m.sections {
		for ri, r := range s.Rows {
			if r.Number != n {
				continue
			}
			if m.loader == nil {
				m.openRowUsage(r.Keys[0])
				return
			}
			m.openGroup(gi, ri)
			return
		}
	}
}

// scroll moves the body of the home screen, never past its ends.
func (m *homeModel) scroll(lines int) {
	m.offset += lines
	m.clampOffset()
}

// clampOffset keeps the scroll position inside the content.
func (m *homeModel) clampOffset() {
	max := len(m.contentLines()) - m.bodyHeight()
	if max < 0 {
		max = 0
	}
	if m.offset > max {
		m.offset = max
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// bodyHeight is how many lines of content fit above the footer.
func (m *homeModel) bodyHeight() int {
	h := m.height - 1
	if h < 1 {
		h = 1
	}
	return h
}

// contentLines is the whole scrollable content of the home screen: name,
// banner and index, exactly the block the cli package prints minus the
// header line the banner replaces.
func (m *homeModel) contentLines() []string {
	var lines []string
	if m.banner != nil {
		lines = append(lines, m.nameLines...)
		lines = append(lines, "") // keeps the pale letters off the cream tiles
		lines = append(lines, m.banner[:m.revealed]...)
		lines = append(lines, "")
	}
	return append(lines, indexLines(m.sections)...)
}

// indexLines renders the grouped index, with the same layout the cli
// package prints: the title of the group, its rows with their shortcut
// number and their display names.
func indexLines(sections []Section) []string {
	lines := make([]string, 0, len(sections)*4)
	for _, s := range sections {
		title := "  " + s.Title
		if colorEnabled() {
			title = lipgloss.NewStyle().Bold(true).Render(title)
		}
		lines = append(lines, title)
		for _, r := range s.Rows {
			number := ""
			if r.Number > 0 {
				number = strconv.Itoa(r.Number)
			}
			if len(r.Keys) == 1 {
				lines = append(lines, fmt.Sprintf("   %2s  %-11s %s", number, r.Keys[0], r.Desc))
				continue
			}
			lines = append(lines, fmt.Sprintf("   %2s  %s", number, strings.Join(r.Keys, " · ")))
		}
		lines = append(lines, "")
	}
	return lines
}

// View renders the current screen. A quit keeps rendering the last frame,
// so the screen stays visible when the program ends.
func (m *homeModel) View() string {
	if m.width == 0 {
		return ""
	}
	switch m.view {
	case viewHelp:
		return m.helpView()
	case viewUsage:
		return m.usageView()
	case viewGroup:
		return m.groupView()
	case viewNode:
		return m.nodeView()
	case viewSearch:
		return m.searchView()
	case viewSession:
		return m.sessionView()
	default:
		return m.homeView()
	}
}

// homeView renders the scrollable body and the pinned footer.
func (m *homeModel) homeView() string {
	lines := m.contentLines()
	bodyH := m.bodyHeight()
	top := m.offset
	if top > len(lines)-bodyH {
		top = len(lines) - bodyH
	}
	if top < 0 {
		top = 0
	}
	end := top + bodyH
	if end > len(lines) {
		end = len(lines)
	}
	footer := homeFooter
	if m.digits != "" {
		footer += "   atajo: " + m.digits
	}
	return strings.Join(lines[top:end], "\n") + "\n" + footer
}

// helpView renders the help of the keys.
func (m *homeModel) helpView() string {
	lines := []string{
		"",
		"  Ayuda",
		"",
		"  <número>   abrir el grupo de esa fila del índice",
		"  ↑/↓, j/k   mover el cursor del grupo o de la pantalla",
		"  enter      abrir el comando o la línea seleccionada",
		"  esc        volver un nivel (o salir desde el inicio)",
		"  pgup/pgdn  recorrer la pantalla",
		"  ?          esta ayuda",
		"  q          salir",
		"",
		"  /          buscar en todo",
	}
	return strings.Join(lines, "\n") + "\n" + homeFooter
}

// usageView renders the usage line of the selected row when no loader is
// installed.
func (m *homeModel) usageView() string {
	lines := []string{
		"",
		"  Uso: " + m.usageLine,
		"",
		"  Todavía no hay pantalla para esta fila; esta es su línea de uso.",
		"  Pulsa esc para volver al inicio.",
	}
	return strings.Join(lines, "\n") + "\n" + homeFooter
}
