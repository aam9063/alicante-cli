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

// doLong is the help text of the row: the eight subcommands implemented
// (the two of TRAMITA-03 and the six sessions of TRAMITA-04), the rule of
// the identification and the honest state of the catalog.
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
  do start ID [--provider local|cdp|browserbase] [--ttl-minutes N]
                              abre la sesión y devuelve su identificador,
                              la fase y, si es remota, la vista en directo
                              (alias: iniciar)
  do status SESSION           fase, campos y botones de la página, y qué
                              toca ahora (alias: estado)
  do fill SESSION --data JSON rellena por ref o por etiqueta; rechaza los
                              campos prohibidos (alias: rellenar)
  do click SESSION TEXT [--confirm]
                              pulsa un botón; los que presentan exigen
                              --confirm y los de firma no se pulsan nunca
                              (alias: pulsar)
  do shot SESSION             captura PNG de la página para enseñársela a la
                              persona, nunca en identificación (alias:
                              captura)
  do close SESSION            cierra y borra perfil, capturas y el fichero
                              0600 con la URL de conexión (alias: cerrar)

La sesión vive en el directorio de datos de la aplicación (sesiones/, 0700)
y caduca a los 20 minutos por defecto (--ttl-minutes, de 5 a 60): una
sesión caducada se borra sola y responde browser_unavailable (6). La URL de
conexión del navegador vive en un fichero 0600 y nunca sale en la salida.
Una acción por comando, sin reintentos: si un clic no cambia la página, se
dice y se para.

--browser auto, el valor por defecto de plan, se comporta como none cuando
no hay navegador configurado y como cli cuando ALICANTE_BROWSER_CDP lleva
un punto de conexión. El proveedor browserbase se acepta pero no se ofrece
navegador remoto ni se tramita por ti: responde browser_unavailable (6) y
remite a local o cdp —que abren la URL de inicio en tu navegador para que
te identifiques con Cl@ve o certificado— o al handoff.

El catálogo sirve los trámites recorridos de verdad con el propietario
identificado: los dos de Deportes (reserva de instalaciones e inscripción
en actividades) y el certificado de empadronamiento del tramitador del
Ayuntamiento (bpm.alicante.es); un identificador desconocido responde
not_found (código 4) con los identificadores disponibles.`

// registerDoBody attaches the real body of the `do` row: the --browser flag
// of the plan, the flags of the six session subcommands (TRAMITA-04) and the
// RunE that dispatches the eight subcommands.
func registerDoBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = doLong
	cmd.Flags().String("browser", app.TramitarBrowserAuto, "modo del navegador para el plan: none, agent, cli o auto")
	cmd.Flags().String("provider", "", "proveedor del navegador para start: local (por defecto), cdp o browserbase")
	cmd.Flags().Int("ttl-minutes", 0, "caducidad de la sesión en minutos, de 5 a 60 (por defecto, 20)")
	cmd.Flags().String("data", "", "objeto JSON con los campos y sus valores, por ejemplo '{\"Nombre\":\"Ana\"}' (fill)")
	cmd.Flags().Bool("confirm", false, "confirma que la persona ha dicho sí al paso que presenta (click)")
	cmd.RunE = b.runDo
}

// runDo dispatches the row: `list` lists the catalog, `plan ID` plans one
// trámite for the browser of the caller, and the six session subcommands of
// TRAMITA-04 (start, status, fill, click, shot, close, with their Spanish
// aliases) drive the session; anything else is a usage error that names the
// ways of the row.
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
	case "start", "iniciar":
		return b.runDoStart(c, rest)
	case "status", "estado":
		return b.runDoStatus(c, rest)
	case "fill", "rellenar":
		return b.runDoFill(c, rest)
	case "click", "pulsar":
		return b.runDoClick(c, rest)
	case "shot", "captura":
		return b.runDoShot(c, rest)
	case "close", "cerrar":
		return b.runDoClose(c, rest)
	default:
		return errs.Newf(errs.TypeUsage,
			"Subcomando desconocido: «%s». Uso: alicante procedures do list, alicante procedures do plan ID o alicante procedures do start|status|fill|click|shot|close.",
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

// doUsageSessionErr is the usage error of a session subcommand whose
// positional arguments do not encajan.
func doUsageSessionErr(sub, want string) error {
	return errs.Newf(errs.TypeUsage,
		"Uso: alicante procedures do %s %s.", sub, want)
}

// doStringFlag reads a string flag of the do row as a usage error when the
// flag machinery itself fails.
func doStringFlag(c *cobra.Command, name string) (string, error) {
	v, err := c.Flags().GetString(name)
	if err != nil {
		return "", usageFlag(err)
	}
	return v, nil
}

// doIntFlag reads an int flag of the do row as a usage error when the flag
// machinery itself fails.
func doIntFlag(c *cobra.Command, name string) (int, error) {
	v, err := c.Flags().GetInt(name)
	if err != nil {
		return 0, usageFlag(err)
	}
	return v, nil
}

// doBoolFlag reads a boolean flag of the do row as a usage error when the
// flag machinery itself fails.
func doBoolFlag(c *cobra.Command, name string) (bool, error) {
	v, err := c.Flags().GetBool(name)
	if err != nil {
		return false, usageFlag(err)
	}
	return v, nil
}

// doSessionOutput renders the answer of a session command in the mode asked:
// readable Spanish by default, the §6.1 envelope with --json and one
// envelope per line with --jsonl.
func (b *builder) doSessionOutput(
	c *cobra.Command,
	text func(io.Writer) error,
	envelope func(io.Writer) error,
	jsonl func(io.Writer) error,
) error {
	w := c.OutOrStdout()
	switch {
	case jsonlRequested(c.Root()):
		return jsonl(w)
	case jsonRequested(c.Root()):
		return envelope(w)
	default:
		return text(w)
	}
}

// runDoStart runs `do start ID [--provider ...] [--ttl-minutes N]`.
func (b *builder) runDoStart(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return doUsageSessionErr("start", "ID [--provider local|cdp|browserbase] [--ttl-minutes N]")
	}
	provider, err := doStringFlag(c, "provider")
	if err != nil {
		return err
	}
	ttl, err := doIntFlag(c, "ttl-minutes")
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.TramitarStart(context.Background(), app.TramitarStartQuery{
		ID:         rest[0],
		Provider:   provider,
		TTLMinutes: ttl,
	})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoStartText(w, res) },
		func(w io.Writer) error { return renderDoStartEnvelope(w, res) },
		func(w io.Writer) error { return renderDoStartJSONL(w, res) })
}

// runDoStatus runs `do status SESSION`.
func (b *builder) runDoStatus(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return doUsageSessionErr("status", "SESSION")
	}
	a := newApp(b.version)
	res, err := a.TramitarStatus(context.Background(), app.TramitarSessionQuery{Session: rest[0]})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoStatusText(w, res) },
		func(w io.Writer) error { return renderDoStatusEnvelope(w, res) },
		func(w io.Writer) error { return renderDoStatusJSONL(w, res) })
}

// runDoFill runs `do fill SESSION --data JSON`.
func (b *builder) runDoFill(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return doUsageSessionErr("fill", "SESSION --data JSON")
	}
	data, err := doStringFlag(c, "data")
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.TramitarFill(context.Background(), app.TramitarFillQuery{Session: rest[0], Data: data})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoActionText(w, "Rellenado", res) },
		func(w io.Writer) error { return renderDoActionEnvelope(w, res) },
		func(w io.Writer) error { return renderDoActionJSONL(w, res) })
}

// runDoClick runs `do click SESSION TEXT [--confirm]`.
func (b *builder) runDoClick(c *cobra.Command, rest []string) error {
	if len(rest) != 2 {
		return doUsageSessionErr("click", "SESSION TEXT [--confirm]")
	}
	confirm, err := doBoolFlag(c, "confirm")
	if err != nil {
		return err
	}
	a := newApp(b.version)
	res, err := a.TramitarClick(context.Background(), app.TramitarClickQuery{
		Session: rest[0],
		Text:    rest[1],
		Confirm: confirm,
	})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoActionText(w, "Pulsado", res) },
		func(w io.Writer) error { return renderDoActionEnvelope(w, res) },
		func(w io.Writer) error { return renderDoActionJSONL(w, res) })
}

// runDoShot runs `do shot SESSION`.
func (b *builder) runDoShot(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return doUsageSessionErr("shot", "SESSION")
	}
	a := newApp(b.version)
	res, err := a.TramitarShot(context.Background(), app.TramitarSessionQuery{Session: rest[0]})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoActionText(w, "Captura", res) },
		func(w io.Writer) error { return renderDoActionEnvelope(w, res) },
		func(w io.Writer) error { return renderDoActionJSONL(w, res) })
}

// runDoClose runs `do close SESSION`.
func (b *builder) runDoClose(c *cobra.Command, rest []string) error {
	if len(rest) != 1 {
		return doUsageSessionErr("close", "SESSION")
	}
	a := newApp(b.version)
	res, err := a.TramitarClose(context.Background(), app.TramitarSessionQuery{Session: rest[0]})
	if err != nil {
		return err
	}
	return b.doSessionOutput(c,
		func(w io.Writer) error { return renderDoActionText(w, "Cierre", res) },
		func(w io.Writer) error { return renderDoActionEnvelope(w, res) },
		func(w io.Writer) error { return renderDoActionJSONL(w, res) })
}

// renderDoStartText writes the readable answer of start: the session, the
// phase and what touches now. No markdown backticks in the text output.
func renderDoStartText(w io.Writer, res app.TramitarStartResult) error {
	s := res.Session
	if _, err := fmt.Fprintf(w, "Sesión de tramitar · %s (%s)\n\n", s.TramiteName, s.TramiteID); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Sesión: %s\n", s.ID); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Proveedor: %s\n", s.Provider); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fase: %s\n", s.Phase); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Caduca: %s (%d minutos)\n", s.ExpiresAt, s.TTLMinutes); err != nil {
		return err
	}
	if len(s.SedeDomains) > 0 {
		if _, err := fmt.Fprintf(w, "Dominios de la sede: %s\n", strings.Join(s.SedeDomains, ", ")); err != nil {
			return err
		}
	}
	if s.LiveURL != "" {
		if _, err := fmt.Fprintf(w, "Vista en directo: %s\n", s.LiveURL); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Ahora toca: %s\n", res.Next); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// renderDoStatusText writes the readable state of a session: the phase with
// its meaning, the fields and the buttons of the page. No markdown backticks.
func renderDoStatusText(w io.Writer, res app.TramitarStatusResult) error {
	s := res.Session
	if _, err := fmt.Fprintf(w, "Sesión de tramitar · %s (%s)\n\n", s.TramiteName, s.TramiteID); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Sesión: %s\n", s.ID); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fase: %s\n", s.Phase); err != nil {
		return err
	}
	if res.PageURL != "" {
		if _, err := fmt.Fprintf(w, "Página: %s\n", res.PageURL); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Ahora toca: %s\n", res.Next); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Para la persona: %s\n", res.MessageForPerson); err != nil {
		return err
	}
	if len(res.Fields) > 0 {
		if _, err := fmt.Fprintln(w, "Campos:"); err != nil {
			return err
		}
		for _, f := range res.Fields {
			required := ""
			if f.Required {
				required = ", obligatorio"
			}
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
			line := fmt.Sprintf("  - [%s] %s (%s%s)", f.Ref, label, kind, required)
			if len(f.Options) > 0 {
				line += fmt.Sprintf(" (opciones: %s)", strings.Join(f.Options, ", "))
			}
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
	}
	if len(res.Buttons) > 0 {
		if _, err := fmt.Fprintln(w, "Botones:"); err != nil {
			return err
		}
		for _, btn := range res.Buttons {
			if _, err := fmt.Fprintf(w, "  - %s\n", btn.Label); err != nil {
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

// renderDoActionText writes the readable answer of fill, click, shot and
// close: what was done and in which phase the session is. No markdown
// backticks in the text output.
func renderDoActionText(w io.Writer, what string, res app.TramitarActionResultEnvelope) error {
	a := res.Action
	if _, err := fmt.Fprintf(w, "%s · sesión %s · trámite %s\n\n", what, a.SessionID, a.TramiteID); err != nil {
		return err
	}
	switch {
	case len(a.Filled) > 0:
		parts := make([]string, 0, len(a.Filled))
		for _, f := range a.Filled {
			parts = append(parts, fmt.Sprintf("[%s] %s", f.Ref, f.Label))
		}
		if _, err := fmt.Fprintf(w, "Campos rellenados: %s\n", strings.Join(parts, "; ")); err != nil {
			return err
		}
	case a.Clicked != "":
		changed := "la página no ha cambiado"
		if a.Changed {
			changed = "la página ha cambiado"
		}
		if _, err := fmt.Fprintf(w, "Botón pulsado: %s · %s\n", a.Clicked, changed); err != nil {
			return err
		}
	case a.Shot != "":
		if _, err := fmt.Fprintf(w, "Captura guardada en: %s\n", a.Shot); err != nil {
			return err
		}
	case a.Closed:
		if _, err := fmt.Fprintf(w, "La sesión está cerrada y su directorio borrado.\n"); err != nil {
			return err
		}
	}
	if a.Notice != "" {
		if _, err := fmt.Fprintf(w, "%s\n", a.Notice); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fase: %s\n", a.Phase); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Ahora toca: %s\n", a.Next); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// renderDoStartEnvelope writes the §6.1 response for a started session.
func renderDoStartEnvelope(w io.Writer, res app.TramitarStartResult) error {
	b, err := marshalDoItem(res.Session)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoStartJSONL writes the started session as one JSONL envelope.
func renderDoStartJSONL(w io.Writer, res app.TramitarStartResult) error {
	b, err := marshalDoItem(res.Session)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoStatusEnvelope writes the §6.1 response for the state of a session.
func renderDoStatusEnvelope(w io.Writer, res app.TramitarStatusResult) error {
	b, err := marshalDoItem(res)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoStatusJSONL writes the state as one JSONL envelope.
func renderDoStatusJSONL(w io.Writer, res app.TramitarStatusResult) error {
	b, err := marshalDoItem(res)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoActionEnvelope writes the §6.1 response for one session action.
func renderDoActionEnvelope(w io.Writer, res app.TramitarActionResultEnvelope) error {
	b, err := marshalDoItem(res.Action)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderDoActionJSONL writes the action as one JSONL envelope.
func renderDoActionJSONL(w io.Writer, res app.TramitarActionResultEnvelope) error {
	b, err := marshalDoItem(res.Action)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}
