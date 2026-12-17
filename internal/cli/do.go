package cli

// This file holds the body of the `do` row (alias `tramitar`, Ola 2B) for
// the two subcommands TRAMITA-03 implements: `procedures do list` (alias
// `tramitar lista`) and `procedures do plan ID [--browser none|agent|cli]`
// (alias `tramitar plan`). The row dispatches its subcommands inside the
// command, the way `procedures` does, so the tree keeps exactly the visible
// commands of the index (P-14). It reads its flags, asks the use-case layer
// of internal/app (AGENTS §5.1) and renders: readable plans by default, the
// §6.1 envelope with --json, one envelope per line with --jsonl. The start/
// status/fill/click/shot/close commands are TRAMITA-04 and answer here with
// the not-implemented error until then.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// doLong is the help text of the row: the two subcommands implemented, the
// rule of the identification and the pending session commands (TRAMITA-04).
const doLong = `Hacer un trámite de la Sede con navegador, con la regla de oro del
ARRANQUE §5.5: el agente que tiene navegador tramita, el que no da el
enlace, y en los dos casos la persona se identifica y firma ella misma.

Subcomandos:
  do list                     el catálogo de trámites con navegador, con lo
                              que hay que tener preparado (alias: lista)
  do plan ID [--browser MOD]  el plan según el navegador del que llama:
                              none (handoff), agent (tu navegador) o cli
                              (el CLI mueve el navegador con chromedp);
                              MOD vale none, agent, cli o auto (alias: plan)

--browser auto, el valor por defecto, se comporta como none cuando no hay
navegador configurado y como cli cuando ALICANTE_BROWSER_CDP lleva un punto
de conexión.

El catálogo está vacío hasta que un trámite se recorre de verdad con el
propietario identificado: hoy list sirve una lista vacía y plan responde
not_found (código 4). Las sesiones reales (start, status, fill, click, shot,
close) llegan con TRAMITA-04.`

// registerDoBody attaches the real body of the `do` row: the --browser flag
// of the plan and the RunE that dispatches the two subcommands.
func registerDoBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = doLong
	cmd.Flags().String("browser", app.TramitarBrowserAuto, "modo del navegador para el plan: none, agent, cli o auto")
	cmd.RunE = b.runDo
}

// runDo dispatches the row: `list` lists the catalog, `plan ID` plans one
// trámite for the browser of the caller, anything else is a usage error that
// names the two ways of the row.
func (b *builder) runDo(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	sub := ""
	rest := args
	if len(args) > 0 {
		sub = args[0]
		rest = args[1:]
	}
	switch sub {
	case "", "list", "lista":
		return b.runDoList(c)
	case "plan":
		return b.runDoPlan(c, rest)
	default:
		return errs.Newf(errs.TypeUsage,
			"Subcomando desconocido: «%s». Uso: alicante procedures do list o alicante procedures do plan ID [--browser none|agent|cli].",
			sub)
	}
}

// runDoList runs `do list`: the catalog with its --json/--jsonl contract.
func (b *builder) runDoList(c *cobra.Command) error {
	a := newApp(b.version)
	res, err := a.TramitarList(context.Background())
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	switch {
	case jsonlRequested(c.Root()):
		return renderDoListJSONL(w, res)
	case jsonRequested(c.Root()):
		return renderDoListEnvelope(w, res)
	default:
		return renderDoListText(w, res)
	}
}

// runDoPlan runs `do plan ID`: the plan of one trámite for the browser the
// caller has. The positional ID is required; --browser is read here and
// validated by the use-case layer, so the tree and the app cannot disagree.
func (b *builder) runDoPlan(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return errs.New(errs.TypeUsage, "Uso: alicante procedures do plan ID [--browser none|agent|cli]. Ejecuta alicante procedures do list para ver los identificadores.")
	}
	browser, err := c.Flags().GetString("browser")
	if err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.TramitarPlan(context.Background(), app.TramitarPlanQuery{ID: rest[0], Browser: browser})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	switch {
	case jsonlRequested(c.Root()):
		return renderDoPlanJSONL(w, res)
	case jsonRequested(c.Root()):
		return renderDoPlanEnvelope(w, res)
	default:
		return renderDoPlanText(w, res)
	}
}

// tramitarModePhrase is the readable phrase of a resolved mode (§5.5).
func tramitarModePhrase(mode string) string {
	switch mode {
	case app.TramitarBrowserNone:
		return "none · el CLI no mueve un navegador: tú abres el enlace y te identificas"
	case app.TramitarBrowserAgent:
		return "agent · el agente mueve su propio navegador; el CLI no toca nada"
	case app.TramitarBrowserCLI:
		return "cli · el CLI mueve el navegador: la sesión va por start, status, fill, shot, click y close"
	}
	return mode
}

// renderDoListText writes the readable catalog: a one-line header with the
// count, one block per entry, and the honest notice when the catalog is
// empty. No markdown backticks in the text a terminal or a pipe reads.
func renderDoListText(w io.Writer, res app.TramitarListResult) error {
	if _, err := fmt.Fprintf(w, "Catálogo de trámites con navegador · %s\n\n", procedureCount(len(res.Entries))); err != nil {
		return err
	}
	if len(res.Entries) == 0 {
		if res.Meta.Notice != nil {
			if _, err := fmt.Fprintln(w, *res.Meta.Notice); err != nil {
				return err
			}
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
	}
	for _, e := range res.Entries {
		if _, err := fmt.Fprintf(w, "%s · %s\n", e.Name, e.ID); err != nil {
			return err
		}
		if e.Summary != nil {
			if _, err := fmt.Fprintf(w, "    %s\n", *e.Summary); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    Inicio: %s\n", e.StartURL); err != nil {
			return err
		}
		if len(e.DataToPrepare) > 0 {
			if _, err := fmt.Fprintf(w, "    Ten preparado: %s\n", strings.Join(e.DataToPrepare, "; ")); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// renderDoPlanText writes the readable plan of one mode: the header with the
// mode, the handoff or the steps, the domains, the data to prepare and the
// ten safeguards. No markdown backticks in the text output.
func renderDoPlanText(w io.Writer, res app.TramitarPlanResult) error {
	p := res.Plan
	if _, err := fmt.Fprintf(w, "Plan para %s (%s) · modo %s\n\n", p.Name, p.ID, tramitarModePhrase(p.Mode)); err != nil {
		return err
	}
	if p.Handoff != nil {
		if _, err := fmt.Fprintf(w, "Enlace: %s\n", p.Handoff.URL); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "Identificación: %s\n", spanishMethods(p.Handoff.Methods)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s\n\n", p.Handoff.Instructions); err != nil {
			return err
		}
	}
	if len(p.Steps) > 0 {
		if _, err := fmt.Fprintln(w, "Pasos:"); err != nil {
			return err
		}
		for _, s := range p.Steps {
			if _, err := fmt.Fprintf(w, "  %s\n", s); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Inicio: %s\n", p.StartURL); err != nil {
		return err
	}
	if len(p.IdentificationDomains) > 0 {
		if _, err := fmt.Fprintln(w, "Dominios de identificación (no se lee, no se escribe, no se captura):"); err != nil {
			return err
		}
		for _, d := range p.IdentificationDomains {
			if _, err := fmt.Fprintf(w, "  - %s\n", d); err != nil {
				return err
			}
		}
	}
	if len(p.SedeDomains) > 0 {
		if _, err := fmt.Fprintf(w, "Dominios de la sede: %s\n", strings.Join(p.SedeDomains, ", ")); err != nil {
			return err
		}
	}
	if len(p.DataToPrepare) > 0 {
		if _, err := fmt.Fprintln(w, "Ten preparado:"); err != nil {
			return err
		}
		for _, d := range p.DataToPrepare {
			if _, err := fmt.Fprintf(w, "  - %s\n", d); err != nil {
				return err
			}
		}
	}
	if len(p.Rules) > 0 {
		if _, err := fmt.Fprintln(w, "\nReglas de tramitar:"); err != nil {
			return err
		}
		for _, r := range p.Rules {
			if _, err := fmt.Fprintf(w, "  - %s\n", r); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// marshalDoItem encodes one data item of the do answers without HTML
// escaping, so URLs and names with «&» stay readable in the JSON contract.
func marshalDoItem(v any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderDoListEnvelope writes the §6.1 response: one pre-encoded item per
// catalog entry (an empty list is an empty data array, never null).
func renderDoListEnvelope(w io.Writer, res app.TramitarListResult) error {
	items := make([]json.RawMessage, 0, len(res.Entries))
	for _, e := range res.Entries {
		b, err := marshalDoItem(e)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderDoListJSONL writes one envelope per line (CORE-01); an empty catalog
// writes no line and the caller still exits 0.
func renderDoListJSONL(w io.Writer, res app.TramitarListResult) error {
	for _, e := range res.Entries {
		b, err := marshalDoItem(e)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderDoPlanEnvelope writes the §6.1 response for one plan.
func renderDoPlanEnvelope(w io.Writer, res app.TramitarPlanResult) error {
	b, err := marshalDoItem(res.Plan)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoPlanJSONL writes the plan as one JSONL envelope (CORE-01).
func renderDoPlanJSONL(w io.Writer, res app.TramitarPlanResult) error {
	b, err := marshalDoItem(res.Plan)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}
