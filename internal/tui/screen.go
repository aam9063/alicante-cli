package tui

// This file declares the screens below the index (TUI-01): a group screen
// lists the commands of one group of the index, and a node screen shows the
// data one command lends to the interface. The interface holds no business
// logic and never reaches a source itself: the composition root supplies a
// Loader over internal/app, and the screens only render what it returns
// (AGENTS.md §5.1); the search screen of TUI-03 reads the same way, through
// the Searcher of search.go.

import (
	"context"
	"time"
)

// LoadTimeout bounds every call a screen makes through the loader, so a
// source that hangs cannot freeze the interface: the call ends with an error
// and the screen shows it in its note line.
const LoadTimeout = 30 * time.Second

// Loader builds the screen of one index row on demand, from the key the row
// carries (the Spanish name of the command, D-01). The composition root
// supplies it; internal/tui never imports a source, internal/app or
// internal/cli.
type Loader func(ctx context.Context, key string) (Node, error)

// Node is the content of one screen: a title, the free lines a listing
// shows, the selectable items that drill further down, and a note for the
// freshness of the data, an error or a footnote.
type Node struct {
	Title string
	Lines []string
	Items []Item
	Note  string
	// Anchors lists the indexes into Lines where a section of a long text
	// begins (TUI-02: the articles of a norm). When it is set, up and down
	// walk the screen section by section, inside the same screen, keeping
	// the section the person is reading visible.
	Anchors []int
}

// Item is one selectable line of a screen. Next loads the screen the item
// opens; a nil Next makes the item a leaf the screen only lists.
type Item struct {
	Label string
	Hint  string
	Next  func(ctx context.Context) (Node, error)
}

// WithLoader installs the loader of the screens below the index.
func WithLoader(l Loader) Option {
	return func(m *homeModel) { m.loader = l }
}
