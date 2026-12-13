package cli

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

// This file holds the body of the `places` row (alias `equipamientos`,
// DIA-02): the listing of the municipal facilities (`places`), the full
// sheet (`places show ID`) and the sync that fills the local index
// (`places sync`). The row answers bare and on its subcommands; it reads
// its flags, asks the use-case layer of internal/app (never the source
// packages, AGENTS §5.1) and renders the result: readable lines by
// default, the §6.1 envelope with --json, one envelope per line with
// --jsonl. The listing and the show never touch the network — the index
// is `places sync`'s work (S9).

// registerPlacesBody attaches the real body of the `places` row: the
// row-level flags of §5.1 (persistent, so `places show` inherits
// --open-now) and the RunE that answers. The subcommands stay hidden like
// the ones of `regs`: the index presents the row and its help names the
// forms, so a subcommand tree never competes with the grouped index (P-14).
func registerPlacesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = placesLong
	fs := cmd.PersistentFlags()
	fs.String("kind", "", "filtra por el tipo publicado de la ficha (por ejemplo bibliotecas, mercados, museos): sin acentos ni mayúsculas")
	fs.Bool("open-now", false, "dice si está abierto ahora (aritmética sobre el horario publicado; null cuando no se puede interpretar)")
	cmd.RunE = b.runPlacesList
	show := &cobra.Command{
		Use:    "show ID",
		Short:  "Una ficha completa: dirección, teléfono, horario y Guía Urbana",
		Hidden: true,
		Args: func(c *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errs.New(errs.TypeUsage, "Indica el equipamiento: `alicante equipamientos show <id>`. Ejecuta `alicante equipamientos sync` si el índice está vacío.")
			}
			return nil
		},
		RunE: b.runPlacesShow,
	}
	sync := &cobra.Command{
		Use:    "sync",
		Short:  "Recorre las fichas del portal y llena el índice local (incremental por sha256)",
		Hidden: true,
		RunE:   b.runPlacesSync,
	}
	cmd.AddCommand(show, sync)
}

// placesLong is the help text of the row: what it answers, what it does
// not and where the inventory comes from.
const placesLong = `Bibliotecas, centros sociales, mercados, oficinas y polideportivos: dirección,
teléfono, horario y, si lo pides, si está abierto ahora.

  alicante places [--kind TIPO] [--open-now] [--grep TEXTO] [--limit N]
  alicante places show ID [--open-now]
  alicante places sync [--refresh]

El portal no publica un listado de equipamientos: el índice local lo rellena
` + "`places sync`" + `, que lee las fichas (` + "`/es/equipamientos/<id>`" + `) y sigue los enlaces
hermanos de cada una, respetando el Crawl-delay de 10 segundos del portal y
saltando lo que ya lleva el mismo sha256. ` + "`places`" + ` y ` + "`places show`" + ` leen ese
índice y nunca tocan la red; con el índice vacío lo dicen y proponen la
sincronización.

--kind compara con el tipo publicado en la ficha («Bibliotecas»), sin
importar acentos ni mayúsculas. --open-now es aritmética honesta sobre el
horario publicado: cuando el texto no encaja con una forma reconocible
(temporadas, salas, rangos de días y horas), open_now sale null y la notice
lo dice — nunca se adivina, y los festivos no se detectan.`

// runPlacesList runs the body of `places`: query flags in, use case out,
// render to stdout.
func (b *builder) runPlacesList(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q, err := placesQuery(c)
	if err != nil {
		return err
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.Places(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderPlacesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderPlacesEnvelope(w, res)
	}
	return renderPlacesText(w, res)
}

// placesQuery reads the flags of the listing. The listing serves the local
// index, so the cache flags cannot change anything: refusing them is the
// house answer to a silent no-op.
func placesQuery(c *cobra.Command) (app.PlacesQuery, error) {
	q := app.PlacesQuery{}
	var err error
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
		return q, usageFlag(err)
	}
	if q.OpenNow, err = c.Flags().GetBool("open-now"); err != nil {
		return q, usageFlag(err)
	}
	if q.Grep, err = c.Flags().GetString("grep"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit, err = c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	}
	if q.Limit < 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	for _, name := range []string{"refresh", "offline"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return q, errs.Newf(errs.TypeUsage, "La opción --%s no cambia nada en el listado de equipamientos: `places` lee el índice local y nunca toca la red. Usa `places sync` para actualizar el índice.", name)
		}
	}
	return q, nil
}

// quietRequested reports whether the caller silenced the progress
// diagnostics with --quiet (the common flag of §5.2): the sync progress of
// this row is the only consumer so far.
func quietRequested(root *cobra.Command) bool {
	f := root.PersistentFlags().Lookup("quiet")
	if f == nil {
		return false
	}
	value, err := root.PersistentFlags().GetBool("quiet")
	return err == nil && value
}

// placesCount is the count phrase of the header with Spanish agreement.
func placesCount(n int) string {
	if n == 1 {
		return "1 equipamiento"
	}
	return fmt.Sprintf("%d equipamientos", n)
}

// renderPlacesText writes the readable listing: header with the count, one
// block per facility and the footer with the source, the freshness and the
// notice (P-05).
func renderPlacesText(w io.Writer, res app.PlacesResult) error {
	if _, err := fmt.Fprintf(w, "Equipamientos municipales · %s\n\n", placesCount(len(res.Places))); err != nil {
		return err
	}
	if len(res.Places) == 0 {
		if _, err := fmt.Fprintln(w, "Sin equipamientos que servir."); err != nil {
			return err
		}
	}
	for i, place := range res.Places {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, place.Name); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s\n", placesTypeLine(place)); err != nil {
			return err
		}
		if place.Address != nil {
			if _, err := fmt.Fprintf(w, "    %s\n", *place.Address); err != nil {
				return err
			}
		}
		if place.OpenNow != nil {
			if _, err := fmt.Fprintf(w, "    Ahora: %s\n", openNowLine(*place.OpenNow)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    alicante equipamientos show %s\n\n", place.ID); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// placesTypeLine renders the kind the sheet publishes and the barrio it
// names; what the sheet does not publish leaves no line behind (P-04).
func placesTypeLine(place app.Place) string {
	parts := make([]string, 0, 2)
	if place.Kind != nil {
		parts = append(parts, *place.Kind)
	}
	if place.District != nil {
		parts = append(parts, "barrio "+*place.District)
	}
	if len(parts) == 0 {
		return "sin tipo publicado"
	}
	return strings.Join(parts, " · ")
}

// openNowLine is the readable word of the open_now field.
func openNowLine(open bool) string {
	if open {
		return "abierto"
	}
	return "cerrado"
}

// marshalPlace encodes one facility without HTML escaping, so names,
// addresses and URLs with «&» or comillas stay readable in the JSON
// contract.
func marshalPlace(place app.Place) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(place); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderPlacesEnvelope writes the §6.1 response of the listing.
func renderPlacesEnvelope(w io.Writer, res app.PlacesResult) error {
	places := make([]json.RawMessage, 0, len(res.Places))
	for _, place := range res.Places {
		body, err := marshalPlace(place)
		if err != nil {
			return err
		}
		places = append(places, body)
	}
	return output.JSON(w, output.Envelope{Data: places, Meta: res.Meta})
}

// renderPlacesJSONL writes one envelope per line (CORE-01).
func renderPlacesJSONL(w io.Writer, res app.PlacesResult) error {
	for _, place := range res.Places {
		body, err := marshalPlace(place)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// runPlacesShow answers `places show ID [--open-now]`: one facility in
// full from the local index.
func (b *builder) runPlacesShow(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	openNow, err := c.Flags().GetBool("open-now")
	if err != nil {
		return usageFlag(err)
	}
	// The filters of the listing cannot change a single sheet: refusing
	// them is the house answer to a silent no-op.
	for _, name := range []string{"kind", "grep", "limit", "refresh", "offline"} {
		if flag := c.Flags().Lookup(name); flag != nil && flag.Changed {
			return errs.Newf(errs.TypeUsage, "La opción --%s no se aplica a una ficha: `places show` sirve el equipamiento completo tal como el índice lo guarda.", name)
		}
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.PlacesShow(context.Background(), app.PlacesShowQuery{ID: args[0], OpenNow: openNow})
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderPlacesShowJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderPlacesShowEnvelope(w, res)
	}
	return renderPlacesShowText(w, res)
}

// renderPlacesShowText writes the readable sheet: the name, the type, the
// address and the contact details, the schedule verbatim, the description,
// the district, the update stamps and the Guía Urbana link.
func renderPlacesShowText(w io.Writer, res app.PlacesShowResult) error {
	place := res.Place
	if _, err := fmt.Fprintf(w, "%s\n", place.Name); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "    %s\n", placesTypeLine(place)); err != nil {
		return err
	}
	if place.Address != nil {
		if _, err := fmt.Fprintf(w, "    Dirección: %s\n", *place.Address); err != nil {
			return err
		}
	}
	for _, phone := range place.Phones {
		if _, err := fmt.Fprintf(w, "    Teléfono: %s\n", phone); err != nil {
			return err
		}
	}
	if place.Email != nil {
		if _, err := fmt.Fprintf(w, "    Correo: %s\n", *place.Email); err != nil {
			return err
		}
	}
	if len(place.Schedule) > 0 {
		if _, err := fmt.Fprintln(w, "\n  Horario (tal como lo publica la ficha):"); err != nil {
			return err
		}
		for _, line := range place.Schedule {
			if _, err := fmt.Fprintf(w, "    %s\n", line); err != nil {
				return err
			}
		}
	}
	if place.OpenNow != nil {
		if _, err := fmt.Fprintf(w, "\n  Ahora: %s\n", openNowLine(*place.OpenNow)); err != nil {
			return err
		}
	}
	if place.Description != nil {
		if _, err := fmt.Fprintf(w, "\n  %s\n", *place.Description); err != nil {
			return err
		}
	}
	if place.MapURL != nil {
		if _, err := fmt.Fprintf(w, "\n  Guía Urbana: %s\n", *place.MapURL); err != nil {
			return err
		}
	}
	if place.ChangedAt != nil {
		if _, err := fmt.Fprintf(w, "  Última actualización de la ficha: %s\n", *place.ChangedAt); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderPlacesShowEnvelope writes the §6.1 envelope of one facility.
func renderPlacesShowEnvelope(w io.Writer, res app.PlacesShowResult) error {
	body, err := marshalPlace(res.Place)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderPlacesShowJSONL writes the one facility as one JSONL line.
func renderPlacesShowJSONL(w io.Writer, res app.PlacesShowResult) error {
	body, err := marshalPlace(res.Place)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// runPlacesSync answers `places sync [--refresh]`: the walk that fills the
// local index, with its progress on stderr, never on stdout (S9).
func (b *builder) runPlacesSync(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.PlacesSyncQuery{}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	if !quietRequested(c.Root()) {
		stderr := c.ErrOrStderr()
		_, _ = fmt.Fprintln(stderr, "Leyendo las fichas de equipamiento del portal; la primera pasada respeta el Crawl-delay y tarda varios minutos.")
		q.Progress = func(slug string) {
			_, _ = fmt.Fprintf(stderr, "Leyendo %s…\n", slug)
		}
	}
	a := newApp(b.version)
	defer func() { _ = a.Close() }()
	res, err := a.PlacesSync(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderPlacesSyncJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderPlacesSyncEnvelope(w, res)
	}
	return renderPlacesSyncText(w, res)
}

// renderPlacesSyncText writes what the walk did: the counts and the
// courtesy notice of the crawl delay.
func renderPlacesSyncText(w io.Writer, res app.PlacesSyncResult) error {
	if _, err := fmt.Fprintf(w, "Índice de equipamientos · %d fichas vistas\n\n", res.Seen); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "  Guardadas: %d\n  Saltadas (ya estaban): %d\n  Fallidas: %d\n\n", res.Downloaded, res.Skipped, res.Failed); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · Portal del Ayuntamiento · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// placesSyncPayload is the JSON body of a sync answer.
type placesSyncPayload struct {
	Seen       int `json:"seen"`
	Downloaded int `json:"downloaded"`
	Skipped    int `json:"skipped"`
	Failed     int `json:"failed"`
}

// renderPlacesSyncEnvelope writes the §6.1 envelope of the sync counts.
func renderPlacesSyncEnvelope(w io.Writer, res app.PlacesSyncResult) error {
	body, err := json.Marshal(placesSyncPayload{Seen: res.Seen, Downloaded: res.Downloaded, Skipped: res.Skipped, Failed: res.Failed})
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}

// renderPlacesSyncJSONL writes the sync counts as one line.
func renderPlacesSyncJSONL(w io.Writer, res app.PlacesSyncResult) error {
	body, err := json.Marshal(placesSyncPayload{Seen: res.Seen, Downloaded: res.Downloaded, Skipped: res.Skipped, Failed: res.Failed})
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{body}, Meta: res.Meta})
}
