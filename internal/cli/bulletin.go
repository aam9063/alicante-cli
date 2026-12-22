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

// This file holds the body of the `bulletin` row (alias `boletin`, PUB-03):
// the Ayuntamiento's announcements in each official bulletin. The body of
// `bulletin boe` — and of the bare `bulletin`/`boletin`, the BOE being the
// bulletin implemented — is done; `bop` and `dogv` were visible holes until
// their tasks (PUB-02, PUB-04). It reads its flags, asks the use-case layer
// of internal/app (never the source packages, AGENTS §5.1) and renders the
// result: readable announcements by default, the §6.1 envelope with --json,
// one envelope per line with --jsonl.

// registerBulletinBody attaches the real body of the `bulletin` row.
func registerBulletinBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = bulletinLong
	cmd.Args = bulletinArgs
	cmd.RunE = b.runBulletin
}

// bulletinLong is the help text of the row: what it answers and how.
const bulletinLong = `Los anuncios del Ayuntamiento en cada boletín oficial.

  alicante bulletin boe [--since AAAA-MM-DD] [--grep TEXTO] [--json] [--jsonl]
  alicante bulletin dogv [--since AAAA-MM-DD] [--grep TEXTO] [--json] [--jsonl]
  alicante boletin            (atajo del BOE)
  alicante bulletin bop       (las referencias al BOP que el Ayuntamiento publica)

Del BOE se lee el sumario diario de su API de datos abiertos y se quedan solo
los anuncios del Ayuntamiento de Alicante/Alacant. Del DOGV se lee el número
diario de su API y se queda solo lo publicado por el Ayuntamiento de
Alicante, en su edición en castellano. Sin boletín indicado responde el BOE.
El texto de cada anuncio se lee en el boletín, no aquí.`

// bulletinArgs validates the boletín argument: bare, `boe` (or the Spanish
// aliases of the other rows' style are not defined for the bulletins) run
// the BOE body; `bop` and `dogv` run their own; anything else is a usage
// error that names the accepted boletines.
func bulletinArgs(c *cobra.Command, args []string) error {
	switch len(args) {
	case 0, 1:
		return nil
	default:
		return errs.New(errs.TypeUsage, "Uso: alicante bulletin bop|boe|dogv. Ejecuta `alicante help boletin` para ver el uso.")
	}
}

// runBulletin runs the body: query flags in, use case out, render to stdout.
func (b *builder) runBulletin(c *cobra.Command, args []string) error {
	boletin := ""
	if len(args) == 1 {
		boletin = args[0]
	}
	switch boletin {
	case "", "boe", "dogv", "bop":
	default:
		return errs.Newf(errs.TypeUsage, "El boletín %s no existe: usa `alicante bulletin bop|boe|dogv`. Ejecuta `alicante help boletin` para ver el uso.", boletin)
	}
	q, err := bulletinQuery(c, boletin)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	var res app.BulletinResult
	switch boletin {
	case "dogv":
		res, err = a.BulletinDOGV(context.Background(), q)
	case "bop":
		res, err = a.BulletinBOP(context.Background(), q)
	default:
		res, err = a.BulletinBOE(context.Background(), q)
	}
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderBulletinJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderBulletinEnvelope(w, res)
	}
	return renderBulletinTextOf(w, boletinLabel(boletin), boletinAPILabel(boletin), boletinEmptyWord(boletin), res)
}

// boletinEmptyWord is the noun of the empty-day sentence: the BOE serves
// daily sumarios, the DOGV daily numbers.
func boletinEmptyWord(boletin string) string {
	switch boletin {
	case "dogv":
		return "los números consultados"
	case "bop":
		return "las referencias publicadas por el Ayuntamiento"
	}
	return "los sumarios consultados"
}

// boletinLabel is the header label of each boletín branch. The bare row and
// `boe` render exactly as PUB-03 did; `dogv` renders with its own name.
func boletinLabel(boletin string) string {
	switch boletin {
	case "dogv":
		return "DOGV"
	case "bop":
		return "BOP"
	}
	return "BOE"
}

// boletinAPILabel is the footer label of the API each branch reads.
func boletinAPILabel(boletin string) string {
	switch boletin {
	case "dogv":
		return "API del DOGV (dogv.gva.es)"
	case "bop":
		return "referencias al BOP publicadas por el Ayuntamiento"
	}
	return "API de datos abiertos del BOE"
}

// bulletinQuery reads the flags of the command into the use-case query. The
// --since, --grep, --limit, --refresh and --offline flags of §5.2 are common
// flags of the root; --until does not apply to a daily API (the row of §5.1
// does not define it), so asking for it is a usage error, not a no-op. The
// messages name the boletín asked for; the BOE branch keeps the PUB-03
// wording byte for byte.
func bulletinQuery(c *cobra.Command, boletin string) (app.BulletinQuery, error) {
	q := app.BulletinQuery{}
	var err error
	if until, err := c.Flags().GetString("until"); err == nil && until != "" {
		switch boletin {
		case "dogv":
			return q, errs.New(errs.TypeUsage, "La opción --until no se aplica al DOGV diario: el rango se consulta con --since, hasta el día de hoy.")
		case "bop":
			return q, errs.New(errs.TypeUsage, "La opción --until no se aplica al BOP: sus referencias se filtran con --since por la fecha del boletín.")
		}
		return q, errs.New(errs.TypeUsage, "La opción --until no se aplica al sumario diario del BOE: el rango se consulta con --since, hasta el día de hoy.")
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
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline && boletin == "bop" {
		// The BOP row reads the local normativa index, which IS persistent:
		// --offline is exactly its mode and it never asks the network (S5).
		q.Offline = true
	} else if q.Offline {
		// Neither API branch keeps a persistent cache (S7: nothing of the
		// announcements is written to disk), so in a fresh CLI process
		// --offline can never serve anything: the honest answer is a usage
		// error that says so, not the misleading source_unavailable network
		// failure.
		if boletin == "dogv" {
			return q, errs.New(errs.TypeUsage, "El DOGV no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
		}
		return q, errs.New(errs.TypeUsage, "El BOE no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	if q.Since, err = dateFlag(c, "since"); err != nil {
		return q, err
	}
	return q, nil
}

// bulletinCount is the count phrase of the header with Spanish agreement:
// one announcement is «1 anuncio», zero and more are «N anuncios».
func bulletinCount(n int) string {
	if n == 1 {
		return "1 anuncio"
	}
	return fmt.Sprintf("%d anuncios", n)
}

// renderBulletinText writes the readable output of §5.4/UX-04: a one-line
// header with what it is and how many there are, one block per announcement,
// and a footer with the source and the freshness.
func renderBulletinText(w io.Writer, res app.BulletinResult) error {
	return renderBulletinTextOf(w, "BOE", "API de datos abiertos del BOE", "los sumarios consultados", res)
}

// renderBulletinTextOf writes the readable render of one boletín branch:
// a one-line header with the boletín and the count, one block per
// announcement, and a footer with the source, the API, the freshness and —when
// the answer carries one— the meta.notice. The notice line is shared by both
// branches, so the BOE output grows it too when the API says something
// (review JD-A-003).
func renderBulletinTextOf(w io.Writer, boletin, apiLabel, emptyWord string, res app.BulletinResult) error {
	if _, err := fmt.Fprintf(w, "%s · %s del Ayuntamiento\n\n", boletin, bulletinCount(len(res.Entries))); err != nil {
		return err
	}
	if len(res.Entries) == 0 {
		if _, err := fmt.Fprintf(w, "Sin anuncios del Ayuntamiento en %s.\n", emptyWord); err != nil {
			return err
		}
	}
	for i, e := range res.Entries {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, e.Title); err != nil {
			return err
		}
		boletin := "Boletín del " + e.Date.String()
		if e.Number != nil {
			boletin += " (nº " + *e.Number + ")"
		}
		if _, err := fmt.Fprintf(w, "    %s · %s\n", boletin, kindOrEmpty(e.Kind)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    %s\n\n", e.URL); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("Fuente: %s · %s · %s", res.Meta.Attribution, apiLabel, freshness(res.Meta))
	if res.Meta.Notice != nil {
		// The notice explains what was consulted and what the source did not
		// publish: on a day without a DOGV number it is the difference between
		// «no hay anuncios» and «no había boletín», so the readable answer says
		// it like the other rows do (PUB-06).
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// kindOrEmpty renders the kind line: the section and epigraph the item
// carries, or the neutral dash when the source gave none.
func kindOrEmpty(kind *string) string {
	if kind == nil || *kind == "" {
		return "—"
	}
	return *kind
}

// marshalBulletin encodes one entry without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract.
func marshalBulletin(e model.BulletinEntry) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderBulletinEnvelope writes the §6.1 response: one envelope with the
// normalized entries and the meta block.
func renderBulletinEnvelope(w io.Writer, res app.BulletinResult) error {
	items := make([]json.RawMessage, 0, len(res.Entries))
	for _, e := range res.Entries {
		b, err := marshalBulletin(e)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBulletinJSONL writes one envelope per line (CORE-01): every line
// carries one entry and the meta of the batch.
func renderBulletinJSONL(w io.Writer, res app.BulletinResult) error {
	for _, e := range res.Entries {
		b, err := marshalBulletin(e)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}
