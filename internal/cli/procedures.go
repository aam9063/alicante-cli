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
	"github.com/aam9063/alicante-cli/internal/model"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/spf13/cobra"
)

// This file holds the body of the `procedures` row (alias `tramites`,
// SEDE-03): `procedures search [TEXT] [--area]` and `procedures show ID`
// (§5.1). The two subcommands dispatch here, inside the row command, so the
// tree keeps exactly the visible commands of the index (P-14) while the
// `procedures do …` family of Ola 2B keeps its own route. It reads its
// flags, asks the use-case layer of internal/app (never the source packages,
// AGENTS §5.1) and renders: readable fichas by default, the §6.1 envelope
// with --json, one envelope per line with --jsonl.

// registerProceduresBody attaches the real body of the `procedures` row: the
// row-level flag of §5.1 and the RunE that dispatches the two subcommands.
func registerProceduresBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Flags().String("area", "", "filtra el catálogo por epígrafe")
	cmd.RunE = b.runProcedures
}

// runProcedures dispatches the row: no subcommand or `search` lists the
// catalog, `show` returns one ficha, anything else is a usage error that
// names the two ways of the row.
func (b *builder) runProcedures(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	sub := ""
	rest := args
	if len(args) > 0 {
		sub = args[0]
		rest = args[1:]
	}
	a := app.New(b.version)
	ctx := context.Background()
	w := c.OutOrStdout()
	switch sub {
	case "", "search":
		q, err := proceduresSearchQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.Procedures(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderProceduresJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderProceduresSearchEnvelope(w, res)
		default:
			return renderProceduresSearchText(w, res)
		}
	case "show":
		if len(rest) != 1 {
			return errs.New(errs.TypeUsage, "Uso: alicante procedures show ID. Ejecuta `alicante tramites search` para ver los identificadores.")
		}
		q, err := procedureShowQuery(c)
		if err != nil {
			return err
		}
		q.ID = rest[0]
		res, err := a.Procedure(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderProcedureJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderProcedureShowEnvelope(w, res)
		default:
			return renderProcedureShowText(w, res)
		}
	default:
		return errs.Newf(errs.TypeUsage, "Subcomando desconocido: «%s». Uso: alicante procedures search [TEXTO] [--area ÁREA] o alicante procedures show ID.", sub)
	}
}

// proceduresSearchQuery reads the flags of the search into the use-case
// query: one positional TEXT, --area, and the common flags of §5.2.
func proceduresSearchQuery(c *cobra.Command, rest []string) (app.ProceduresQuery, error) {
	q := app.ProceduresQuery{}
	switch len(rest) {
	case 0:
	case 1:
		q.Text = rest[0]
	default:
		return q, errs.New(errs.TypeUsage, "Uso: alicante procedures search [TEXTO] [--area ÁREA]: un solo texto de búsqueda.")
	}
	var err error
	if q.Area, err = c.Flags().GetString("area"); err != nil {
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
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		// The catalog only has the in-process cache of the fetch, so in a
		// fresh CLI process --offline can never serve anything: the honest
		// answer is a usage error that says so (same as `edictos`).
		return q, errs.New(errs.TypeUsage, "El catálogo de trámites no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// procedureShowQuery reads the common flags `show` honours.
func procedureShowQuery(c *cobra.Command) (app.ProcedureQuery, error) {
	q := app.ProcedureQuery{}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		return q, errs.New(errs.TypeUsage, "El catálogo de trámites no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// procedureCount is the count phrase of the header with Spanish agreement:
// one procedure is «1 trámite», zero and more are «N trámites».
func procedureCount(n int) string {
	if n == 1 {
		return "1 trámite"
	}
	return fmt.Sprintf("%d trámites", n)
}

// renderProceduresSearchText writes the readable catalog: a one-line header
// with the count, one block per row of the catalog with its epigrafe, and a
// footer with the source and the freshness.
func renderProceduresSearchText(w io.Writer, res app.ProceduresResult) error {
	if _, err := fmt.Fprintf(w, "Catálogo de trámites · %s\n\n", procedureCount(len(res.Procedures))); err != nil {
		return err
	}
	if len(res.Procedures) == 0 {
		if _, err := fmt.Fprintln(w, "Sin trámites con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, p := range res.Procedures {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, p.Title); err != nil {
			return err
		}
		if p.Area != nil {
			if _, err := fmt.Fprintf(w, "    Área: %s\n", *p.Area); err != nil {
				return err
			}
		}
		if p.OnlineURL != nil {
			if _, err := fmt.Fprintf(w, "    Trámite online: %s\n\n", *p.OnlineURL); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "    Ficha: %s\n\n", p.Base.SourceURL); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// renderProcedureShowText writes the readable ficha: title and epigrafe, the
// description, the documents and places the sheet gives, the online link with
// its handoff of §6.4, and the footer with the source and the freshness.
func renderProcedureShowText(w io.Writer, res app.ProcedureResult) error {
	p := res.Procedure
	if _, err := fmt.Fprintln(w, p.Title); err != nil {
		return err
	}
	if p.Area != nil {
		if _, err := fmt.Fprintf(w, "Área: %s\n", *p.Area); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	if p.Description != nil {
		if _, err := fmt.Fprintln(w, *p.Description); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if len(p.Documents) > 0 {
		if _, err := fmt.Fprintln(w, "Documentación:"); err != nil {
			return err
		}
		for _, d := range p.Documents {
			line := "  - " + d.Title
			if d.URL != nil {
				line += " · " + *d.URL
			}
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	if len(p.Places) > 0 {
		if _, err := fmt.Fprintln(w, "Lugares de presentación:"); err != nil {
			return err
		}
		for _, place := range p.Places {
			if _, err := fmt.Fprintf(w, "  - %s\n", place); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	switch {
	case p.OnlineURL != nil:
		if _, err := fmt.Fprintf(w, "Trámite online: %s\n", *p.OnlineURL); err != nil {
			return err
		}
		if p.Handoff != nil {
			if _, err := fmt.Fprintf(w, "  Identificación: %s\n", spanishMethods(p.Handoff.Methods)); err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "  %s\n", p.Handoff.Instructions); err != nil {
				return err
			}
		}
	default:
		// No link on the sheet, no handoff: what the page does not give is
		// said, never invented (P-04, T3).
		if _, err := fmt.Fprintln(w, "Trámite online: sin enlace en la ficha."); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Ficha: %s\n", p.Base.SourceURL); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · Ayuntamiento de Alicante · %s\n", res.Meta.Source, freshness(res.Meta))
	return err
}

// spanishMethods renders the identification methods of a handoff for a person
// reading the terminal.
func spanishMethods(methods []string) string {
	names := make([]string, 0, len(methods))
	for _, m := range methods {
		switch m {
		case output.MethodClave:
			names = append(names, "Cl@ve")
		case output.MethodCertificate:
			names = append(names, "certificado digital")
		default:
			names = append(names, m)
		}
	}
	return strings.Join(names, " o ")
}

// marshalProcedure encodes one procedure without HTML escaping, so URLs and
// titles with «&» stay readable in the JSON contract.
func marshalProcedure(p model.Procedure) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderProceduresSearchEnvelope writes the §6.1 response: one envelope with
// the normalized catalog rows and the meta block.
func renderProceduresSearchEnvelope(w io.Writer, res app.ProceduresResult) error {
	items := make([]json.RawMessage, 0, len(res.Procedures))
	for _, p := range res.Procedures {
		b, err := marshalProcedure(p)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderProceduresJSONL writes one envelope per line (CORE-01): every line
// carries one row of the catalog and the meta of the batch.
func renderProceduresJSONL(w io.Writer, res app.ProceduresResult) error {
	for _, p := range res.Procedures {
		b, err := marshalProcedure(p)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderProcedureShowEnvelope writes the §6.1 response for one ficha.
func renderProcedureShowEnvelope(w io.Writer, res app.ProcedureResult) error {
	b, err := marshalProcedure(res.Procedure)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderProcedureJSONL writes the ficha as one JSONL envelope (CORE-01).
func renderProcedureJSONL(w io.Writer, res app.ProcedureResult) error {
	b, err := marshalProcedure(res.Procedure)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}
