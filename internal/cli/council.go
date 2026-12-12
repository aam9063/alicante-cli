package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `council` row (alias `pleno`, PLENO-01):
// the sessions of the Pleno, the next session and the orden del día read
// from the session PDF. The row answers bare (`alicante pleno`) and on the
// nested paths of §5.1 (`council next`, `council sessions [--year]`,
// `council show ID`); all of them run the same body. It reads its flags,
// asks the use-case layer of internal/app (never the source packages,
// AGENTS §5.1) and renders the result: readable sessions by default, the
// §6.1 envelope with --json, one envelope per line with --jsonl.

// registerCouncilBody attaches the real body of the `council` row: the
// row-level flags of §5.1 (persistent, so the nested paths inherit them)
// and the RunE that answers. The three ways are hidden subcommands: the
// index presents the row `pleno` and this file's help, not a subcommand
// tree (P-14, S8).
func registerCouncilBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = councilLong
	fs := cmd.PersistentFlags()
	fs.Int("year", 0, "solo sesiones de este año (council sessions)")
	cmd.RunE = b.runCouncil
	next := &cobra.Command{
		Use:    "next",
		Short:  "Próximo pleno publicado, con su orden del día",
		Hidden: true,
		RunE: func(c *cobra.Command, args []string) error {
			return b.runCouncilMode(c, app.CouncilNext, "")
		},
	}
	sessions := &cobra.Command{
		Use:    "sessions",
		Short:  "Sesiones del año con su fecha, su clase y su identificador",
		Hidden: true,
		RunE: func(c *cobra.Command, args []string) error {
			return b.runCouncilMode(c, app.CouncilSessions, "")
		},
	}
	show := &cobra.Command{
		Use:   "show ID",
		Short: "Una sesión con su orden del día, leído del PDF",
		// Hidden like `next` and `sessions`: the row help names the three
		// forms (P-14).
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica la sesión: `alicante council show pleno-2026-11-26-s1`.")
			}
			return nil
		},
		RunE: func(c *cobra.Command, args []string) error {
			return b.runCouncilMode(c, app.CouncilShow, args[0])
		},
	}
	cmd.AddCommand(next, sessions, show)
}

// councilLong is the help text of the row: what it answers and how.
const councilLong = `Sesiones del Pleno Municipal y su orden del día.

  alicante pleno
  alicante council next [--json] [--jsonl]
  alicante council sessions [--year AAAA] [--limit N] [--json] [--jsonl]
  alicante council show pleno-AAAA-MM-DD-sN [--json] [--jsonl]

El identificador de cada sesión sale de lo que el índice de sesiones
publica: la fecha y el número de sesión del enlace, nunca una posición
del listado. El orden del día se lee del PDF firmado de la sesión y se
numera como lo numera el PDF; este programa no lo guarda ni lo enriquece.
Sin sesión futura publicada, ` + "`council next`" + ` responde la última publicada
y lo dice en meta.notice.`

// runCouncil runs the row: with no arguments it is `next`, the headline
// way of the row (S1); with one argument it dispatches to the three ways.
func (b *builder) runCouncil(c *cobra.Command, args []string) error {
	switch {
	case len(args) == 0:
		return b.runCouncilMode(c, app.CouncilNext, "")
	case len(args) == 2 && args[0] == "show":
		return b.runCouncilMode(c, app.CouncilShow, args[1])
	case len(args) == 1 && args[0] == "next":
		return b.runCouncilMode(c, app.CouncilNext, "")
	case len(args) == 1 && args[0] == "sessions":
		return b.runCouncilMode(c, app.CouncilSessions, "")
	default:
		return errs.New(errs.TypeUsage, "Uso: `alicante pleno`, `alicante council next`, `council sessions [--year AAAA]` o `council show ID`.")
	}
}

// runCouncilMode runs one way of the row: mode in, use case out, render to
// stdout (S8: the pattern of notices and jobs).
func (b *builder) runCouncilMode(c *cobra.Command, mode app.CouncilMode, id string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := councilQuery(c, mode, id)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.Council(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderCouncilJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderCouncilEnvelope(w, res)
	}
	return renderCouncilText(w, res)
}

// councilQuery reads the flags of the row into the use-case query. The
// source has no persistent cache, so in a fresh CLI process --offline can
// never serve anything: the honest answer is a usage error that says so,
// not the misleading source_unavailable network failure (the rule jobs and
// notices apply).
func councilQuery(c *cobra.Command, mode app.CouncilMode, id string) (app.CouncilQuery, error) {
	q := app.CouncilQuery{Mode: mode, ID: id}
	var err error
	if q.Year, err = c.Flags().GetInt("year"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit < 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		return q, errs.New(errs.TypeUsage, "El índice de sesiones del Pleno no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// spanishCouncilKind is the Spanish phrase of each class of session, for
// the readable output.
func spanishCouncilKind(k model.CouncilKind) string {
	switch k {
	case model.KindOrdinaria:
		return "ordinaria"
	case model.KindExtraordinaria:
		return "extraordinaria"
	case model.KindUrgente:
		return "extraordinaria y urgente"
	default:
		return string(k)
	}
}

// spanishSessionDay renders the date of a session for the readable output.
func spanishSessionDay(d model.Date) string {
	t := d.Time()
	return fmt.Sprintf("%d de %s de %d", t.Day(), monthNames[t.Month()-1], t.Year())
}

// councilCount is the count phrase of the header with Spanish agreement.
func councilCount(n int) string {
	if n == 1 {
		return "1 sesión"
	}
	return fmt.Sprintf("%d sesiones", n)
}

// renderCouncilSessionBlock writes one session for the readable output:
// its identity line, its class and date, its orden del día as the PDF
// numbers it, and the links the source publishes (the acta when there is
// one; the orden del día PDF is the source_url of the answer).
func renderCouncilSessionBlock(w io.Writer, s model.CouncilSession) error {
	kind := "clase no publicada"
	if s.Kind != nil {
		kind = spanishCouncilKind(*s.Kind)
	}
	if _, err := fmt.Fprintf(w, "%s · %s\n", s.Base.ID, kind); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    Fecha: %s\n", spanishSessionDay(s.Date)); err != nil {
		return err
	}
	if s.Number != nil {
		if _, err := fmt.Fprintf(w, "    Sesión nº %d del año\n", *s.Number); err != nil {
			return err
		}
	}
	// The source_url of the answer depends on the mode: with the agenda
	// read it is the PDF of the orden del día; in a listing it is the index
	// the cards come from. Each one gets its own label, so the link is
	// never called something it is not.
	label := "Índice de sesiones"
	if len(s.Agenda) > 0 {
		label = "Orden del día (PDF)"
	}
	if _, err := fmt.Fprintf(w, "    %s: %s\n", label, s.Base.SourceURL); err != nil {
		return err
	}
	if s.MinutesURL != nil {
		if _, err := fmt.Fprintf(w, "    Acta (PDF): %s\n", *s.MinutesURL); err != nil {
			return err
		}
	}
	if len(s.Agenda) > 0 {
		if _, err := fmt.Fprintf(w, "    Orden del día:\n"); err != nil {
			return err
		}
		for _, point := range s.Agenda {
			if _, err := fmt.Fprintf(w, "      - %s\n", point); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintln(w, "")
	return err
}

// renderCouncilText writes the readable answer of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per session, a
// footer with the source and the freshness, and the meta notice when the
// answer carries one.
func renderCouncilText(w io.Writer, res app.CouncilResult) error {
	switch {
	case len(res.Sessions) > 0:
		if _, err := fmt.Fprintf(w, "Sesiones del Pleno Municipal · %s\n\n", councilCount(len(res.Sessions))); err != nil {
			return err
		}
		for _, s := range res.Sessions {
			if err := renderCouncilSessionBlock(w, s); err != nil {
				return err
			}
		}
	case res.Session != nil:
		if _, err := fmt.Fprintf(w, "Sesión del Pleno Municipal · %s\n\n", res.Session.Base.ID); err != nil {
			return err
		}
		if err := renderCouncilSessionBlock(w, *res.Session); err != nil {
			return err
		}
	default:
		if _, err := fmt.Fprintln(w, "Sesiones del Pleno Municipal · sin sesiones publicadas."); err != nil {
			return err
		}
	}
	if res.Meta.Notice != nil {
		if _, err := fmt.Fprintf(w, "Nota: %s\n", *res.Meta.Notice); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · w3.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// marshalCouncilSession encodes one session without HTML escaping, so URLs
// and points with «&» stay readable in the JSON contract.
func marshalCouncilSession(s model.CouncilSession) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderCouncilEnvelope writes the §6.1 response: one envelope with the
// normalized sessions and the meta block. The listing carries every
// session; `show` and `next` carry one.
func renderCouncilEnvelope(w io.Writer, res app.CouncilResult) error {
	items := make([]json.RawMessage, 0, len(res.Sessions))
	if res.Session != nil {
		b, err := marshalCouncilSession(*res.Session)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	for _, s := range res.Sessions {
		b, err := marshalCouncilSession(s)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderCouncilJSONL writes one envelope per line (CORE-01): every line
// carries one session and the meta of the batch.
func renderCouncilJSONL(w io.Writer, res app.CouncilResult) error {
	var sessions []model.CouncilSession
	if res.Session != nil {
		sessions = append(sessions, *res.Session)
	}
	sessions = append(sessions, res.Sessions...)
	for _, s := range sessions {
		b, err := marshalCouncilSession(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
