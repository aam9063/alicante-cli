package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// This file holds the grouped index of ARRANQUE §5.4 (UX-02): its groups,
// its rows with the TUI shortcut numbers, and the renderer that prints it.
// The golden file internal/cli/testdata/golden/index.txt is the contract: a
// change here is a change of the printed index and has to be deliberate.

// group is one section of the index. The id is also the topic of
// `alicante help TEMA` and the cobra group id.
type group struct {
	id    string
	title string
	rows  []row
}

// row is one line of the index. number is the TUI shortcut (0 = no shortcut,
// like the tools group); keys are the display names, which are the Spanish
// aliases of the commands (D-01). A row with a single key shows the command
// description; a row with several keys just lists the commands.
type row struct {
	number int
	keys   []string
}

// indexGroups is the fixed order of the index; a test compares the rendered
// output with the golden, so this order is frozen.
var indexGroups = []group{
	{
		id:    "citas",
		title: "CITAS Y TRÁMITES",
		rows: []row{
			{number: 1, keys: []string{"cita"}},
			{number: 2, keys: []string{"tramites"}},
			{number: 3, keys: []string{"tramitar"}},
			{number: 4, keys: []string{"acceder"}},
		},
	},
	{
		id:    "normativa",
		title: "NORMATIVA Y PUBLICACIONES",
		rows: []row{
			{number: 5, keys: []string{"normativa"}},
			{number: 6, keys: []string{"urbanismo"}},
			{number: 7, keys: []string{"edictos"}},
			{number: 8, keys: []string{"boletin"}},
			// The news listing and the agenda of the portal (PUB-01): no
			// TUI shortcut of their own, so the frozen numbers never move.
			{number: 0, keys: []string{"noticias", "agenda"}},
		},
	},
	{
		id:    "empleo",
		title: "EMPLEO PÚBLICO",
		rows: []row{
			{number: 9, keys: []string{"oposiciones"}},
			{number: 10, keys: []string{"bolsas"}},
		},
	},
	{
		id:    "vivienda",
		title: "VIVIENDA",
		rows: []row{
			{number: 11, keys: []string{"vivienda"}},
		},
	},
	{
		id:    "deportes",
		title: "DEPORTES",
		rows: []row{
			{number: 12, keys: []string{"calendario"}},
			{number: 13, keys: []string{"cursos"}},
			{number: 14, keys: []string{"pista"}},
			{number: 15, keys: []string{"reservar"}},
			{number: 16, keys: []string{"escolar"}},
			{number: 17, keys: []string{"entidades"}},
			// The facilities and account rows (DEP-03): no TUI shortcut of
			// their own, so the frozen shortcut numbers of the index never
			// move.
			{number: 0, keys: []string{"instalaciones", "cuenta", "natacion", "precios", "devoluciones"}},
		},
	},
	{
		id:    "dinero",
		title: "AYUNTAMIENTO Y DINERO PÚBLICO",
		rows: []row{
			{number: 18, keys: []string{"pleno"}},
			{number: 19, keys: []string{"contratos"}},
			{number: 20, keys: []string{"subvenciones"}},
			{number: 21, keys: []string{"presupuesto"}},
			{number: 22, keys: []string{"tributos"}},
			{number: 23, keys: []string{"plazo"}},
			// The calendar row itself (SEDE-02): no TUI shortcut of its own,
			// so the frozen shortcut numbers of the index never move.
			{number: 0, keys: []string{"inhabiles"}},
		},
	},
	{
		id:    "ciudad",
		title: "CIUDAD",
		rows: []row{
			{number: 24, keys: []string{"bus", "tram", "parking", "aire", "playas"}},
		},
	},
	{
		id:    "vida-diaria",
		title: "VIDA DIARIA",
		rows: []row{
			{number: 25, keys: []string{"farmacias"}},
			{number: 26, keys: []string{"reciclaje"}},
			{number: 27, keys: []string{"agua"}},
			{number: 28, keys: []string{"zbe"}},
			{number: 29, keys: []string{"grua"}},
			{number: 30, keys: []string{"equipamientos"}},
			{number: 31, keys: []string{"calle", "objetos-perdidos", "aviso"}},
		},
	},
	{
		id:    "herramientas",
		title: "HERRAMIENTAS",
		rows: []row{
			{number: 0, keys: []string{"buscar", "vigilar", "doctor", "mcp", "skills", "schema"}},
		},
	},
}

// topics are the valid topics of `alicante help TEMA` (S8), in index order.
func topics() []string {
	out := make([]string, 0, len(indexGroups))
	for _, g := range indexGroups {
		out = append(out, g.id)
	}
	return out
}

// IndexRow is one line of the grouped index in the shape another surface
// reads it through the composition root (UX-01): number is the TUI shortcut
// (0 = none), keys are the display names — the Spanish aliases of the
// commands (D-01) — and desc is the one-line description a single-name row
// shows.
type IndexRow struct {
	Number int
	Keys   []string
	Desc   string
}

// IndexGroup is one section of the grouped index in the same shape.
type IndexGroup struct {
	ID    string
	Title string
	Rows  []IndexRow
}

// homeGroups returns the grouped index in the exported shape the
// composition root hands to the TUI home (UX-01). This file owns the index
// of ARRANQUE §5.4: the data stays here, and internal/cli keeps its own
// rendering of it.
// IndexGroupsForHome returns the grouped index the TUI home shows, built
// from the real command tree. The composition root hands these groups to the
// TUI and its tests use the same accessor, so a row that the conversion
// dropped fails a test instead of vanishing from the screen.
func IndexGroupsForHome(version string) []IndexGroup {
	return homeGroups(newBuilder(version))
}

func homeGroups(b *builder) []IndexGroup {
	out := make([]IndexGroup, 0, len(indexGroups))
	for _, g := range indexGroups {
		ig := IndexGroup{ID: g.id, Title: g.title, Rows: make([]IndexRow, 0, len(g.rows))}
		for _, r := range g.rows {
			ir := IndexRow{Number: r.number, Keys: append([]string{}, r.keys...)}
			if len(r.keys) == 1 {
				if d, err := b.descriptionOf(r.keys[0]); err == nil {
					ir.Desc = d
				}
			}
			ig.Rows = append(ig.Rows, ir)
		}
		out = append(out, ig)
	}
	return out
}

// indexHeader is the first line; the version completes it.
const indexHeader = "ALICANTE-CLI · el Ayuntamiento de Alicante desde la terminal       v%s"

// indexFooter is the hint line of the TUI keys; it belongs to the index
// because UX-01 renders the same block as the home screen.
const indexFooter = "  /  buscar en todo       ?  ayuda       q  salir"

// descriptionOf resolves an index key (a Spanish alias or a command name) to
// the one-line description of its command. It fails when a row points at a
// command that does not exist, so a typo in the index data can never ship.
func (b *builder) descriptionOf(key string) (string, error) {
	c, ok := b.byDisplay[key]
	if !ok {
		return "", fmt.Errorf("index row key %q does not match any registered command", key)
	}
	return c.Short, nil
}

// renderIndex writes the whole grouped index, exactly the block of ARRANQUE
// §5.4.
func (b *builder) renderIndex(w io.Writer) error {
	if _, err := fmt.Fprintf(w, indexHeader+"\n\n", b.version); err != nil {
		return err
	}
	for _, g := range indexGroups {
		if err := b.renderSection(w, g); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, indexFooter)
	return err
}

// renderSection writes one group: the title line and its rows. `alicante
// help TEMA` prints the same section, so the guide and the index never
// diverge.
func (b *builder) renderSection(w io.Writer, g group) error {
	if _, err := fmt.Fprintf(w, "  %s\n", g.title); err != nil {
		return err
	}
	for _, r := range g.rows {
		number := ""
		if r.number > 0 {
			number = strconv.Itoa(r.number)
		}
		if len(r.keys) == 1 {
			desc, err := b.descriptionOf(r.keys[0])
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "   %2s  %-11s %s\n", number, r.keys[0], desc); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "   %2s  %s\n", number, strings.Join(r.keys, " · ")); err != nil {
			return err
		}
	}
	return nil
}

// groupByID returns the index group with that id, if it exists.
func groupByID(id string) (group, bool) {
	for _, g := range indexGroups {
		if g.id == id {
			return g, true
		}
	}
	return group{}, false
}

// rowKeys returns every display name the index shows, for the P-14 test.
func rowKeys() map[string]bool {
	keys := map[string]bool{}
	for _, g := range indexGroups {
		for _, r := range g.rows {
			for _, k := range r.keys {
				keys[k] = true
			}
		}
	}
	return keys
}
