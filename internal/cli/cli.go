package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// RunTUI opens the TUI home (UX-01). The composition root (cmd/alicante)
// installs the Bubbletea program here; internal/cli cannot import
// internal/tui (AGENTS.md §5.1), so the home crosses this hook. A nil hook —
// the tests, the MCP server, every other caller — keeps printing the grouped
// index.
var RunTUI func(stdin io.Reader, stdout, stderr io.Writer, groups []IndexGroup, usage func(string) string) int

// Main runs the CLI and returns the process exit code. Everything it prints
// goes to the two streams it is given: results to stdout, diagnostics to
// stderr (S9). Outside a terminal the same code runs, so an agent or a CI
// sees exactly the text mode of this function. The one exception is a person
// at a terminal: `alicante` with no arguments and no JSON contract flag opens
// the TUI home (UX-01, S8) through the RunTUI hook the composition root
// installs.
func Main(version string, args []string, stdout, stderr io.Writer) int {
	// The debug log of AGENTS.md §2 (DEUDA-01 S1): with ALICANTE_DEBUG on,
	// every run says it is on and repeats its arguments, so a captured
	// stderr explains what the run was. The argv goes through the redaction
	// of argv_redact.go first (JD-A-001): a secret flag value — the MCP
	// bearer token of `mcp --http --token …` — is masked as `***`, so the
	// captured log never carries it. The line goes to the same stderr
	// stream the other diagnostics use, never to stdout. With the variable
	// unset this line disappears and the two streams stay byte for byte the
	// ones of today.
	output.DebugfTo(stderr, "alicante %s: argv %v", version, redactArgv(args))
	root := New(version)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return 0
	}
	e, typed := errsAs(err)
	if !typed {
		e = errs.New(errs.TypeUsage, "Uso incorrecto. Ejecuta `alicante help` para ver el índice de comandos.")
		e.Detail = err.Error()
	}
	if jsonRequested(root) {
		if err := errs.JSON(stdout, e); err != nil {
			_ = output.Warnf(stderr, "%v", err)
		}
	} else {
		_ = output.Warnf(stderr, "%s", e.Message)
		if e.Detail != "" {
			_ = output.Warnf(stderr, "%s", e.Detail)
		}
	}
	return errs.ExitCode(e.Type)
}

// errsAs reports whether err is a typed error of internal/errs.
func errsAs(err error) (*errs.Error, bool) {
	var e *errs.Error
	ok := errors.As(err, &e)
	return e, ok
}

// jsonRequested reports whether the caller asked for the --json contract on
// the root persistent flags.
func jsonRequested(root *cobra.Command) bool {
	return flagRequested(root, "json")
}

// jsonlRequested lives in notices.go, where PUB-01 registered it.

// flagRequested reports whether that persistent boolean flag is set.
func flagRequested(root *cobra.Command, name string) bool {
	f := root.PersistentFlags().Lookup(name)
	if f == nil {
		return false
	}
	value, err := root.PersistentFlags().GetBool(name)
	return err == nil && value
}

// tuiRequested reports whether `alicante` runs for a person: the TUI hook is
// installed, the JSON contract flags are unset and both stdio ends are
// terminals. In a pipe, in CI or for an agent it is false, and the caller
// prints the grouped index (S8). NO_COLOR and ALICANTE_NO_BANNER never reach
// this decision: they only change what the home screen draws.
func (b *builder) tuiRequested(c *cobra.Command, out io.Writer) bool {
	return RunTUI != nil && !jsonRequested(c) && !jsonlRequested(c) &&
		stdinIsTerminal() && writerIsTerminal(out)
}

// stdinIsTerminal reports whether the process stdin is a terminal.
func stdinIsTerminal() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd())
}

// writerIsTerminal reports whether w is the real stdout file of the process
// at a terminal; a captured writer (a pipe, a buffer) never is.
func writerIsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// usageLineOf returns the usage line of a display name from the real cobra
// tree, for the shortcut rows of the TUI (UX-01): the TUI never reads the
// tree itself, the cli package hands the lookup in.
func usageLineOf(root *cobra.Command) func(string) string {
	return func(display string) string {
		c := findByInvocation(root, display)
		if c == nil {
			return ""
		}
		return c.UseLine()
	}
}

// New builds the root command tree of alicante with the version shown in the
// index header. Release builds override the version with
// -ldflags "-X main.version=<tag>".
func New(version string) *cobra.Command {
	b := newBuilder(version)
	addCommonFlags(b.root)
	registerHelp(b)

	// Cobra validates leftover arguments against subcommands before the
	// root runs, so the unknown-command error of the index is produced here,
	// in Spanish, with the usage code (S4).
	b.root.Args = func(c *cobra.Command, args []string) error {
		if len(args) > 0 {
			return errs.Newf(errs.TypeUsage, "Comando desconocido: «%s». Ejecuta `alicante help` para ver el índice.", args[0])
		}
		return nil
	}
	b.root.RunE = func(c *cobra.Command, args []string) error {
		out := c.OutOrStdout()
		if b.tuiRequested(c, out) {
			code := RunTUI(os.Stdin, out, c.ErrOrStderr(), homeGroups(b), usageLineOf(b.root))
			if code != 0 {
				return errs.Newf(errs.TypeInternal, "La interfaz no pudo abrirse (código %d).", code)
			}
			return nil
		}
		return b.renderIndex(out)
	}
	b.root.SetHelpFunc(helpFunc(b))
	b.root.PersistentPreRunE = checkLang
	return b.root
}

// checkLang refuses a --lang the CLI does not know and warns that va is not
// translated yet, before the body of any command runs (D-09).
func checkLang(c *cobra.Command, _ []string) error {
	lang, err := c.Flags().GetString("lang")
	if err != nil {
		return usageFlag(err)
	}
	switch lang {
	case config.LangSpanish:
		return nil
	case config.LangValencian:
		if quiet, err := c.Flags().GetBool("quiet"); err == nil && quiet {
			return nil
		}
		return output.Warnf(c.ErrOrStderr(), "La salida todavía no está traducida al valenciano: va en castellano.")
	default:
		return errs.Newf(errs.TypeUsage, "Idioma desconocido: «%s». Los valores de --lang son es y va.", lang)
	}
}

// addCommonFlags registers the common flags of ARRANQUE §5.2 as persistent
// flags, so every command accepts them from day one. The bodies of the waves
// 2-8 read them.
func addCommonFlags(root *cobra.Command) {
	fs := root.PersistentFlags()
	fs.Bool("json", false, "escribe la salida como JSON del contrato")
	fs.Bool("jsonl", false, "escribe la salida como JSONL, un resultado por línea")
	fs.Int("limit", 0, "limita el número de resultados")
	fs.String("since", "", "solo resultados desde esta fecha (AAAA-MM-DD)")
	fs.String("until", "", "solo resultados hasta esta fecha (AAAA-MM-DD)")
	fs.String("grep", "", "filtra por texto plano, sin expresiones regulares")
	fs.Bool("refresh", false, "ignora la caché y vuelve a consultar la fuente")
	fs.Bool("offline", false, "usa solo la caché y el índice local, sin red")
	fs.String("lang", "es", "idioma de la salida: es o va; va aún no está traducido y sale en castellano")
	fs.Bool("quiet", false, "silencia los mensajes de progreso")
}

// registerHelp installs the `help [TEMA]` command (alias `ayuda`, S8) as the
// cobra help command, and the help pages of the other commands.
func registerHelp(b *builder) {
	helpCmd := &cobra.Command{
		Use:     "help [TEMA]",
		Aliases: []string{"ayuda"},
		Short:   "Índice agrupado y guías por tema",
		GroupID: "herramientas",
		ValidArgsFunction: func(c *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return topics(), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(c *cobra.Command, args []string) error {
			w := c.OutOrStdout()
			switch len(args) {
			case 0:
				return b.renderIndex(w)
			case 1:
				topic := args[0]
				if g, ok := groupByID(topic); ok {
					return b.renderSection(w, g)
				}
				if target := findByInvocation(b.root, topic); target != nil {
					return target.Help()
				}
				return errs.Newf(errs.TypeUsage, "Tema o comando desconocido: «%s». Temas válidos: %s.", topic, strings.Join(topics(), ", "))
			default:
				return errs.New(errs.TypeUsage, "Uso: alicante help [TEMA]")
			}
		},
	}
	b.root.SetHelpCommand(helpCmd)
}

// findByInvocation looks a command up by its English name or one of its
// Spanish aliases, for `alicante help cita`.
func findByInvocation(root *cobra.Command, invocation string) *cobra.Command {
	var found *cobra.Command
	everyCommand(root, func(c *cobra.Command) {
		if found != nil || c == root {
			return
		}
		if c.Name() == invocation {
			found = c
			return
		}
		for _, alias := range c.Aliases {
			if alias == invocation {
				found = c
				return
			}
		}
	})
	return found
}

// helpFunc renders the help of every command: the root prints the grouped
// index, any other command prints its name, aliases, description and group,
// plus the note when it is not implemented yet. A route borrows the state
// of the row whose body it shares, so the two help pages cannot disagree.
func helpFunc(b *builder) func(*cobra.Command, []string) {
	return func(c *cobra.Command, args []string) {
		w := c.OutOrStdout()
		if c == b.root {
			if err := b.renderIndex(w); err != nil {
				// stdout carries only the result (AGENTS.md §5.1): the
				// diagnostic of a failed render goes to stderr.
				_ = output.Warnf(c.ErrOrStderr(), "%v", err)
			}
			return
		}
		pending := c.Annotations[annotationNotImplemented] == "true"
		if row, ok := c.Annotations[annotationRouteOf]; ok {
			if canonical, found := b.byDisplay[row]; found {
				pending = canonical.Annotations[annotationNotImplemented] == "true"
			}
		}
		_, _ = fmt.Fprintln(w, c.Short)
		_, _ = fmt.Fprintln(w, "")
		_, _ = fmt.Fprintf(w, "Uso:   %s\n", c.UseLine())
		if len(c.Aliases) > 0 {
			_, _ = fmt.Fprintf(w, "Alias: %s\n", strings.Join(c.Aliases, ", "))
		}
		if g, ok := groupByID(c.GroupID); ok {
			_, _ = fmt.Fprintf(w, "Grupo: %s\n", g.title)
		}
		if c.Long != "" {
			// A row with a body may need more than the one-line Short (for
			// example the SERVICE token of the cita row, a union of our own):
			// the Long of the command is its help text.
			_, _ = fmt.Fprintln(w, "")
			_, _ = fmt.Fprintln(w, c.Long)
		}
		writeFlags(w, "Opciones", c.LocalFlags())
		writeFlags(w, "Opciones comunes (algunas no aplican a todos los comandos)", c.InheritedFlags())
		if pending {
			_, _ = fmt.Fprintln(w, "\nEste comando todavía no está implementado.")
		}
	}
}

// writeFlags lists the options of one help page under title, in one column,
// with their Spanish placeholder and their default when it is not empty.
// Hidden options and the --help cobra adds are left out; a set with nothing
// to show prints nothing.
func writeFlags(w io.Writer, title string, fs *pflag.FlagSet) {
	type row struct{ name, usage string }
	var rows []row
	width := 0
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Deprecated != "" || f.Name == "help" {
			return
		}
		name := "--" + f.Name
		if f.Shorthand != "" {
			name = "-" + f.Shorthand + ", " + name
		}
		usage := f.Usage
		if kind := f.Value.Type(); kind != "bool" {
			switch kind {
			case "int":
				name += " N"
			case "duration":
				name += " DURACIÓN"
			default:
				name += " VALOR"
			}
			if f.DefValue != "" && f.DefValue != "0" && f.DefValue != "0s" && f.DefValue != "[]" {
				usage += " (por defecto: " + f.DefValue + ")"
			}
		}
		rows = append(rows, row{name, usage})
		width = max(width, utf8.RuneCountInString(name))
	})
	if len(rows) == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "\n%s:\n", title)
	for _, r := range rows {
		_, _ = fmt.Fprintf(w, "  %-*s  %s\n", width, r.name, r.usage)
	}
}

// newApp builds the use-case layer a body talks to. Production always builds
// the real app; the tests replace it to inject a fixed clock, so a body that
// walks a horizon (the appointment days, the freshness age) answers the same
// dates whatever day the suite runs.
var newApp = app.New
