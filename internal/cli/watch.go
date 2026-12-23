package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `watch` row (alias `vigilar`, WATCH-01/02):
// the vigilances of ARRANQUE §5.3 with their subcommands add|list|run|rm.
// It reads its flags, asks the use-case layer of internal/app (never the
// engine or the sinks, AGENTS §5.1) and renders the result: readable output
// by default, the §6.1 envelope with --json, one envelope per line with
// --jsonl. list and rm never touch the network.

// registerWatchBody attaches the real body of the `watch` row: the four
// subcommands of §5.1 with their flags.
func registerWatchBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = watchLong
	cmd.RunE = func(c *cobra.Command, args []string) error {
		// The bare row answers the list: the honest index of what is saved.
		return b.runWatchList(c, args)
	}
	cmd.AddCommand(
		newWatchAdd(b),
		newWatchList(b),
		newWatchRun(b),
		newWatchRm(b),
	)
}

// watchLong is the help text of the row: what it answers and how.
const watchLong = `Vigilancias que avisan cuando algo cambia.

  alicante watch add --type TIPO --subject ASUNTO --every PERIODO --sink CANAL [--sink CANAL...] [--id ID]
  alicante watch list
  alicante watch run [ID]
  alicante watch rm ID

Las vigilancias se guardan en la configuración local (permisos 0600) y su
estado de «última entrada vista» (identificador y hash, nunca contenido) en
la base local. Un aviso solo lleva el título recortado y el enlace oficial:
nunca el texto de la fuente ni datos de terceros.

Los tipos y sus intervalos mínimos (la tabla de §5.3):

  appointment  15 min   · hueco de una gestión (asunto servicio-cola)
  job          1 h      · una convocatoria (asunto año/nconv)
  jobs-new     6 h      · convocatorias nuevas (asunto texto)
  notice       30 min   · edictos del tablón (asunto texto)
  regs         1 día    · normas nuevas o modificadas (asunto texto)
  bulletin     6 h      · anuncios en el BOE (asunto texto)
  council      6 h      · orden del día del próximo pleno
  contracts    6 h      · licitaciones (asunto texto)
  taxes        1 día    · periodos voluntarios (recordatorio local)
  ecopoint     1 día    · ecoparque y ecopuntos de la página municipal
                             (asunto texto; el calendario semanal de la
                             concesionaria es un PDF imagen y no se vigila)
  water        6 h      · sin sonda: la concesionaria no publica una
                             lista de cortes (la página es solo handoff:
                             mapa y teléfono, DIA-04)
  service-online  7 días   · una consulta por vigilancia: el asunto
                             nombra la página — «matrícula» (depósito) o
                             «portal» (objetos perdidos)
  housing-promo  1 día    · noticias de las promociones de vivienda de la
                             lista curada (asunto texto)
  housing-call   1 día    · convocatorias de vivienda (asunto texto)
  housing-renewal 1 día   · renovación del censo de vivienda (asunto
                             fecha de alta AAAA-MM-DD; recordatorio
                             local, sin red)
  sports-window  1 día    · las ventanas de la temporada de deportes
                             (asunto texto)
  sports-course  1 día    · el catálogo de actividades (asunto texto)
  sports-grant   1 día    · las subvenciones del hub y sus plazos (asunto texto)
  track          6 h      · la pista de atletismo (asunto texto)
  sports-school  6 h      · (fuente pendiente, DEP-05)

Los tipos con fuente pendiente se guardan, pero ` + "`watch run`" + ` no los
consulta: su tarea llega con la ola que trae la fuente. water no espera
ninguna tarea: su fuente no publica ninguna lista de cortes (DIA-04), así
que watch run responde con esa nota y no consulta nada.

Los sinks (--sink, repetible): stdout, file, desktop, smtp, telegram, ntfy,
webhook. Los que necesitan credenciales las leen del entorno en el momento
del envío y fallan cerrado si falta la suya; las variables de cada sink:

  file      ALICANTE_WATCH_FILE (ruta del JSONL)
  webhook   ALICANTE_WATCH_WEBHOOK_URL
  smtp      ALICANTE_WATCH_SMTP_HOST / _PORT / _FROM / _TO / _USER / _PASS
  telegram  ALICANTE_WATCH_TELEGRAM_TOKEN / ALICANTE_WATCH_TELEGRAM_CHAT
  ntfy      ALICANTE_WATCH_NTFY_TOPIC / _SERVER (opcional) / _TOKEN (opcional)
  desktop   ninguna (usa el notificador del SO; si falta, error claro)
  stdout    ninguna

` + "`alicante watch list`" + ` y ` + "`alicante watch rm`" + ` no consultan ninguna fuente.`

// newWatchAdd builds `watch add`.
func newWatchAdd(b *builder) *cobra.Command {
	c := &cobra.Command{
		Use:    "add",
		Hidden: true,
		Short:  "Guarda una vigilancia en la configuración local",
		RunE:   b.runWatchAdd,
	}
	c.Flags().String("type", "", "tipo de vigilancia: uno de los que lista la ayuda de `vigilar`")
	c.Flags().String("subject", "", "asunto que la vigilancia mira (según el tipo)")
	c.Flags().String("every", "", "periodo entre consultas (30m, 6h, 24h)")
	c.Flags().StringArray("sink", nil, "canal de aviso (repetible: stdout, file, desktop, smtp, telegram, ntfy, webhook)")
	c.Flags().String("id", "", "identificador de la vigilancia (por defecto se deriva del tipo y el asunto)")
	return c
}

// newWatchList builds `watch list`.
func newWatchList(b *builder) *cobra.Command {
	return &cobra.Command{
		Use:    "list",
		Hidden: true,
		Short:  "Lista las vigilancias guardadas",
		RunE:   b.runWatchList,
	}
}

// newWatchRun builds `watch run`.
func newWatchRun(b *builder) *cobra.Command {
	c := &cobra.Command{
		Use:    "run [ID]",
		Hidden: true,
		Short:  "Ejecuta una vigilancia o todas las guardadas",
		RunE:   b.runWatchRun,
	}
	return c
}

// newWatchRm builds `watch rm`.
func newWatchRm(b *builder) *cobra.Command {
	return &cobra.Command{
		Use:    "rm ID",
		Hidden: true,
		Short:  "Borra una vigilancia guardada",
		RunE:   b.runWatchRm,
	}
}

// watchFlagString reads one string flag as a usage error.
func watchFlagString(c *cobra.Command, name string) (string, error) {
	value, err := c.Flags().GetString(name)
	if err != nil {
		return "", usageFlag(err)
	}
	return value, nil
}

// parseWatchEvery parses an --every duration ("30m", "6h", "24h") into a
// time.Duration; anything else is a usage error that shows the form.
func parseWatchEvery(value string) (time.Duration, error) {
	if value == "" {
		return 0, errs.New(errs.TypeUsage, "La opción --every es obligatoria: usa una duración como 30m, 6h o 24h.")
	}
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, errs.Newf(errs.TypeUsage, "La duración --every %q no es válida: usa una forma como 30m, 6h o 24h.", value)
	}
	return d, nil
}

// watchNoticesWriter is the stream the stdout sink writes its notices to:
// stdout in text mode (they are part of the readable answer) and stderr with
// --json or --jsonl, because then stdout carries only the envelope of §6.1
// (AGENTS.md §5.1: stdout is the result, diagnostics go to stderr).
func watchNoticesWriter(c *cobra.Command) io.Writer {
	if jsonRequested(c.Root()) || jsonlRequested(c.Root()) {
		return c.ErrOrStderr()
	}
	return c.OutOrStdout()
}

// runWatchAdd runs `watch add`: flags in, spec saved in the local config.
func (b *builder) runWatchAdd(c *cobra.Command, _ []string) error {
	kind, err := watchFlagString(c, "type")
	if err != nil {
		return err
	}
	if kind == "" {
		return errs.New(errs.TypeUsage, "La opción --type es obligatoria: los tipos válidos son los de la tabla (ejecuta `alicante help watch` para verlos).")
	}
	subject, err := watchFlagString(c, "subject")
	if err != nil {
		return err
	}
	everyRaw, err := watchFlagString(c, "every")
	if err != nil {
		return err
	}
	every, err := parseWatchEvery(everyRaw)
	if err != nil {
		return err
	}
	sinks, err := c.Flags().GetStringArray("sink")
	if err != nil {
		return usageFlag(err)
	}
	id, err := watchFlagString(c, "id")
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	spec, err := a.WatchAdd(context.Background(), app.WatchAddQuery{
		Kind:    app.WatchKind(kind),
		Subject: subject,
		Every:   every,
		Sinks:   sinks,
		ID:      id,
	})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		items, err := watchEnvelopeData(specsEnvelope{a: a, spec: &spec})
		if err != nil {
			return err
		}
		return renderWatchJSONL(w, items, a.WatchMeta())
	}
	if jsonRequested(c.Root()) {
		return renderWatchJSON(w, specsEnvelope{a: a, spec: &spec}, a.WatchMeta())
	}
	return renderWatchAddedText(w, spec)
}

// specsEnvelope carries what the list/add answers render: either one spec
// (add) or the whole saved list.
type specsEnvelope struct {
	a    *app.App
	spec *app.WatchSpec
}

// watchEnvelopeData builds the data items of the §6.1 envelope for the
// list/add answers: the saved spec (or specs) plus the kind table.
func watchEnvelopeData(env specsEnvelope) ([]json.RawMessage, error) {
	var specs []app.WatchSpec
	if env.spec != nil {
		// `watch add` already holds the spec it just saved: reading the
		// config again would be a second disk read of the same answer.
		specs = []app.WatchSpec{*env.spec}
	} else {
		list, err := env.a.WatchList()
		if err != nil {
			return nil, err
		}
		specs = list
	}
	items := make([]json.RawMessage, 0, len(specs))
	for _, s := range specs {
		b, err := marshalWatchSpec(s)
		if err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, nil
}

// marshalWatchSpec encodes one saved vigilance without HTML escaping. The
// every duration travels as the string form the config and the table speak
// ("30m0s"), never as a raw nanosecond count.
func marshalWatchSpec(s app.WatchSpec) (json.RawMessage, error) {
	return marshalRaw(struct {
		ID      string   `json:"id"`
		Type    string   `json:"type"`
		Subject string   `json:"subject"`
		Every   string   `json:"every"`
		Sinks   []string `json:"sinks"`
	}{
		ID:      s.ID,
		Type:    string(s.Kind),
		Subject: s.Subject,
		Every:   s.Every.String(),
		Sinks:   s.Sinks,
	})
}

// marshalRaw encodes one value without HTML escaping, the way every render
// of the contract does.
func marshalRaw(v any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// runWatchList runs `watch list`: the saved vigilances and the kind table,
// without touching the network.
func (b *builder) runWatchList(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	specs, err := a.WatchList()
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	meta := a.WatchMeta()
	if jsonlRequested(c.Root()) {
		return renderWatchListJSONL(w, specs, meta)
	}
	if jsonRequested(c.Root()) {
		return renderWatchListJSON(w, specs, meta)
	}
	return renderWatchListText(w, specs, meta)
}

// runWatchRun runs `watch run [ID]`: one vigilance or every saved one. The
// sinks read their credentials from the environment at delivery time; a
// missing one fails closed (D3).
func (b *builder) runWatchRun(c *cobra.Command, args []string) error {
	switch len(args) {
	case 0, 1:
	default:
		return errs.New(errs.TypeUsage, "Uso: alicante watch run [ID]. Ejecuta `alicante help watch` para ver el uso.")
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version, app.WithWatchOutput(watchNoticesWriter(c)))
	defer func() { _ = a.Close() }()
	var (
		results []app.WatchRunResult
		err     error
	)
	if len(args) == 1 {
		results, err = a.WatchRun(context.Background(), app.WatchRunQuery{ID: args[0]})
	} else {
		results, err = a.WatchRunAll(context.Background())
	}
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	meta := a.WatchMeta()
	if jsonlRequested(c.Root()) {
		return renderWatchRunJSONL(w, results, meta)
	}
	if jsonRequested(c.Root()) {
		return renderWatchRunJSON(w, results, meta)
	}
	return renderWatchRunText(w, results, meta)
}

// runWatchRm runs `watch rm ID`: the config loses the vigilance, without
// touching the network.
func (b *builder) runWatchRm(c *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errs.New(errs.TypeUsage, "Uso: alicante watch rm ID. Ejecuta `alicante watch list` para ver las guardadas.")
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	removed, err := a.WatchRemove(args[0])
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderWatchRemovedJSONL(w, args[0], removed, a.WatchMeta())
	}
	if jsonRequested(c.Root()) {
		return renderWatchRemovedJSON(w, args[0], removed, a.WatchMeta())
	}
	return renderWatchRemovedText(w, args[0], removed)
}

// ---- readable renders ----

// watchSinkCountPhrase is the count phrase of the list header.
func watchSinkCountPhrase(n int) string {
	if n == 1 {
		return "1 vigilancia guardada"
	}
	return fmt.Sprintf("%d vigilancias guardadas", n)
}

// watchEveryPhrase renders the period the way the table speaks: «cada 30m».
func watchEveryPhrase(d time.Duration) string {
	return "cada " + d.String()
}

// watchSinkPhrase renders the sink list of one vigilance.
func watchSinkPhrase(sinks []string) string {
	return strings.Join(sinks, ", ")
}

// watchPendingSuffix marks a kind whose source is a pending task, or one
// whose task is done but whose source publishes nothing to watch (water,
// DIA-04), so the list shows the truth about what run would do.
func watchPendingSuffix(kind app.WatchKind) string {
	if task, ok := app.WatchPendingTask(kind); ok {
		return " · fuente pendiente (" + task + ")"
	}
	if note, ok := app.WatchPendingNote(kind); ok {
		return " · sin sonda (" + note + ")"
	}
	return ""
}

// renderWatchAddedText writes the readable answer of `watch add`.
func renderWatchAddedText(w io.Writer, spec app.WatchSpec) error {
	if _, err := fmt.Fprintf(w, "Vigilancia guardada · %s\n", spec.ID); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Tipo: %s%s\n", spec.Kind, watchPendingSuffix(spec.Kind)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Asunto: %s\n", watchSubjectPhrase(spec)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Periodo: %s\n", watchEveryPhrase(spec.Every)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Sinks: %s\n", watchSinkPhrase(spec.Sinks)); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "\nGuardada en la configuración local (0600). Ejecuta `alicante watch run %s` para la primera lectura: guarda la referencia y no avisa de nada.\n", spec.ID)
	return err
}

// watchSubjectPhrase renders the subject of one vigilance: the taxes kind
// carries none by design.
func watchSubjectPhrase(spec app.WatchSpec) string {
	if shape, ok := app.WatchSubjectShape(spec.Kind); ok && shape == app.WatchSubjectNone {
		return "— (recordatorio local del calendario)"
	}
	return spec.Subject
}

// renderWatchListText writes the readable answer of `watch list`: one block
// per vigilance, plus the sink variables the answer needs no network for.
func renderWatchListText(w io.Writer, specs []app.WatchSpec, meta output.Meta) error {
	if _, err := fmt.Fprintf(w, "Vigilancias · %s\n\n", watchSinkCountPhrase(len(specs))); err != nil {
		return err
	}
	if len(specs) == 0 {
		if _, err := fmt.Fprintln(w, "Sin vigilancias guardadas: guarda una con `alicante watch add --type TIPO --subject ASUNTO --every PERIODO --sink CANAL`."); err != nil {
			return err
		}
	}
	for _, s := range specs {
		if _, err := fmt.Fprintf(w, "%s\n", s.ID); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "  Tipo: %s%s · Periodo: %s\n", s.Kind, watchPendingSuffix(s.Kind), watchEveryPhrase(s.Every)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "  Asunto: %s · Sinks: %s\n", watchSubjectPhrase(s), watchSinkPhrase(s.Sinks)); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nEstado local (id y hash de la última entrada vista en la base local) · %s", freshness(meta))
	if meta.Notice != nil {
		footer += " · " + *meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// renderWatchRunText writes the readable answer of `watch run`: one block
// per executed vigilance with what happened and what was delivered.
func renderWatchRunText(w io.Writer, results []app.WatchRunResult, meta output.Meta) error {
	if _, err := fmt.Fprintf(w, "Vigilancias ejecutadas · %s\n\n", watchRunCountPhrase(len(results))); err != nil {
		return err
	}
	if len(results) == 0 {
		if _, err := fmt.Fprintln(w, "Nada ejecutado."); err != nil {
			return err
		}
	}
	for _, r := range results {
		if _, err := fmt.Fprintf(w, "%s (%s)\n", r.WatchID, r.Kind); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "  %s\n", r.Notice); err != nil {
			return err
		}
		delivered := renderDeliveredPhrase(r.Delivered)
		if _, err := fmt.Fprintf(w, "  Última entrada: %s · Avisos: %s\n", r.LastEntryID, delivered); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nLos avisos solo llevan el título recortado y el enlace oficial · %s", freshness(meta))
	if meta.Notice != nil {
		footer += " · " + *meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// watchRunCountPhrase is the count phrase of the run header.
func watchRunCountPhrase(n int) string {
	if n == 1 {
		return "1 ejecutada"
	}
	return fmt.Sprintf("%d ejecutadas", n)
}

// renderDeliveredPhrase renders the per-sink delivery counts of one run in
// a stable order.
func renderDeliveredPhrase(delivered map[string]int) string {
	if len(delivered) == 0 {
		return "ninguno"
	}
	names := make([]string, 0, len(delivered))
	for name := range delivered {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%s×%d", name, delivered[name]))
	}
	return strings.Join(parts, ", ")
}

// renderWatchRemovedText writes the readable answer of `watch rm`.
func renderWatchRemovedText(w io.Writer, id string, removed bool) error {
	if _, err := fmt.Fprintf(w, "Vigilancia %s: borrada.\n", id); err != nil {
		return err
	}
	_ = removed
	return nil
}

// ---- JSON renders ----

// renderWatchJSON writes the §6.1 envelope of the add answer: the saved
// spec (and, in the same envelope, nothing else).
func renderWatchJSON(w io.Writer, env specsEnvelope, meta output.Meta) error {
	items, err := watchEnvelopeData(env)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: meta})
}

// renderWatchJSONL writes one envelope per line for the add answer.
func renderWatchJSONL(w io.Writer, items []json.RawMessage, meta output.Meta) error {
	for _, item := range items {
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{item}, Meta: meta}); err != nil {
			return err
		}
	}
	return nil
}

// marshalWatchSpecs encodes the saved specs for the list envelope.
func marshalWatchSpecs(specs []app.WatchSpec) ([]json.RawMessage, error) {
	items := make([]json.RawMessage, 0, len(specs))
	for _, s := range specs {
		b, err := marshalWatchSpec(s)
		if err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, nil
}

// renderWatchListJSON writes the §6.1 envelope of the list answer.
func renderWatchListJSON(w io.Writer, specs []app.WatchSpec, meta output.Meta) error {
	items, err := marshalWatchSpecs(specs)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: meta})
}

// renderWatchListJSONL writes one envelope per line for the list answer.
func renderWatchListJSONL(w io.Writer, specs []app.WatchSpec, meta output.Meta) error {
	items, err := marshalWatchSpecs(specs)
	if err != nil {
		return err
	}
	return renderWatchJSONL(w, items, meta)
}

// renderWatchRunJSON writes the §6.1 envelope of the run answer.
func renderWatchRunJSON(w io.Writer, results []app.WatchRunResult, meta output.Meta) error {
	items := make([]json.RawMessage, 0, len(results))
	for _, r := range results {
		b, err := marshalRaw(r)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: meta})
}

// renderWatchRunJSONL writes one envelope per line for the run answer.
func renderWatchRunJSONL(w io.Writer, results []app.WatchRunResult, meta output.Meta) error {
	for _, r := range results {
		b, err := marshalRaw(r)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderWatchRemovedJSON writes the §6.1 envelope of the rm answer.
func renderWatchRemovedJSON(w io.Writer, id string, removed bool, meta output.Meta) error {
	b, err := marshalRaw(watchRemovedItem{ID: id, Removed: removed})
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: meta})
}

// renderWatchRemovedJSONL writes one envelope per line for the rm answer.
func renderWatchRemovedJSONL(w io.Writer, id string, removed bool, meta output.Meta) error {
	b, err := marshalRaw(watchRemovedItem{ID: id, Removed: removed})
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: meta})
}

// watchRemovedItem is the data item of the rm answer.
type watchRemovedItem struct {
	ID      string `json:"id"`
	Removed bool   `json:"removed"`
}
