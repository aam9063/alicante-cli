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
	"github.com/spf13/pflag"
)

// This file holds the body of the `appointments` row (alias `cita`,
// CITA-01): the gestiones with online booking and the free times of a day.
// The two subcommands of §5.1 dispatch here, inside the row command, the way
// the procedures row does, so the tree keeps exactly the visible commands of
// the index (P-14): `appointments services [--area]` (alias `cita
// servicios`) and `appointments slots SERVICE --date` (alias `cita horas`).
// The rest of the row (days, next, book, ver, anular) arrives with its own
// waves: booking is CITA-03 and always asks for --confirm after the yes of
// the person. It reads its flags, asks the use-case layer of internal/app
// (never the source packages, AGENTS §5.1) and renders: readable fichas by
// default, the §6.1 envelope with --json, one envelope per line with
// --jsonl.

// appointmentsLong is the help text of the row: it names the seven ways of
// §5.1 — all implemented — and states the confirmation contract of the two
// writes: without --confirm they are a simulation that never touches the
// network, with it exactly one request goes out (review CITA-03, JD-B-004:
// the help must not claim the writes live somewhere else).
const appointmentsLong = "Las gestiones con cita se listan con `cita servicios [--area LETRA]`,\n" +
	"los días con hueco con `cita dias SERVICIO [--from AAAA-MM-DD]`,\n" +
	"las horas libres de un día con `cita horas SERVICIO --date AAAA-MM-DD`\n" +
	"y el primer hueco que encaja con `cita proxima SERVICIO [--before AAAA-MM-DD] [--morning|--afternoon]`.\n\n" +
	"La cita reservada se consulta con `cita ver --code CODIGO --document DOCUMENTO\n" +
	"[--document-type NIF|NIE|PASAPORTE|CIF]`, se reserva con `cita reservar SERVICIO\n" +
	"--date AAAA-MM-DD --time HH:MM --profile NOMBRE|--from-file F [--confirm]`\n" +
	"y se anula con `cita anular --code CODIGO --document DOCUMENTO [--confirm]`.\n\n" +
	"Reservar y anular nunca envían nada sin --confirm: sin él son una simulación\n" +
	"que muestra lo que se enviaría, con el documento, el teléfono y el correo\n" +
	"enmascarados, y termina sin tocar la red. Con --confirm se envía exactamente\n" +
	"una petición, sin reintentos. `cita ver` solo consulta: no envía nada.\n" +
	"--from-file F es un fichero TOML con una tabla [[profiles]] y los mismos\n" +
	"campos que un perfil guardado (name, document, document_type, given_name,\n" +
	"family_name, second_family_name, phone, email, reason); sirve para un\n" +
	"perfil único.\n\n" +
	"`cita proxima` entiende por mañana las horas anteriores a las 14:00 y por\n" +
	"tarde las de las 14:00 en adelante. Sin `--from`, `cita dias` empieza mañana;\n" +
	"las dos recorren el horizonte que la propia gestión publica (su maxCitas),\n" +
	"un día por petición, y sin hueco en todo el horizonte avisan de ello. Un\n" +
	"`--from` posterior al último día consultable es un error que lo nombra.\n\n" +
	"SERVICIO se escribe ÁREA-COLA, por ejemplo R-A (Sanciones de Tráfico).\n" +
	"Esa forma compuesta es una unión de alicante-cli: la fuente no tiene ese\n" +
	"código; una cita se identifica con el par (idServicio, idCola), dos letras\n" +
	"separadas, y el id de la cola es local a su área."

// registerAppointmentsBody attaches the real body of the `appointments` row:
// the row-level flags and the RunE that dispatches the two subcommands.
func registerAppointmentsBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = appointmentsLong
	cmd.Flags().String("area", "", "solo las gestiones de esta área (la letra de la cita previa, por ejemplo R)")
	cmd.Flags().String("date", "", "el día de las horas libres (AAAA-MM-DD)")
	cmd.Flags().String("from", "", "el primer día del recorrido de `cita dias` (AAAA-MM-DD; por defecto, mañana)")
	cmd.Flags().String("before", "", "no buscar más allá de este día con `cita proxima` (AAAA-MM-DD)")
	cmd.Flags().Bool("morning", false, "solo horas de mañana (antes de las 14:00) con `cita proxima`")
	cmd.Flags().Bool("afternoon", false, "solo horas de tarde (desde las 14:00) con `cita proxima`")
	cmd.Flags().String("time", "", "la hora del hueco que se reserva (HH:MM)")
	cmd.Flags().String("profile", "", "el perfil con los datos de la persona (un perfil guardado)")
	cmd.Flags().String("from-file", "", "un fichero de perfil TOML con los datos de la persona")
	cmd.Flags().String("code", "", "el código de la cita (lo dio la reserva)")
	cmd.Flags().String("document", "", "el documento con el que se reservó la cita (DNI, NIE, pasaporte o CIF)")
	cmd.Flags().String("document-type", "", "el tipo de documento: NIF, NIE, PASAPORTE o CIF")
	cmd.Flags().Bool("confirm", false, "confirmar de verdad: sin esto, reservar y anular simulan")
	cmd.RunE = b.runAppointments
}

// appointmentsUsage names the subcommands the row implements today, in the
// order the feature map lists them.
const appointmentsUsage = "alicante cita servicios [--area LETRA] · " +
	"alicante cita dias SERVICIO [--from AAAA-MM-DD] · " +
	"alicante cita horas SERVICIO --date AAAA-MM-DD · " +
	"alicante cita proxima SERVICIO [--before AAAA-MM-DD] [--morning|--afternoon] · " +
	"alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE [--confirm] · " +
	"alicante cita ver --code CODIGO --document DOCUMENTO · " +
	"alicante cita anular --code CODIGO --document DOCUMENTO [--confirm]"

// runAppointments dispatches the row: `services` lists the gestiones,
// `slots` answers the free times of a day, anything else is a usage error
// that names the two ways of the row and the ones still to come.
func (b *builder) runAppointments(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	sub := ""
	rest := args
	if len(args) > 0 {
		sub = args[0]
		rest = args[1:]
	}
	a := newApp(b.version)
	ctx := context.Background()
	w := c.OutOrStdout()
	switch sub {
	case "services", "servicios":
		if len(rest) != 0 {
			return errs.New(errs.TypeUsage, "Uso: alicante cita servicios [--area LETRA]: este listado no lleva argumentos.")
		}
		q, err := servicesQuery(c)
		if err != nil {
			return err
		}
		res, err := a.AppointmentServices(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderServicesJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderServicesEnvelope(w, res)
		default:
			return renderServicesText(w, res)
		}
	case "days", "dias", "días":
		q, err := daysQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentDays(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderDaysJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderDaysEnvelope(w, res)
		default:
			return renderDaysText(w, res)
		}
	case "next", "proxima", "próxima":
		q, err := nextQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentNext(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderNextJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderNextEnvelope(w, res)
		default:
			return renderNextText(w, res)
		}
	case "book", "reservar":
		q, err := bookQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentBook(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderBookJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderBookEnvelope(w, res)
		default:
			return renderBookText(w, res)
		}
	case "show", "ver":
		q, err := showQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentShow(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderShowJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderShowEnvelope(w, res)
		default:
			return renderShowText(w, res)
		}
	case "cancel", "anular":
		q, err := cancelQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentCancel(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderCancelJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderCancelEnvelope(w, res)
		default:
			return renderCancelText(w, res)
		}
	case "slots", "horas":
		q, err := slotsQuery(c, rest)
		if err != nil {
			return err
		}
		res, err := a.AppointmentSlots(ctx, q)
		if err != nil {
			return err
		}
		switch {
		case jsonlRequested(c.Root()):
			return renderSlotsJSONL(w, res)
		case jsonRequested(c.Root()):
			return renderSlotsEnvelope(w, res)
		default:
			return renderSlotsText(w, res)
		}
	case "":
		return errs.New(errs.TypeUsage, "Uso: "+appointmentsUsage+".")
	default:
		return errs.Newf(errs.TypeUsage,
			"Subcomando desconocido: «%s». Los subcomandos implementados hoy son: %s.", sub, appointmentsUsage)
	}
}

// citaWriteFlagsForeign are the flags of the writes and of the booked cita
// (CITA-03): given to a read way of the row they are refused with their home
// named, never ignored in silence (§5.2, review CITA-03, JD-B-006). The
// caller adds the flags of the other read ways on top.
func citaWriteFlagsForeign() map[string]string {
	return map[string]string{
		"code":          "--code es de la cita ya reservada (`cita ver` y `cita anular`)",
		"document":      "--document es de la cita ya reservada (`cita ver` y `cita anular`)",
		"document-type": "--document-type es del documento de la reserva y de las citas ya reservadas",
		"profile":       "--profile es de la reserva (`cita reservar`)",
		"from-file":     "--from-file es de la reserva (`cita reservar`)",
		"time":          "--time es de la reserva (`cita reservar`)",
		"confirm":       "--confirm es de `cita reservar` y `cita anular`: las lecturas no envían nada",
	}
}

// servicesQuery reads the flags of the listing into the use-case query.
// The área is normalized the same way the SERVICE token is — lower case and
// surrounding blanks reach the listing as the letter of the cita previa —
// and --date belongs to the free hours: a silent ignore would answer a
// different question than the one asked (§5.2).
func servicesQuery(c *cobra.Command) (app.ServicesQuery, error) {
	q := app.ServicesQuery{}
	var err error
	if q.Area, err = c.Flags().GetString("area"); err != nil {
		return q, usageFlag(err)
	}
	q.Area = strings.ToUpper(strings.TrimSpace(q.Area))
	if q.Limit, err = readLimit(c); err != nil {
		return q, err
	}
	if dateFlag, err := c.Flags().GetString("date"); err != nil {
		return q, usageFlag(err)
	} else if dateFlag != "" {
		return q, errs.New(errs.TypeUsage, "La opción --date es de las horas libres: `cita servicios` no la admite.")
	}
	foreign := citaWriteFlagsForeign()
	foreign["from"] = "--from es del recorrido de los días (`cita dias`)"
	foreign["before"] = "--before es del primer hueco (`cita proxima`)"
	foreign["morning"] = "--morning es del primer hueco (`cita proxima`)"
	foreign["afternoon"] = "--afternoon es del primer hueco (`cita proxima`)"
	if err := refuseForeignFlags(c, "servicios", foreign); err != nil {
		return q, err
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		// The cita source has no persistent cache, so in a fresh CLI process
		// --offline can never serve anything: the honest answer is a usage
		// error that says so, not the misleading network failure.
		return q, errs.New(errs.TypeUsage, "La cita previa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// slotsQuery reads the SERVICE token and the --date flag into the use-case
// query. --area belongs to the listing: a silent ignore would answer a
// different question than the one asked (§5.2).
func slotsQuery(c *cobra.Command, rest []string) (app.SlotsQuery, error) {
	q := app.SlotsQuery{}
	if len(rest) != 1 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita horas SERVICIO --date AAAA-MM-DD (por ejemplo: alicante cita horas R-A --date 2026-12-11).")
	}
	area, queue, err := parseServiceToken(rest[0])
	if err != nil {
		return q, err
	}
	q.Area, q.Queue = area, queue
	value, err := c.Flags().GetString("date")
	if err != nil {
		return q, usageFlag(err)
	}
	if value == "" {
		return q, errs.New(errs.TypeUsage, "Indica el día: alicante cita horas SERVICIO --date AAAA-MM-DD.")
	}
	d, err := model.ParseDate(value)
	if err != nil {
		return q, errs.Newf(errs.TypeUsage, "La fecha --date %q no es válida: usa el formato AAAA-MM-DD.", value)
	}
	q.Date = d
	if q.Limit, err = readLimit(c); err != nil {
		return q, err
	}
	if areaFlag, err := c.Flags().GetString("area"); err != nil {
		return q, usageFlag(err)
	} else if areaFlag != "" {
		return q, errs.New(errs.TypeUsage, "La opción --area es del listado de gestiones: `cita horas` no la admite.")
	}
	foreign := citaWriteFlagsForeign()
	foreign["from"] = "--from es del recorrido de los días (`cita dias`)"
	foreign["before"] = "--before es del primer hueco (`cita proxima`)"
	foreign["morning"] = "--morning es del primer hueco (`cita proxima`)"
	foreign["afternoon"] = "--afternoon es del primer hueco (`cita proxima`)"
	if err := refuseForeignFlags(c, "horas", foreign); err != nil {
		return q, err
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		return q, errs.New(errs.TypeUsage, "La cita previa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// daysQuery reads the SERVICE token and the --from flag into the use-case
// query of `cita dias`. The flags of the other ways of the row are refused
// loudly: a silent ignore would answer a different question than the one
// asked (§5.2).
func daysQuery(c *cobra.Command, rest []string) (app.DaysQuery, error) {
	q := app.DaysQuery{}
	if len(rest) != 1 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita dias SERVICIO [--from AAAA-MM-DD] (por ejemplo: alicante cita dias R-A).")
	}
	area, queue, err := parseServiceToken(rest[0])
	if err != nil {
		return q, err
	}
	q.Area, q.Queue = area, queue
	value, err := c.Flags().GetString("from")
	if err != nil {
		return q, usageFlag(err)
	}
	if value != "" {
		d, err := model.ParseDate(value)
		if err != nil {
			return q, errs.Newf(errs.TypeUsage, "La fecha --from %q no es válida: usa el formato AAAA-MM-DD.", value)
		}
		q.From = &d
	}
	if q.Limit, err = readLimit(c); err != nil {
		return q, err
	}
	foreign := citaWriteFlagsForeign()
	foreign["date"] = "--date es de las horas libres"
	foreign["before"] = "--before es del primer hueco (`cita proxima`)"
	foreign["morning"] = "--morning es del primer hueco (`cita proxima`)"
	foreign["afternoon"] = "--afternoon es del primer hueco (`cita proxima`)"
	if err := refuseForeignFlags(c, "dias", foreign); err != nil {
		return q, err
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		return q, errs.New(errs.TypeUsage, "La cita previa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// nextQuery reads the SERVICE token, --before and the --morning/--afternoon
// pair into the use-case query of `cita proxima`.
func nextQuery(c *cobra.Command, rest []string) (app.NextQuery, error) {
	q := app.NextQuery{}
	if len(rest) != 1 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita proxima SERVICIO [--before AAAA-MM-DD] [--morning|--afternoon] (por ejemplo: alicante cita proxima R-A --morning).")
	}
	area, queue, err := parseServiceToken(rest[0])
	if err != nil {
		return q, err
	}
	q.Area, q.Queue = area, queue
	value, err := c.Flags().GetString("before")
	if err != nil {
		return q, usageFlag(err)
	}
	if value != "" {
		d, err := model.ParseDate(value)
		if err != nil {
			return q, errs.Newf(errs.TypeUsage, "La fecha --before %q no es válida: usa el formato AAAA-MM-DD.", value)
		}
		q.Before = &d
	}
	if q.Morning, err = c.Flags().GetBool("morning"); err != nil {
		return q, usageFlag(err)
	}
	if q.Afternoon, err = c.Flags().GetBool("afternoon"); err != nil {
		return q, usageFlag(err)
	}
	if limit, err := c.Flags().GetInt("limit"); err != nil {
		return q, usageFlag(err)
	} else if limit != 0 {
		return q, errs.New(errs.TypeUsage, "La opción --limit no la admite `cita proxima`: la respuesta es un único hueco.")
	}
	foreign := citaWriteFlagsForeign()
	foreign["date"] = "--date es de las horas libres"
	foreign["from"] = "--from es del recorrido de los días"
	if err := refuseForeignFlags(c, "proxima", foreign); err != nil {
		return q, err
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline {
		return q, errs.New(errs.TypeUsage, "La cita previa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return q, nil
}

// readLimit reads the common --limit of the row and refuses a negative
// value before any fetch (§5.2): a silently ignored limit answers a
// different question than the one asked.
func readLimit(c *cobra.Command) (int, error) {
	limit, err := c.Flags().GetInt("limit")
	if err != nil {
		return 0, usageFlag(err)
	}
	if limit < 0 {
		return 0, errs.New(errs.TypeUsage, "La opción --limit no admite números negativos: usa un número de resultados positivo, o cero para no limitar.")
	}
	return limit, nil
}

// refuseForeignFlags turns a flag of another way of the row, given to this
// one, into the usage error that names where it belongs (§5.2: the common
// flags are accepted everywhere, the row ones are not silently ignored).
//
// The flag's own type decides how it is read — a string flag only counts when
// it was given, a bool flag only when it was set — so adding a way of the row
// never needs a new case here: the map names the flags and where they live,
// and a flag the row does not register at all is a plain usage error instead
// of a silent read.
func refuseForeignFlags(c *cobra.Command, sub string, foreign map[string]string) error {
	for flag, why := range foreign {
		f := c.Flags().Lookup(flag)
		if f == nil {
			return errs.Newf(errs.TypeUsage, "La opción --%s no la admite `cita %s`: %s.", flag, sub, why)
		}
		given := false
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			given = len(sv.GetSlice()) > 0
		} else {
			switch f.Value.Type() {
			case "bool":
				value, err := c.Flags().GetBool(flag)
				if err != nil {
					return usageFlag(err)
				}
				given = value
			case "int":
				value, err := c.Flags().GetInt(flag)
				if err != nil {
					return usageFlag(err)
				}
				given = value != 0
			default:
				value, err := c.Flags().GetString(flag)
				if err != nil {
					return usageFlag(err)
				}
				given = value != ""
			}
		}
		if given {
			return errs.Newf(errs.TypeUsage, "La opción --%s no la admite `cita %s`: %s.", flag, sub, why)
		}
	}
	return nil
}

// parseServiceToken splits the SERVICE token `<área>-<cola>` into the real
// pair (idServicio, idCola). The token is our union: the source has no
// compound code (SPIKE-01 §4), so the error says so instead of leaving the
// person guessing the form.
func parseServiceToken(token string) (string, string, error) {
	upper := strings.ToUpper(strings.TrimSpace(token))
	area, queue, found := strings.Cut(upper, "-")
	area, queue = strings.TrimSpace(area), strings.TrimSpace(queue)
	if !found || area == "" || queue == "" {
		return "", "", errs.Newf(errs.TypeUsage,
			"El servicio %q no tiene la forma ÁREA-COLA (por ejemplo R-A, Sanciones de Tráfico). Es una unión de alicante-cli: la fuente no tiene ese código compuesto, la cita se identifica con el par (idServicio, idCola).", token)
	}
	return area, queue, nil
}

// gestionCount is the count phrase of the header with Spanish agreement: one
// gestión is «1 gestión», zero and more are «N gestiones».
func gestionCount(n int) string {
	if n == 1 {
		return "1 gestión"
	}
	return fmt.Sprintf("%d gestiones", n)
}

// orDash renders a text the source may omit: nothing is invented, a dash
// marks the absence (P-04).
func orDash(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

// siNo renders a flag for a person reading the terminal.
func siNo(b bool) string {
	if b {
		return "sí"
	}
	return "no"
}

// renderServicesText writes the readable output of §5.4/UX-04: a one-line
// header with the count, one block per gestión, and a footer with the source
// and the freshness.
func renderServicesText(w io.Writer, res app.ServicesResult) error {
	if _, err := fmt.Fprintf(w, "Gestiones con cita previa · %s\n\n", gestionCount(len(res.Services))); err != nil {
		return err
	}
	if len(res.Services) == 0 {
		if _, err := fmt.Fprintln(w, "Sin gestiones con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, s := range res.Services {
		if _, err := fmt.Fprintf(w, "%2d  %s-%s · %s (%s)\n", i+1, s.AreaID, s.QueueID, s.Name, s.Area); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Oficina: %s · Tel.: %s · Correo: %s\n", orDash(s.Office), orDash(s.Phone), orDash(s.Email)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Solo teléfono: %s · Motivo: %s · Horizonte: %s\n",
			siNo(s.PhoneOnly), siNo(s.NeedsReason), horizonPhrase(s.DaysAhead)); err != nil {
			return err
		}
		if s.Description != nil {
			for _, line := range strings.Split(*s.Description, "\n") {
				if _, err := fmt.Fprintf(w, "    %s\n", line); err != nil {
					return err
				}
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Fuente: %s · citaprevia.alicante.es · %s\n", res.Meta.Attribution, freshness(res.Meta))
	return err
}

// horizonPhrase phrases the booking horizon of a gestión, or a dash when the
// source gave none (P-04).
func horizonPhrase(days *int) string {
	if days == nil {
		return "-"
	}
	if *days == 1 {
		return "1 día"
	}
	return fmt.Sprintf("%d días", *days)
}

// renderSlotsText writes the readable answer of the day: header with the
// gestión, the day and the count, the times in order, the empty-day
// sentence, and a footer with the source and the freshness.
func renderSlotsText(w io.Writer, res app.SlotsResult) error {
	if _, err := fmt.Fprintf(w, "Horas libres de %s-%s el %s · %s\n\n",
		res.AreaID, res.QueueID, res.Date.String(), hourCount(len(res.Slots))); err != nil {
		return err
	}
	if len(res.Slots) == 0 {
		if _, err := fmt.Fprintln(w, "Sin horas libres ese día."); err != nil {
			return err
		}
	}
	for i, s := range res.Slots {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, s.Time); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · citaprevia.alicante.es · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// hourCount is the count phrase of the header with Spanish agreement: one
// hour is «1 hora», zero and more are «N horas».
func hourCount(n int) string {
	if n == 1 {
		return "1 hora"
	}
	return fmt.Sprintf("%d horas", n)
}

// marshalJSONEntity encodes one entity without HTML escaping, so names with
// «&» stay readable in the JSON contract.
func marshalJSONEntity(e model.Entity) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderServicesEnvelope writes the §6.1 response: one envelope with the
// normalized gestiones and the meta block.
func renderServicesEnvelope(w io.Writer, res app.ServicesResult) error {
	items := make([]json.RawMessage, 0, len(res.Services))
	for _, s := range res.Services {
		b, err := marshalJSONEntity(s)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderServicesJSONL writes one envelope per line (CORE-01): every line
// carries one gestión and the meta of the batch.
func renderServicesJSONL(w io.Writer, res app.ServicesResult) error {
	for _, s := range res.Services {
		b, err := marshalJSONEntity(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderSlotsEnvelope writes the §6.1 response of the day: one envelope with
// the slots and the meta block.
func renderSlotsEnvelope(w io.Writer, res app.SlotsResult) error {
	items := make([]json.RawMessage, 0, len(res.Slots))
	for _, s := range res.Slots {
		b, err := marshalJSONEntity(s)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderSlotsJSONL writes one envelope per line (CORE-01).
func renderSlotsJSONL(w io.Writer, res app.SlotsResult) error {
	for _, s := range res.Slots {
		b, err := marshalJSONEntity(s)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderDaysText writes the readable answer of `cita dias`: header with the
// gestión, the horizon and the start of the walk, one line per day with
// hueco, the empty-walk sentence, and a footer with the source and the
// freshness.
func renderDaysText(w io.Writer, res app.DaysResult) error {
	if _, err := fmt.Fprintf(w, "Días con hueco de %s-%s · %s\n\n",
		res.AreaID, res.QueueID, dayCount(len(res.Days))); err != nil {
		return err
	}
	for _, d := range res.Days {
		if _, err := fmt.Fprintf(w, "  %s  %s\n", d.Date.String(), freeCountPhrase(d.FreeCount)); err != nil {
			return err
		}
	}
	if len(res.Days) > 0 {
		if _, err := fmt.Fprintf(w, "\nDesde el %s · horizonte: %s\n", res.From.String(), horizonPhrase(res.Horizon)); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · citaprevia.alicante.es · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// renderNextText writes the readable answer of `cita proxima`: header with
// the gestión, the first hueco that fits, the no-match sentence, and a
// footer with the source and the freshness.
func renderNextText(w io.Writer, res app.NextResult) error {
	if _, err := fmt.Fprintf(w, "Primer hueco de %s-%s\n\n", res.AreaID, res.QueueID); err != nil {
		return err
	}
	if res.Slot == nil {
		if _, err := fmt.Fprintln(w, "Ningún hueco con los filtros indicados."); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(w, "  %s a las %s\n", res.Slot.Date.String(), res.Slot.Time); err != nil {
			return err
		}
	}
	footer := fmt.Sprintf("\nFuente: %s · citaprevia.alicante.es · %s", res.Meta.Attribution, freshness(res.Meta))
	if res.Meta.Notice != nil {
		footer += " · " + *res.Meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// dayCount is the count phrase of the header with Spanish agreement: one
// day is «1 día», zero and more are «N días».
func dayCount(n int) string {
	if n == 1 {
		return "1 día"
	}
	return fmt.Sprintf("%d días", n)
}

// freeCountPhrase phrases the free hours of one day with agreement.
func freeCountPhrase(n int) string {
	if n == 1 {
		return "1 hora libre"
	}
	return fmt.Sprintf("%d horas libres", n)
}

// renderDaysEnvelope writes the §6.1 response of the walk: one envelope with
// the days with hueco and the meta block.
func renderDaysEnvelope(w io.Writer, res app.DaysResult) error {
	items := make([]json.RawMessage, 0, len(res.Days))
	for _, d := range res.Days {
		b, err := marshalJSONEntity(d)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// writeEmptyJSONL writes the one line an empty walk still owes a --jsonl
// consumer: an envelope with an empty data array and the meta, so the
// notice that names the reason survives — output.JSONL writes nothing
// without data, and zero bytes would drop the reason (review CITA-02).
func writeEmptyJSONL(w io.Writer, meta output.Meta) error {
	line := output.Envelope{SchemaVersion: output.SchemaVersion, Data: []json.RawMessage{}, Meta: meta}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(line); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

// renderDaysJSONL writes one envelope per line (CORE-01). A walk that ends
// empty still writes one line — data: [] with the meta and its notice —
// instead of zero bytes, so a JSONL consumer learns why.
func renderDaysJSONL(w io.Writer, res app.DaysResult) error {
	if len(res.Days) == 0 {
		return writeEmptyJSONL(w, res.Meta)
	}
	for _, d := range res.Days {
		b, err := marshalJSONEntity(d)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderNextEnvelope writes the §6.1 response of `cita proxima`: the slot
// found, or an empty data array with the notice of an empty walk.
func renderNextEnvelope(w io.Writer, res app.NextResult) error {
	items := make([]json.RawMessage, 0, 1)
	if res.Slot != nil {
		b, err := marshalJSONEntity(*res.Slot)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderNextJSONL writes one envelope per line (CORE-01): a walk that ends
// empty still writes one line — data: [] with the meta and its notice —
// instead of zero bytes, so a JSONL consumer learns why; a match is one
// line with the slot.
func renderNextJSONL(w io.Writer, res app.NextResult) error {
	if res.Slot == nil {
		return writeEmptyJSONL(w, res.Meta)
	}
	b, err := marshalJSONEntity(*res.Slot)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// bookQuery reads the SERVICE token, the slot and the person of `cita
// reservar` into the use-case query. The flags of the other ways are refused
// with their home named, never ignored (§5.2).
func bookQuery(c *cobra.Command, rest []string) (app.BookQuery, error) {
	q := app.BookQuery{}
	if len(rest) != 1 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE [--confirm].")
	}
	area, queue, err := parseServiceToken(rest[0])
	if err != nil {
		return q, err
	}
	q.Area, q.Queue = area, queue
	dateValue, err := c.Flags().GetString("date")
	if err != nil {
		return q, usageFlag(err)
	}
	if dateValue == "" {
		return q, errs.New(errs.TypeUsage, "Indica el día del hueco: alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM.")
	}
	if q.Date, err = model.ParseDate(dateValue); err != nil {
		return q, errs.Newf(errs.TypeUsage, "La fecha --date %q no es válida: usa el formato AAAA-MM-DD.", dateValue)
	}
	timeValue, err := c.Flags().GetString("time")
	if err != nil {
		return q, usageFlag(err)
	}
	if q.Time, err = model.ParseClock(timeValue); err != nil {
		return q, errs.Newf(errs.TypeUsage, "La hora --time %q no es válida: usa el formato HH:MM.", timeValue)
	}
	if q.Profile, err = c.Flags().GetString("profile"); err != nil {
		return q, usageFlag(err)
	}
	if q.FromFile, err = c.Flags().GetString("from-file"); err != nil {
		return q, usageFlag(err)
	}
	if q.Type, err = c.Flags().GetString("document-type"); err != nil {
		return q, usageFlag(err)
	}
	if q.Confirm, err = c.Flags().GetBool("confirm"); err != nil {
		return q, usageFlag(err)
	}
	if err := refuseForeignFlags(c, "reservar", map[string]string{
		"area":      "--area es del listado de gestiones: el token SERVICIO ya nombra el área",
		"from":      "--from es del recorrido de los días",
		"before":    "--before es del primer hueco",
		"morning":   "--morning es del primer hueco",
		"afternoon": "--afternoon es del primer hueco",
		"code":      "--code es de la cita ya reservada (`cita ver` y `cita anular`)",
		"document":  "--document es de la cita ya reservada (`cita ver` y `cita anular`)",
	}); err != nil {
		return q, err
	}
	if err := refuseSingleAnswerFlags(c, "reservar"); err != nil {
		return q, err
	}
	if err := finishWriteFlags(c, &q.Offline); err != nil {
		return q, err
	}
	return q, nil
}

// showQuery reads --code and --document of `cita ver`.
func showQuery(c *cobra.Command, rest []string) (app.ShowQuery, error) {
	q := app.ShowQuery{}
	if len(rest) != 0 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita ver --code CODIGO --document DOCUMENTO: este comando no lleva argumentos.")
	}
	if err := readCitaIdentity(c, &q.Code, &q.Document, &q.Type); err != nil {
		return q, err
	}
	// --code, --document and --document-type belong to `cita ver` itself;
	// the rest of the row's flags are foreign here.
	foreign := citaWriteFlagsForeign()
	delete(foreign, "code")
	delete(foreign, "document")
	delete(foreign, "document-type")
	foreign["area"] = "--area es del listado de gestiones"
	foreign["date"] = "--date es de las horas libres y de la reserva"
	foreign["from"] = "--from es del recorrido de los días"
	foreign["before"] = "--before es del primer hueco"
	foreign["morning"] = "--morning es del primer hueco"
	foreign["afternoon"] = "--afternoon es del primer hueco"
	if err := refuseForeignFlags(c, "ver", foreign); err != nil {
		return q, err
	}
	if err := refuseSingleAnswerFlags(c, "ver"); err != nil {
		return q, err
	}
	if err := finishWriteFlags(c, &q.Offline); err != nil {
		return q, err
	}
	return q, nil
}

// cancelQuery reads --code, --document and --confirm of `cita anular`.
func cancelQuery(c *cobra.Command, rest []string) (app.CancelQuery, error) {
	q := app.CancelQuery{}
	if len(rest) != 0 {
		return q, errs.New(errs.TypeUsage, "Uso: alicante cita anular --code CODIGO --document DOCUMENTO [--confirm]: este comando no lleva argumentos.")
	}
	if err := readCitaIdentity(c, &q.Code, &q.Document, &q.Type); err != nil {
		return q, err
	}
	var err error
	if q.Confirm, err = c.Flags().GetBool("confirm"); err != nil {
		return q, usageFlag(err)
	}
	// --code, --document and --document-type belong to `cita anular` itself;
	// the rest of the row's flags are foreign here.
	foreign := citaWriteFlagsForeign()
	delete(foreign, "code")
	delete(foreign, "document")
	delete(foreign, "document-type")
	foreign["area"] = "--area es del listado de gestiones"
	foreign["date"] = "--date es de las horas libres y de la reserva"
	foreign["from"] = "--from es del recorrido de los días"
	foreign["before"] = "--before es del primer hueco"
	foreign["morning"] = "--morning es del primer hueco"
	foreign["afternoon"] = "--afternoon es del primer hueco"
	if err := refuseForeignFlags(c, "anular", foreign); err != nil {
		return q, err
	}
	if err := refuseSingleAnswerFlags(c, "anular"); err != nil {
		return q, err
	}
	if err := finishWriteFlags(c, &q.Offline); err != nil {
		return q, err
	}
	return q, nil
}

// readCitaIdentity reads the code, the document and the optional kind that
// name a booked cita.
func readCitaIdentity(c *cobra.Command, code, document, kind *string) error {
	var err error
	if *code, err = c.Flags().GetString("code"); err != nil {
		return usageFlag(err)
	}
	if *document, err = c.Flags().GetString("document"); err != nil {
		return usageFlag(err)
	}
	if *kind, err = c.Flags().GetString("document-type"); err != nil {
		return usageFlag(err)
	}
	return nil
}

// refuseSingleAnswerFlags refuses --refresh and --limit on the ways of the
// row whose answer is a single entity or that keep nothing in cache: the
// flags of §5.2 are applied or refused with the reason named, never read
// and dropped (review CITA-03, JD-B-006).
func refuseSingleAnswerFlags(c *cobra.Command, sub string) error {
	if refresh, err := c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	} else if refresh {
		return errs.New(errs.TypeUsage,
			"La opción --refresh no la admite `cita "+sub+"`: la cita previa no guarda nada de esta consulta en caché, no hay nada que refrescar.")
	}
	if limit, err := c.Flags().GetInt("limit"); err != nil {
		return usageFlag(err)
	} else if limit != 0 {
		return errs.New(errs.TypeUsage,
			"La opción --limit no la admite `cita "+sub+"`: la respuesta es una única cita.")
	}
	return nil
}

// finishWriteFlags reads the cache-policy flag the three ways of CITA-03
// honour (--offline, refused: nothing of this source is ever served from a
// persistent cache). --refresh is refused by refuseSingleAnswerFlags: it has
// nothing to refresh here.
func finishWriteFlags(c *cobra.Command, offline *bool) error {
	var err error
	if *offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	if *offline {
		return errs.New(errs.TypeUsage, "La cita previa no tiene caché persistente, así que --offline no puede servir nada: ejecuta la consulta sin --offline.")
	}
	return nil
}

// renderBookText writes the readable answer of `cita reservar`: the slot, the
// person with every personal datum masked, what was sent (or would be), and
// a footer that says in one sentence whether anything left the process (S2 of
// the task: a simulation shows exactly what it would send).
func renderBookText(w io.Writer, res app.BookResult) error {
	if _, err := fmt.Fprintf(w, "Reserva de %s-%s · %s a las %s\n\n", res.AreaID, res.QueueID, res.Date.String(), res.Time); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Persona: %s\n", app.ProfileSummary(res.Person)); err != nil {
		return err
	}
	if res.ProfileName != "" {
		if _, err := fmt.Fprintf(w, "Perfil: %s\n", res.ProfileName); err != nil {
			return err
		}
	}
	if res.Sent {
		if _, err := fmt.Fprintln(w, "\nEnviado: sí."); err != nil {
			return err
		}
		if res.Cita != nil {
			if err := writeCitaLines(w, *res.Cita); err != nil {
				return err
			}
		}
	} else {
		if _, err := fmt.Fprintln(w, "\nEnviado: no (simulación)."); err != nil {
			return err
		}
	}
	return writeRowFooter(w, res.Meta)
}

// renderCancelText writes the readable answer of `cita anular`.
func renderCancelText(w io.Writer, res app.CancelResult) error {
	if _, err := fmt.Fprintf(w, "Anulación de la cita %s · documento %s\n\n", res.Code, res.DocumentMasked); err != nil {
		return err
	}
	if res.Sent {
		if _, err := fmt.Fprintln(w, "Enviado: sí."); err != nil {
			return err
		}
		if res.Cita != nil {
			if err := writeCitaLines(w, *res.Cita); err != nil {
				return err
			}
		}
	} else {
		if _, err := fmt.Fprintln(w, "Enviado: no (simulación)."); err != nil {
			return err
		}
	}
	return writeRowFooter(w, res.Meta)
}

// renderShowText writes the readable answer of `cita ver`.
func renderShowText(w io.Writer, res app.ShowResult) error {
	if _, err := fmt.Fprintln(w, "Cita reservada"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	if err := writeCitaLines(w, res.Cita); err != nil {
		return err
	}
	return writeRowFooter(w, res.Meta)
}

// writeCitaLines writes the fields of a cita that the source actually gave:
// an absent field is a dash, never an invented value (P-04).
func writeCitaLines(w io.Writer, c model.Appointment) error {
	rows := []struct {
		label string
		value *string
	}{
		{"Código", c.Code},
		{"Gestión", pairOf(c.AreaID, c.QueueID)},
		{"Día", datePtr(c.Date)},
		{"Hora", clockPtr(c.Time)},
		{"Oficina", c.Office},
		{"Estado", c.Status},
		{"Documento", c.DocumentMasked},
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(w, "  %-10s %s\n", row.label+":", orDash(row.value)); err != nil {
			return err
		}
	}
	return nil
}

// pairOf joins the two halves of a gestión, or gives nil when the answer did
// not name them.
func pairOf(area, queue *string) *string {
	if area == nil || queue == nil {
		return nil
	}
	joined := *area + "-" + *queue
	return &joined
}

// datePtr renders an optional day.
func datePtr(d *model.Date) *string {
	if d == nil {
		return nil
	}
	value := d.String()
	return &value
}

// clockPtr renders an optional wall-clock time.
func clockPtr(c *model.Clock) *string {
	if c == nil {
		return nil
	}
	value := string(*c)
	return &value
}

// writeRowFooter writes the source, the freshness and the notice of a
// response, the tail every way of the row shares.
func writeRowFooter(w io.Writer, meta output.Meta) error {
	footer := fmt.Sprintf("\nFuente: %s · citaprevia.alicante.es · %s", meta.Attribution, freshness(meta))
	if meta.Notice != nil {
		footer += " · " + *meta.Notice
	}
	_, err := fmt.Fprintln(w, footer)
	return err
}

// renderBookEnvelope writes the §6.1 response of a booking: the cita when the
// source answered one, and the masked person and the sent flag in the meta
// notice, so a simulation and a real booking are distinguishable.
func renderBookEnvelope(w io.Writer, res app.BookResult) error {
	items := make([]json.RawMessage, 0, 1)
	if res.Cita != nil {
		b, err := marshalJSONEntity(*res.Cita)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderBookJSONL writes one envelope per line (CORE-01).
func renderBookJSONL(w io.Writer, res app.BookResult) error {
	if res.Cita == nil {
		return writeEmptyJSONL(w, res.Meta)
	}
	b, err := marshalJSONEntity(*res.Cita)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderShowEnvelope writes the §6.1 response of the consultation.
func renderShowEnvelope(w io.Writer, res app.ShowResult) error {
	b, err := marshalJSONEntity(res.Cita)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderShowJSONL writes one envelope per line (CORE-01).
func renderShowJSONL(w io.Writer, res app.ShowResult) error {
	b, err := marshalJSONEntity(res.Cita)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}

// renderCancelEnvelope writes the §6.1 response of the cancellation.
func renderCancelEnvelope(w io.Writer, res app.CancelResult) error {
	items := make([]json.RawMessage, 0, 1)
	if res.Cita != nil {
		b, err := marshalJSONEntity(*res.Cita)
		if err != nil {
			return err
		}
		items = append(items, b)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderCancelJSONL writes one envelope per line (CORE-01).
func renderCancelJSONL(w io.Writer, res app.CancelResult) error {
	if res.Cita == nil {
		return writeEmptyJSONL(w, res.Meta)
	}
	b, err := marshalJSONEntity(*res.Cita)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{b}, Meta: res.Meta})
}
