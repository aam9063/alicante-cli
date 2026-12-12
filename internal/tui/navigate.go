package tui

// This file holds the screens below the index of TUI-01: the group screen,
// which lists the commands of one group with the usage line of the row under
// the cursor, and the node screen, which renders the data one command lends
// to the interface. Navigation is a stack: a digit opens the group of its
// row on the home screen, Enter opens the command, and esc goes back one
// level until the home screen, where esc quits.

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// screenFooter is the hint line of the screens below the index.
const screenFooter = "  ↑/↓  mover       enter  abrir       esc  volver       q  salir"

// nodeMsg carries the result of one loader call back to the model. seq is the
// screen generation that started it, so a result that arrives after the person
// left that screen is dropped instead of landing on another one.
type nodeMsg struct {
	seq  int
	node Node
	err  error
}

// screenState is one level of the navigation stack: the view and what it
// needs to draw itself again when the person comes back to it.
type screenState struct {
	view      view
	groupIdx  int
	cursor    int
	offset    int
	node      Node
	usageLine string
}

// push saves the current screen and clears the cursor of the new level.
func (m *homeModel) push() {
	m.stack = append(m.stack, screenState{
		view:      m.view,
		groupIdx:  m.groupIdx,
		cursor:    m.cursor,
		offset:    m.offset,
		node:      m.node,
		usageLine: m.usageLine,
	})
	m.cursor, m.offset = 0, 0
	m.loadSeq++
}

// pop restores the screen below, and reports whether there was one.
func (m *homeModel) pop() bool {
	if len(m.stack) == 0 {
		return false
	}
	s := m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	m.view, m.groupIdx, m.cursor = s.view, s.groupIdx, s.cursor
	m.offset, m.node, m.usageLine = s.offset, s.node, s.usageLine
	m.loading = false
	m.loadSeq++
	return true
}

// section is the group the group screen shows.
func (m *homeModel) section() Section {
	if m.groupIdx < 0 || m.groupIdx >= len(m.sections) {
		return Section{}
	}
	return m.sections[m.groupIdx]
}

// openGroup opens the group of a row with that row under the cursor.
func (m *homeModel) openGroup(groupIdx, rowIdx int) {
	m.push()
	m.groupIdx, m.cursor = groupIdx, rowIdx
	m.view = viewGroup
}

// openRowUsage is the screen of a row when no loader is installed: the
// usage line the cli package hands in.
func (m *homeModel) openRowUsage(key string) {
	line := ""
	if m.usage != nil {
		line = m.usage(key)
	}
	if line == "" {
		line = "alicante " + key
	}
	m.push()
	m.usageLine = line
	m.view = viewUsage
}

// enter opens what the cursor points at: the command of the highlighted row
// on a group screen, or the item of the highlighted line on a node screen.
func (m *homeModel) enter() tea.Cmd {
	switch m.view {
	case viewGroup:
		s := m.section()
		if m.cursor < 0 || m.cursor >= len(s.Rows) {
			return nil
		}
		key := s.Rows[m.cursor].Keys[0]
		if m.loader == nil {
			m.openRowUsage(key)
			return nil
		}
		return m.load(key)
	case viewNode:
		if m.cursor < 0 || m.cursor >= len(m.node.Items) {
			return nil
		}
		next := m.node.Items[m.cursor].Next
		if next == nil {
			return nil
		}
		m.push()
		m.node = Node{Title: m.node.Items[m.cursor].Label}
		return m.loadNode(next)
	}
	return nil
}

// load starts the loader of one row and shows the loading state meanwhile.
func (m *homeModel) load(key string) tea.Cmd {
	loader := m.loader
	if loader == nil {
		return nil
	}
	m.push()
	m.node = Node{Title: key}
	m.view = viewNode
	return m.loadNode(func(ctx context.Context) (Node, error) { return loader(ctx, key) })
}

// loadNode runs one loader with a bounded context, so a source that hangs
// cannot freeze the interface.
func (m *homeModel) loadNode(next func(context.Context) (Node, error)) tea.Cmd {
	m.loading = true
	seq := m.loadSeq
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), LoadTimeout)
		defer cancel()
		node, err := next(ctx)
		return nodeMsg{seq: seq, node: node, err: err}
	}
}

// loaded applies the result of a loader call, unless the person already left
// the screen that started it.
func (m *homeModel) loaded(msg nodeMsg) {
	if msg.seq != m.loadSeq {
		return
	}
	m.loading = false
	if msg.err != nil {
		m.node.Note = msg.err.Error()
		return
	}
	title := m.node.Title
	m.node = msg.node
	if m.node.Title == "" {
		m.node.Title = title
	}
}

// selectable is how many lines of the current screen the cursor can reach.
func (m *homeModel) selectable() int {
	switch m.view {
	case viewGroup:
		return len(m.section().Rows)
	case viewNode:
		return len(m.node.Items)
	}
	return 0
}

// move walks the cursor, or the body when the screen has nothing to select.
func (m *homeModel) move(d int) {
	n := m.selectable()
	if n == 0 {
		m.offset += d
		if m.offset < 0 {
			m.offset = 0
		}
		return
	}
	m.cursor += d
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > n-1 {
		m.cursor = n - 1
	}
}

// screenKey handles one key press on a screen below the index.
func (m *homeModel) screenKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "backspace":
		if !m.pop() {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	case "enter":
		return m, m.enter()
	case "up", "k":
		m.move(-1)
		return m, nil
	case "down", "j":
		m.move(1)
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
	return m, nil
}

// groupView renders one group of the index with the usage line of the row
// under the cursor pinned above the footer.
func (m *homeModel) groupView() string {
	s := m.section()
	header := []string{"", "  " + s.Title, ""}
	rows := make([]string, 0, len(s.Rows))
	for i, r := range s.Rows {
		mark := "  "
		if i == m.cursor {
			mark = "> "
		}
		number := ""
		if r.Number > 0 {
			number = fmt.Sprintf("%d", r.Number)
		}
		if len(r.Keys) == 1 {
			rows = append(rows, fmt.Sprintf("  %s%2s  %-11s %s", mark, number, r.Keys[0], r.Desc))
			continue
		}
		rows = append(rows, fmt.Sprintf("  %s%2s  %s", mark, number, strings.Join(r.Keys, " · ")))
	}
	height := m.height - len(header) - 2
	if height < 1 {
		height = 1
	}
	start, end := window(m.cursor, m.offset, len(rows), height)
	m.offset = start
	usage := ""
	if s.Rows != nil && m.cursor < len(s.Rows) {
		usage = m.usageOf(s.Rows[m.cursor].Keys[0])
	}
	body := append(header, rows[start:end]...)
	pinned := "  Uso: " + usage
	if usage == "" {
		pinned = ""
	}
	return strings.Join(append(body, pinned), "\n") + "\n" + screenFooter
}

// usageOf returns the usage line of one key through the function the cli
// package hands in, with a fallback that is still true.
func (m *homeModel) usageOf(key string) string {
	if m.usage != nil {
		if line := m.usage(key); line != "" {
			return line
		}
	}
	return "alicante " + key
}

// nodeView renders one screen of data: its title, the note with the
// freshness or the error of the source, its lines and its items.
func (m *homeModel) nodeView() string {
	header := []string{"", "  " + m.node.Title, ""}
	var body []string
	if m.loading {
		body = append(body, "  cargando…")
	}
	if !m.loading && m.node.Note != "" {
		body = append(body, "  "+m.node.Note)
	}
	for _, l := range m.node.Lines {
		body = append(body, "  "+l)
	}
	if len(m.node.Lines) > 0 && len(m.node.Items) > 0 {
		body = append(body, "")
	}
	cursorRow := len(body)
	for i, it := range m.node.Items {
		mark := "  "
		if i == m.cursor {
			mark = "> "
		}
		line := "  " + mark + it.Label
		if it.Hint != "" {
			line += "  " + it.Hint
		}
		body = append(body, line)
		if i == m.cursor {
			cursorRow = len(body) - 1
		}
	}
	if len(body) == 0 {
		body = append(body, "  (sin resultados)")
	}
	height := m.height - len(header) - 1
	if height < 1 {
		height = 1
	}
	start, end := window(cursorRow, m.offset, len(body), height)
	m.offset = start
	return strings.Join(append(header, body[start:end]...), "\n") + "\n" + screenFooter
}

// window returns the slice of total lines that fits in height and keeps the
// cursor line visible, starting from the requested offset.
func window(cursor, offset, total, height int) (int, int) {
	if height < 1 || total <= 0 {
		return 0, 0
	}
	if cursor < offset {
		offset = cursor
	}
	if cursor >= offset+height {
		offset = cursor - height + 1
	}
	if max := total - height; offset > max {
		offset = max
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + height
	if end > total {
		end = total
	}
	return offset, end
}
