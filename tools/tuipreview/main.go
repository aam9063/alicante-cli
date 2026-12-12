// Command tuipreview renders the frames of the terminal interface to stdout,
// without a terminal: the home screen at 80x24 and 120x40, the group screen of
// one shortcut and the detail of one command. It is how a person reviews the
// banner, the index layout and the screens below it in a chat, a document or a
// screenshot, and how `make preview` shows them (AGENTS.md §2).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/cli"
	"github.com/aam9063/alicante-cli/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func sections() []tui.Section {
	var out []tui.Section
	for _, g := range cli.IndexGroupsForHome("0.1.0") {
		s := tui.Section{Title: g.Title}
		for _, r := range g.Rows {
			s.Rows = append(s.Rows, tui.Row{Number: r.Number, Keys: r.Keys, Desc: r.Desc})
		}
		out = append(out, s)
	}
	return out
}

func loader(a *app.App) tui.Loader {
	return func(ctx context.Context, key string) (tui.Node, error) {
		if key != "cita" {
			return tui.Node{}, fmt.Errorf("«%s» todavía no tiene pantalla", key)
		}
		res, err := a.AppointmentServices(ctx, app.ServicesQuery{Limit: 8})
		if err != nil {
			return tui.Node{Title: "Cita previa"}, err
		}
		n := tui.Node{Title: "Cita previa · servicios", Note: "fuente: " + res.Meta.Source + " · leído: " + res.Meta.RetrievedAt}
		for _, s := range res.Services {
			item := tui.Item{Label: strings.TrimSpace(s.Area + " · " + s.Name)}
			if s.PhoneOnly {
				item.Hint = "solo por teléfono"
			} else {
				item.Hint = "días con hueco"
			}
			n.Items = append(n.Items, item)
		}
		return n, nil
	}
}

// screen is one frame of the interface and the name of the screen it shows.
type screen struct {
	title string
	frame string
}

func main() {
	htmlPath := flag.String("html", "", "escribe las pantallas a un fichero HTML con el color exacto")
	pngPath := flag.String("png", "", "escribe el dibujo del banner a un PNG")
	scale := flag.Int("scale", 8, "píxeles por celda del PNG")
	flag.Parse()
	if *htmlPath != "" || *pngPath != "" {
		// Los ficheros llevan el color real: NO_COLOR los dejaría en sombras.
		_ = os.Unsetenv("NO_COLOR")
	}
	a := app.New("0.1.0")
	defer func() { _ = a.Close() }()
	usage := func(k string) string { return "alicante " + k + " --help" }
	model := func(w, h int) tea.Model {
		return tui.NewHome(sections(), usage, tui.WithoutAnimation(), tui.WithSize(w, h), tui.WithLoader(loader(a)))
	}
	var screens []screen
	show := func(title string, m tea.Model) {
		screens = append(screens, screen{title: title, frame: m.View()})
		fmt.Printf("=== %s ===\n%s\n\n", title, m.View())
	}
	show("inicio 80x24", model(80, 24))
	show("inicio 120x40", model(120, 40))
	m := model(80, 24)
	for _, msg := range []tea.Msg{
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}},
		tea.KeyMsg{Type: tea.KeyEnter},
	} {
		next, _ := m.Update(msg)
		m = next
	}
	show("pantalla del grupo (atajo 1)", m)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next
	}
	show("detalle de cita (capturas)", m)

	if *htmlPath != "" {
		if err := writeHTML(*htmlPath, "alicante · pantallas de la terminal", screens); err != nil {
			fmt.Fprintf(os.Stderr, "alicante: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("HTML con color: %s\n", *htmlPath)
	}
	if *pngPath != "" {
		if err := writeBannerPNG(*pngPath, screens[1].frame, *scale); err != nil {
			fmt.Fprintf(os.Stderr, "alicante: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("PNG del banner: %s\n", *pngPath)
	}
}
