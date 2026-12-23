package cli

// This file holds the bodies of the sports rows of the deportes family
// (DEP-01, DEP-02, DEP-03, DEP-04 and DEP-09): the facilities and the
// account (`instalaciones`, `cuenta`, DEP-03):
// what the Concejalía de Deportes publishes in text about its facilities —
// address, horario, reservation — and the facts of the sign-up as a
// registered user, as a handoff to the gestiones platform. They read their
// flags, ask the use-case layer of internal/app (never the source
// packages, AGENTS §5.1) and render what it hands over.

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

// registerSportsFacilitiesBody attaches the real body of the
// `facilities` row.
func registerSportsFacilitiesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsFacilitiesLong
	fs := cmd.Flags()
	fs.String("kind", "", "filtra por el tipo publicado de la ficha (piscinas, polideportivos, pabellones...): sin acentos ni mayúsculas")
	fs.Bool("open-now", false, "no se calcula: la fuente no publica el estado de apertura en vivo, open_now sale null y la salida da el horario publicado con su enlace")
	cmd.RunE = b.runSportsFacilities
}

// registerSportsAccountBody attaches the real body of the `account` row.
func registerSportsAccountBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsAccountLong
	cmd.RunE = b.runSportsAccount
}

// sportsFacilitiesLong is the help text of the row: what it answers and
// how.
const sportsFacilitiesLong = `Las instalaciones deportivas municipales de Alicante.

  alicante sports facilities [--kind TIPO] [--open-now] [--json] [--jsonl]
  alicante deportes instalaciones          (atajo en español)

Sirve lo que la Guía de Instalaciones Deportivas del portal publica en
texto: las 27 fichas con su dirección, su horario tal como está escrito y,
cuando la ficha lo dice, cómo se reserva. Las piscinas no publican su
horario en la ficha: enlazan la noticia de horarios, y aquí sale el
calendario que esa noticia publica, línea a línea, con sus fechas de
entrada en vigor y sus estados («CERRADA al baño libre»).

  --kind      filtra por el tipo publicado de la ficha (piscinas,
              polideportivos, pabellones...), sin acentos ni mayúsculas
  --open-now  no se calcula: la fuente no publica el estado de apertura en
              vivo, así que open_now sale null y la salida da el horario
              publicado con su enlace; nunca se adivina

La primera consulta sin caché tarda unos minutos: se leen la guía, las 27
fichas y la noticia de horarios, y entre una petición y la siguiente se
espera el Crawl-delay de 10 s del portal (P-06).

La reserva es el paso siguiente de la persona: las fichas que lo dicen
envían la reserva a las oficinas de la Concejalía, no hay reserva en línea
de instalaciones, y la entrada en la plataforma de gestiones es tuya.`

// sportsAccountLong is the help text of the `account` row.
const sportsAccountLong = `Cómo darte de alta como persona usuaria de la Concejalía de Deportes.

  alicante sports account [--json] [--jsonl]
  alicante deportes cuenta          (atajo en español)

Sirve lo que la ficha del trámite publica: la plataforma de gestiones con
lo que permite, los diez puntos de tramitación donde el alta se hace en
persona, la documentación que hay que llevar y la regla para clubes y
entidades. El alta es presencial y la entrada en la plataforma la haces
tú: este programa no se identifica en nombre de nadie, no lee ni guarda
contraseñas ni credenciales, y el dominio de identificación nunca se
consulta desde aquí.`

// runSportsFacilities runs the facilities body: query flags in, use case
// out, render to stdout.
func (b *builder) runSportsFacilities(c *cobra.Command, _ []string) error {
	q, err := sportsFacilitiesQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.SportsFacilities(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsFacilitiesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsFacilitiesEnvelope(w, res)
	}
	return renderSportsFacilitiesText(w, res)
}

// runSportsAccount runs the account body.
func (b *builder) runSportsAccount(c *cobra.Command, _ []string) error {
	q, err := sportsAccountQuery(c)
	if err != nil {
		return err
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	a := newApp(b.version)
	res, err := a.SportsAccount(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsAccountJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsAccountEnvelope(w, res)
	}
	return renderSportsAccountText(w, res)
}

// sportsFacilitiesQuery reads the flags of the facilities command into the
// use-case query.
func sportsFacilitiesQuery(c *cobra.Command) (app.SportsFacilitiesQuery, error) {
	q := app.SportsFacilitiesQuery{}
	var err error
	if q.Kind, err = c.Flags().GetString("kind"); err != nil {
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
	if q.OpenNow, err = c.Flags().GetBool("open-now"); err != nil {
		return q, usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	return q, nil
}

// sportsAccountQuery reads the flags of the account command.
func sportsAccountQuery(c *cobra.Command) (app.SportsAccountQuery, error) {
	var q app.SportsAccountQuery
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return q, usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return q, usageFlag(err)
	}
	return q, nil
}

// sportsFacilitiesCount is the count phrase of the header with Spanish
// agreement: one instalación, zero and more are N instalaciones.
func sportsFacilitiesCount(n int) string {
	if n == 1 {
		return "1 instalación"
	}
	return fmt.Sprintf("%d instalaciones", n)
}

// renderSportsFacilitiesText writes the readable output of §5.4/UX-04: a
// one-line header with what it is and how many facilities the guide
// publishes, one block per facility with the address, the published
// horario, the structured hours when the ficha links the hours news and
// the reservation facts, the open-now notice when --open-now ran, and a
// footer with the attribution (P-05) and the freshness, followed by the
// notice.
func renderSportsFacilitiesText(w io.Writer, res app.SportsFacilitiesResult) error {
	if _, err := fmt.Fprintf(w, "Instalaciones deportivas · %s\n\n", sportsFacilitiesCount(len(res.Facilities))); err != nil {
		return err
	}
	if len(res.Facilities) == 0 {
		if _, err := fmt.Fprintln(w, "Sin instalaciones con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, f := range res.Facilities {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, oneLine(f.Name)); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Tipo: %s\n", oneLine(textOf(f.KindPath))); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "    Dirección: %s\n", oneLine(textOf(f.Address))); err != nil {
			return err
		}
		if err := renderSportsSchedule(w, f); err != nil {
			return err
		}
		if err := renderSportsReservation(w, f); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsSchedule writes the published horario of one facility: the
// lines the ficha writes and, when the ficha links the hours news, the
// structured entries the news publishes, with their effective dates and
// states, and the link to the news itself. When a facility publishes no
// schedule at all, the line says so instead of inventing one (P-04).
func renderSportsSchedule(w io.Writer, f app.SportsFacility) error {
	if len(f.Schedule) == 0 && f.ScheduleURL == nil && len(f.Hours) == 0 {
		if _, err := fmt.Fprintln(w, "    Horario: la ficha no publica horario"); err != nil {
			return err
		}
		return nil
	}
	for _, line := range f.Schedule {
		if _, err := fmt.Fprintf(w, "    Horario: %s\n", oneLine(line)); err != nil {
			return err
		}
	}
	if len(f.Hours) > 0 {
		for _, e := range f.Hours {
			line := oneLine(e.Raw)
			if e.EffectiveDate != nil {
				line += " (desde el " + *e.EffectiveDate + ")"
			}
			if e.Space != nil {
				line += " — " + oneLine(*e.Space)
			}
			if _, err := fmt.Fprintf(w, "    Horario: %s\n", line); err != nil {
				return err
			}
		}
	}
	if f.ScheduleURL != nil {
		if _, err := fmt.Fprintf(w, "    Horario publicado en: %s\n", *f.ScheduleURL); err != nil {
			return err
		}
	}
	return nil
}

// renderSportsReservation writes the reservation facts one facility
// publishes: the sentence of the ficha when it says how to reserve, and
// the online answer when the ficha gives one. A ficha that says nothing
// about reservations prints nothing: the null is for the JSON contract.
func renderSportsReservation(w io.Writer, f app.SportsFacility) error {
	if f.ReservableOnline == nil && f.ReservationText == nil {
		return nil
	}
	answer := "La ficha no dice si se reserva en línea"
	switch {
	case f.ReservableOnline != nil && *f.ReservableOnline:
		answer = "La ficha habla de reserva en línea"
	case f.ReservableOnline != nil:
		answer = "La ficha no ofrece reserva en línea: la reserva va por las oficinas"
	}
	if _, err := fmt.Fprintf(w, "    Reserva: %s\n", answer); err != nil {
		return err
	}
	if f.ReservationText != nil {
		if _, err := fmt.Fprintf(w, "    Reserva: %s\n", oneLine(*f.ReservationText)); err != nil {
			return err
		}
	}
	return nil
}

// textOf is the readable text of an optional field: a nil stays empty, so
// the readable output never prints «null» or «<nil>» where the source
// publishes nothing (the JSON contract answers the null, §6.1).
func textOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// marshalSportsItem encodes one item without HTML escaping, so names and
// URLs with «&» stay readable in the JSON contract.
func marshalSportsItem(item any) (json.RawMessage, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(item); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// renderSportsFacilitiesEnvelope writes the §6.1 response: one envelope
// with the normalized facilities and the meta block.
func renderSportsFacilitiesEnvelope(w io.Writer, res app.SportsFacilitiesResult) error {
	items := make([]json.RawMessage, 0, len(res.Facilities))
	for _, f := range res.Facilities {
		raw, err := marshalSportsItem(f)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderSportsFacilitiesJSONL writes one envelope per line (CORE-01).
func renderSportsFacilitiesJSONL(w io.Writer, res app.SportsFacilitiesResult) error {
	for _, f := range res.Facilities {
		raw, err := marshalSportsItem(f)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// renderSportsAccountText writes the readable output of the account row:
// the platform handoff, the exclusion of entities, the ten in-person
// points, the documentation and the clubs rule, followed by the footer.
func renderSportsAccountText(w io.Writer, res app.SportsAccountResult) error {
	acc := res.Account
	if _, err := fmt.Fprint(w, "Alta como persona usuaria de la Concejalía de Deportes\n\n"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Plataforma de gestiones (la entrada es tuya): %s\n", acc.PlatformURL); err != nil {
		return err
	}
	if len(acc.Allows) > 0 {
		if _, err := fmt.Fprintln(w, "\nLa plataforma permite:"); err != nil {
			return err
		}
		for _, a := range acc.Allows {
			if _, err := fmt.Fprintf(w, "  %s\n", oneLine(a)); err != nil {
				return err
			}
		}
	}
	if acc.EntitiesExcluded != nil {
		if _, err := fmt.Fprintf(w, "\n%s\n", oneLine(*acc.EntitiesExcluded)); err != nil {
			return err
		}
	}
	if len(acc.Points) > 0 {
		if _, err := fmt.Fprintf(w, "\nPuntos de tramitación (el alta se hace en persona): %d\n", len(acc.Points)); err != nil {
			return err
		}
		for _, p := range acc.Points {
			if _, err := fmt.Fprintf(w, "  %s\n", oneLine(p)); err != nil {
				return err
			}
		}
	}
	if len(acc.Documentation) > 0 {
		if _, err := fmt.Fprintln(w, "\nDocumentación a presentar:"); err != nil {
			return err
		}
		for _, d := range acc.Documentation {
			if _, err := fmt.Fprintf(w, "  %s\n", oneLine(d)); err != nil {
				return err
			}
		}
	}
	if acc.ClubsNote != nil {
		if _, err := fmt.Fprintf(w, "\nClubes y entidades: %s\n", oneLine(*acc.ClubsNote)); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsAccountEnvelope writes the §6.1 response: one envelope with
// the account item and the meta block.
func renderSportsAccountEnvelope(w io.Writer, res app.SportsAccountResult) error {
	raw, err := marshalSportsItem(res.Account)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsAccountJSONL writes the one-envelope-per-line contract
// (CORE-01).
func renderSportsAccountJSONL(w io.Writer, res app.SportsAccountResult) error {
	raw, err := marshalSportsItem(res.Account)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// registerSportsTrackBody attaches the real body of the `track` row
// (DEP-09, aliases `pista` and `atletismo`).
func registerSportsTrackBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsTrackLong
	cmd.Args = cobra.MaximumNArgs(1)
	cmd.RunE = b.runSportsTrack
}

// sportsTrackLong is the help text of the track row: what it answers, its
// five sections and what it never invents.
const sportsTrackLong = `La pista de atletismo del Estadio Joaquín Villar.

  alicante sports track [status|hours|rules|tickets|closures] [--json] [--jsonl]
  alicante pista [seccion]     atajo en español
  alicante atletismo [seccion] atajo en español

Sirve lo que publica la ficha del estadio y el protocolo de uso que la
ficha enlaza: el horario con su periodo, el aviso de reajuste, quién puede
entrar y cómo, los precios y bonificaciones citados del protocolo, y las
normas de pista y gimnasio.

  status    si está abierta ahora: la fuente no publica el estado en vivo,
            así que open_now sale null y la salida da el horario publicado
            con su periodo y su enlace; nunca se adivina
  hours     el horario de la ficha con su periodo (general, 1-oct → 15-jun)
            y el aviso vigente; no hay horario de verano publicado
  rules     el protocolo de uso vigente: usos, personas usuarias, acceso,
            los diez puntos de tramitación presenciales y las normas
  tickets   la tarifa del protocolo: entrada, abonos y su caducidad, y las
            bonificaciones tal cual se publican, sin concluir elegibilidad
  closures  los cierres que la fuente publica: hoy ninguno, y se dice

La entrada y los abonos se compran en la plataforma o en las oficinas: la
persona usuaria es quien se identifica, este programa no se identifica en
nombre de nadie. Primera consulta sin caché: unos segundos de espera entre
peticiones (Crawl-delay de 10 s, P-06).`

// runSportsTrack runs the track body: the section argument (status when
// absent) and the cache flags in, the use case out, render to stdout.
func (b *builder) runSportsTrack(c *cobra.Command, args []string) error {
	mode := "status"
	if len(args) == 1 {
		mode = args[0]
	}
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsTrackQuery{Mode: mode}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.SportsTrack(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsTrackJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsTrackEnvelope(w, res)
	}
	return renderSportsTrackText(w, res)
}

// renderSportsTrackText writes the readable output of the track row: a
// header with the facility, its address and period, the block of the
// section asked, and the footer with attribution, freshness and notice.
func renderSportsTrackText(w io.Writer, res app.SportsTrackResult) error {
	it := res.Track
	if _, err := fmt.Fprintf(w, "%s · %s\n", oneLine(it.Name), it.View); err != nil {
		return err
	}
	if it.Address != nil {
		if _, err := fmt.Fprintf(w, "Dirección: %s\n", oneLine(*it.Address)); err != nil {
			return err
		}
	}
	if it.Period != nil {
		if _, err := fmt.Fprintf(w, "Periodo del horario: %s (%s → %s)\n", it.Period.Kind, it.Period.From, it.Period.To); err != nil {
			return err
		}
	}
	switch it.View {
	case "status", "hours":
		if len(it.Schedule) > 0 {
			if _, err := fmt.Fprintln(w, "\nHorario publicado:"); err != nil {
				return err
			}
			for _, line := range it.Schedule {
				if _, err := fmt.Fprintf(w, "  %s\n", oneLine(line)); err != nil {
					return err
				}
			}
		}
		if it.Notice != nil {
			if _, err := fmt.Fprintln(w, "\nAviso de la fuente:"); err != nil {
				return err
			}
			if it.Notice.Date != nil {
				if _, err := fmt.Fprintf(w, "  (a partir del %s)\n", *it.Notice.Date); err != nil {
					return err
				}
			}
			for _, line := range it.Notice.Lines {
				if _, err := fmt.Fprintf(w, "  %s\n", oneLine(line)); err != nil {
					return err
				}
			}
		}
		if it.ProtocolURL != nil {
			if _, err := fmt.Fprintf(w, "\nProtocolo de uso: %s\n", *it.ProtocolURL); err != nil {
				return err
			}
		}
	case "rules":
		renderSportsTrackSection(w, "Usos", it.Uses)
		renderSportsTrackSection(w, "Personas usuarias", it.Users)
		renderSportsTrackSection(w, "Acceso", it.Access)
		renderSportsTrackSection(w, "Puntos de tramitación (el alta es presencial)", it.SignupPoints)
		renderSportsTrackSection(w, "Normas de la pista", it.TrackRules)
		renderSportsTrackSection(w, "Gimnasio: personas usuarias", it.GymUsers)
		renderSportsTrackSection(w, "Gimnasio: normas", it.GymRules)
		renderSportsTrackSection(w, "Gimnasio: notas", it.GymNotes)
	case "tickets":
		if tk := it.Tickets; tk != nil {
			if tk.Entry != nil {
				if _, err := fmt.Fprintf(w, "\nEntrada de un uso: %.2f €\n", *tk.Entry); err != nil {
					return err
				}
			}
			if len(tk.Abonos) > 0 {
				if _, err := fmt.Fprintln(w, "\nAbonos:"); err != nil {
					return err
				}
				for _, ab := range tk.Abonos {
					if _, err := fmt.Fprintf(w, "  %d usos: %.2f €\n", ab.Uses, ab.Price); err != nil {
						return err
					}
				}
				if tk.ExpiryMonths != nil {
					if _, err := fmt.Fprintf(w, "  Caducidad: %d meses\n", *tk.ExpiryMonths); err != nil {
						return err
					}
				}
			}
			for _, b := range tk.Bonuses {
				if _, err := fmt.Fprintf(w, "\nBonificación del %d %%: %s\n", b.Percent, oneLine(b.Who)); err != nil {
					return err
				}
				for _, c := range b.Conditions {
					if _, err := fmt.Fprintf(w, "  %s\n", oneLine(c)); err != nil {
						return err
					}
				}
			}
			if tk.EntitiesNote != nil {
				if _, err := fmt.Fprintf(w, "\n%s\n", oneLine(*tk.EntitiesNote)); err != nil {
					return err
				}
			}
		}
		if it.SignupURL != nil {
			if _, err := fmt.Fprintf(w, "\nAlta de persona usuaria: %s\n", *it.SignupURL); err != nil {
				return err
			}
		}
		if it.PurchaseURL != nil {
			if _, err := fmt.Fprintf(w, "Compra de entradas y abonos (la entrada es tuya): %s\n", *it.PurchaseURL); err != nil {
				return err
			}
		}
	case "closures":
		if len(it.Closures) == 0 {
			if _, err := fmt.Fprintln(w, "\nLa fuente no publica cierres de la pista."); err != nil {
				return err
			}
		}
		for _, c := range it.Closures {
			if _, err := fmt.Fprintf(w, "  Cierre: %s\n", oneLine(c)); err != nil {
				return err
			}
		}
	}
	if it.ProtocolDate != nil {
		if _, err := fmt.Fprintf(w, "\nProtocolo de uso vigente a partir del %s\n", *it.ProtocolDate); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Fuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsTrackSection writes one titled block of the rules section
// when the protocol publishes it.
func renderSportsTrackSection(w io.Writer, title string, lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w, "\n%s:\n", title); err != nil {
		return err
	}
	for _, line := range lines {
		if _, err := fmt.Fprintf(w, "  %s\n", oneLine(line)); err != nil {
			return err
		}
	}
	return nil
}

// renderSportsTrackEnvelope writes the §6.1 response: one envelope with
// the track item and the meta block.
func renderSportsTrackEnvelope(w io.Writer, res app.SportsTrackResult) error {
	raw, err := marshalSportsItem(res.Track)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsTrackJSONL writes the one-envelope-per-line contract
// (CORE-01).
func renderSportsTrackJSONL(w io.Writer, res app.SportsTrackResult) error {
	raw, err := marshalSportsItem(res.Track)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// registerSportsCalendarBody attaches the real body of the `calendar` row
// (DEP-01, alias `calendario`).
func registerSportsCalendarBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsCalendarLong
	fs := cmd.Flags()
	fs.String("season", "", "la temporada que se pide, como 2026-2027: casa con la que nombra la página y con los años de las fechas")
	fs.String("for", "", "para quién: personas, menores o entidades (sale de lo que dice el título o la etiqueta de la fuente)")
	cmd.RunE = b.runSportsCalendar
}

// sportsCalendarLong is the help text of the calendar row.
const sportsCalendarLong = `El calendario de la temporada deportiva municipal.

  alicante sports calendar [--season 2026-2027] [--for personas|menores|entidades] [--json] [--jsonl]
  alicante deportes calendario [--season ...] [--for ...]     (atajo en español)

Una línea de tiempo con las fechas que la Concejalía de Deportes publica en
texto, cada una con su fuente y su enlace: las ventanas de la página de
actividades (preinscripción online, sorteo, pago, vacantes por público) y el
plazo de cada trámite del listado de la Concejalía (Deporte Escolar, reservas
de temporada de entidades, campus, subvenciones...).

  --season    filtra por la temporada que nombra la página (2026-2027) o por
              los años de las fechas; lo que no se puede situar no sale
  --for       personas, menores o entidades; la audiencia sale de lo que dice
              el título o la etiqueta de la fuente, y lo que no la nombra sale
              para todo el mundo

El año que una ventana no escribe se toma de la temporada que la página nombra;
si no la nombra, la fecha queda sin año y así se dice. Este programa no
preinscribe, matricula ni reserva nada: da las fechas y la página donde se
hace. Primera consulta sin caché: dos páginas con el Crawl-delay de 10 s
entre petición y petición (P-06).`

// runSportsCalendar runs the calendar body: the filters in, the use case
// out, render to stdout.
func (b *builder) runSportsCalendar(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsCalendarQuery{}
	var err error
	if q.Season, err = c.Flags().GetString("season"); err != nil {
		return usageFlag(err)
	}
	if q.For, err = c.Flags().GetString("for"); err != nil {
		return usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.SportsCalendar(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsCalendarJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsCalendarEnvelope(w, res)
	}
	return renderSportsCalendarText(w, res)
}

// renderSportsCalendarText writes the timeline: one line per window with
// its date range, its audience, its title and its literal source text.
func renderSportsCalendarText(w io.Writer, res app.SportsCalendarResult) error {
	if _, err := fmt.Fprintf(w, "Calendario de la temporada · %d ventanas\n\n", len(res.Entries)); err != nil {
		return err
	}
	if len(res.Entries) == 0 {
		if _, err := fmt.Fprintln(w, "Sin fechas con los filtros indicados."); err != nil {
			return err
		}
	}
	for _, e := range res.Entries {
		if _, err := fmt.Fprintf(w, "%s  %s\n", calendarSpanText(e), oneLine(e.Title)); err != nil {
			return err
		}
		who := strings.Join(e.For, ", ")
		if who == "" {
			who = "todos"
		}
		if _, err := fmt.Fprintf(w, "        %s · %s\n", e.Kind, who); err != nil {
			return err
		}
		if e.Text != "" {
			if _, err := fmt.Fprintf(w, "        %s\n", oneLine(e.Text)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "        %s\n", e.URL); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// calendarSpanText is the date column of one entry: both dates, the one
// the source names, or the words that say it names none.
func calendarSpanText(e app.SportsCalendarEntry) string {
	switch {
	case e.From != nil && e.To != nil && *e.From != *e.To:
		return *e.From + " → " + *e.To
	case e.From != nil:
		return *e.From + "        "
	case e.To != nil:
		return "hasta " + *e.To
	default:
		return "sin fecha   "
	}
}

// renderSportsCalendarEnvelope writes the §6.1 response: one envelope with
// the timeline and the meta block.
func renderSportsCalendarEnvelope(w io.Writer, res app.SportsCalendarResult) error {
	items := make([]json.RawMessage, 0, len(res.Entries))
	for _, e := range res.Entries {
		raw, err := marshalSportsItem(e)
		if err != nil {
			return err
		}
		items = append(items, raw)
	}
	return output.JSON(w, output.Envelope{Data: items, Meta: res.Meta})
}

// renderSportsCalendarJSONL writes one envelope per line (CORE-01).
func renderSportsCalendarJSONL(w io.Writer, res app.SportsCalendarResult) error {
	for _, e := range res.Entries {
		raw, err := marshalSportsItem(e)
		if err != nil {
			return err
		}
		if err := output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta}); err != nil {
			return err
		}
	}
	return nil
}

// registerSportsCoursesBody attaches the real body of the `courses` row
// (DEP-02, alias `cursos`).
func registerSportsCoursesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsCoursesLong
	fs := cmd.Flags()
	fs.Int("age", 0, "la edad en años de la persona a la que buscas actividad; cero no filtra")
	fs.String("family", "", "la familia publicada: acuaticas o fisicas")
	fs.String("level", "", "texto sobre el nivel publicado y el título (preescolar, infantil, cadete...)")
	fs.String("facility", "", "aceptado: la fuente no atribuye instalación a cada actividad y la respuesta lo dice")
	cmd.RunE = b.runSportsCourses
}

// registerSportsSwimBody attaches the real body of the `swim` row (DEP-02,
// alias `natacion`): the same catalogue with the aquatic family fixed.
func registerSportsSwimBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsSwimLong
	cmd.Flags().Int("age", 0, "la edad en años de la persona a la que buscas actividad; cero no filtra")
	cmd.RunE = b.runSportsSwim
}

// sportsCoursesLong is the help text of the courses row.
const sportsCoursesLong = `El catálogo de actividades y cursos de la temporada.

  alicante sports courses [--age N] [--family acuaticas|fisicas] [--level TEXTO] [--facility TEXTO] [--json] [--jsonl]
  alicante deportes cursos ...      (atajo en español)

Sirve lo que publican los PDF que enlaza la página de actividades deportivas
municipales: la descripción de cada actividad (acuáticas y físicas) con el
tramo de edad que el propio texto escribe, y el calendario de precios de
gradas (precio sin bonificar por bloque de días y número de sesiones).

  --age      la edad en años: --age 4 devuelve lo que puede hacer un niño de
             cuatro años según los tramos publicados (sin tramo, no sale)
  --family   acuaticas o fisicas
  --level    texto sobre el nivel publicado y el título
  --facility aceptado: la fuente no atribuye instalación a cada actividad y
             la respuesta lo dice con el enlace a la página

Los precios y bonificaciones se citan de la fuente: las bonificaciones solo
se aplican a las personas empadronadas. Los precios salen de los calendarios
que enlaza la página, uno por cuatrimestre. La consulta lee la página y sus
PDF con el Crawl-delay de 10 s entre petición y petición (P-06): tarda unos
40 segundos.`

// sportsSwimLong is the help text of the swim row.
const sportsSwimLong = `La natación y las actividades acuáticas municipales de la temporada.

  alicante sports swim [--age N] [--json] [--jsonl]
  alicante deportes natacion [--age N]     (atajo en español)

Es el mismo catálogo que sports courses con la familia acuática fijada: la
natación por niveles (preescolar, infantil, cadete, juvenil, adultos,
mayores), el aquagym, la natación para embarazadas y la actividad acuática
adaptada, con su tramo de edad publicado y el precio del calendario.`

// runSportsCourses runs the courses body.
func (b *builder) runSportsCourses(c *cobra.Command, _ []string) error {
	return b.runSportsCatalogue(c, false)
}

// runSportsSwim runs the swim body: the aquatic family fixed.
func (b *builder) runSportsSwim(c *cobra.Command, _ []string) error {
	return b.runSportsCatalogue(c, true)
}

// runSportsCatalogue is the shared body of both rows.
func (b *builder) runSportsCatalogue(c *cobra.Command, aquatic bool) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsCoursesQuery{}
	var err error
	if q.Age, err = c.Flags().GetInt("age"); err != nil {
		return usageFlag(err)
	}
	if !aquatic {
		if q.Family, err = c.Flags().GetString("family"); err != nil {
			return usageFlag(err)
		}
		if q.Level, err = c.Flags().GetString("level"); err != nil {
			return usageFlag(err)
		}
		if q.Facility, err = c.Flags().GetString("facility"); err != nil {
			return usageFlag(err)
		}
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	var res app.SportsCoursesResult
	if aquatic {
		res, err = a.SportsSwim(context.Background(), q)
	} else {
		res, err = a.SportsCourses(context.Background(), q)
	}
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsCoursesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsCoursesEnvelope(w, res)
	}
	return renderSportsCoursesText(w, res)
}

// renderSportsCoursesText writes the readable catalogue: the activities
// with their age phrase and description, the price table, and the footer.
func renderSportsCoursesText(w io.Writer, res app.SportsCoursesResult) error {
	cat := res.Catalog
	header := "Actividades deportivas municipales"
	if cat.Season != nil {
		header += " · temporada " + *cat.Season
	}
	count := fmt.Sprintf("%d actividades", len(cat.Courses))
	if len(cat.Courses) == 1 {
		count = "1 actividad"
	}
	if _, err := fmt.Fprintf(w, "%s · %s\n\n", header, count); err != nil {
		return err
	}
	if len(cat.Courses) == 0 {
		if _, err := fmt.Fprintln(w, "Sin actividades con los filtros indicados."); err != nil {
			return err
		}
	}
	for i, e := range cat.Courses {
		if _, err := fmt.Fprintf(w, "%2d  %s\n", i+1, oneLine(e.Title)); err != nil {
			return err
		}
		line := "    " + e.Family
		if e.Level != nil {
			line += " · nivel " + *e.Level
		}
		if e.AgesText != nil {
			line += " · " + oneLine(*e.AgesText)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
		if e.Description != "" {
			if _, err := fmt.Fprintf(w, "    %s\n", oneLine(e.Description)); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "    %s\n", e.SourceURL); err != nil {
			return err
		}
	}
	if len(cat.Prices) > 0 {
		for i, p := range cat.Prices {
			if i == 0 || p.SourceURL != cat.Prices[i-1].SourceURL {
				from := "calendario de gradas"
				if p.Period != "" {
					from += ", " + p.Period
				}
				if _, err := fmt.Fprintf(w, "\nPrecios sin bonificar (%s):\n", from); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(w, "  %s · %s · %d sesiones: %.2f €\n", p.Kind, oneLine(p.Days), p.Sessions, p.PriceEur); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsCoursesEnvelope writes the §6.1 response: one envelope with
// the catalogue item and the meta block.
func renderSportsCoursesEnvelope(w io.Writer, res app.SportsCoursesResult) error {
	raw, err := marshalSportsItem(res.Catalog)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsCoursesJSONL writes the one-envelope-per-line contract.
func renderSportsCoursesJSONL(w io.Writer, res app.SportsCoursesResult) error {
	raw, err := marshalSportsItem(res.Catalog)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// registerSportsPricesBody attaches the real body of the `prices` row
// (DEP-04, alias `precios`).
func registerSportsPricesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsPricesLong
	fs := cmd.Flags()
	fs.String("activity", "", "texto sobre el título del bloque de tarifa y su texto (piscina, pádel, pista, tenis…)")
	fs.Bool("resident", false, "solo las bonificaciones que exigen empadronamiento en Alicante")
	cmd.RunE = b.runSportsPrices
}

// registerSportsRefundBody attaches the real body of the `refund` row
// (DEP-04, alias `devoluciones`).
func registerSportsRefundBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsRefundLong
	cmd.RunE = b.runSportsRefund
}

// sportsPricesLong is the help text of the prices row.
const sportsPricesLong = `El precio público de las instalaciones deportivas, de la ordenanza.

  alicante sports prices [--activity TEXTO] [--resident] [--json] [--jsonl]
  alicante deportes precios ...      (atajo en español)

Sirve lo que la ordenanza reguladora del precio público publica, artículo por
artículo y sin resumir: las bonificaciones (con su porcentaje y si exigen
estar empadronado en Alicante) y los bloques de la tabla de tarifas (piscinas,
pistas polideportivas, tenis y pádel, campos, etc.), con su enlace y su fecha.

  --activity  texto sobre el título del bloque y su texto
  --resident  solo las bonificaciones que exigen empadronamiento en Alicante

Las bonificaciones de la ordenanza exigen estar empadronado en la ciudad de
Alicante, como el propio texto dice.
La salida cita la ordenanza con su referencia de BOP: no concluye elegibilidad
ni tramita nada. Primera consulta sin caché: un PDF con el Crawl-delay de 10 s
(P-06).`

// sportsRefundLong is the help text of the refund row.
const sportsRefundLong = `Las reglas de baja, devolución de precios públicos y anulación de reservas.

  alicante sports refund [--json] [--jsonl]
  alicante deportes devoluciones     (atajo en español)

Cita, artículo por artículo, las reglas del reglamento de uso de las
instalaciones deportivas municipales y de la ordenanza del precio público que
hablan de devolución, anulación o baja, con su texto literal y su enlace, y da
el trámite de devolución de la sede como handoff: lo presenta la persona.

Primera consulta sin caché: dos PDF con el Crawl-delay de 10 s entre
petición y petición (P-06).`

// runSportsPrices runs the prices body.
func (b *builder) runSportsPrices(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsPricesQuery{}
	var err error
	if q.Activity, err = c.Flags().GetString("activity"); err != nil {
		return usageFlag(err)
	}
	if q.Resident, err = c.Flags().GetBool("resident"); err != nil {
		return usageFlag(err)
	}
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.SportsPrices(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsPricesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsPricesEnvelope(w, res)
	}
	return renderSportsPricesText(w, res)
}

// runSportsRefund runs the refund body.
func (b *builder) runSportsRefund(c *cobra.Command, _ []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsRefundQuery{}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.SportsRefund(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsRefundJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsRefundEnvelope(w, res)
	}
	return renderSportsRefundText(w, res)
}

// renderSportsPricesText writes the ordinance cited block by block.
func renderSportsPricesText(w io.Writer, res app.SportsPricesResult) error {
	it := res.Item
	if _, err := fmt.Fprintf(w, "%s\n", oneLine(it.Norm.Title)); err != nil {
		return err
	}
	if it.Norm.Published != nil {
		if _, err := fmt.Fprintf(w, "Referencia: %s\n", *it.Norm.Published); err != nil {
			return err
		}
	}
	if it.Norm.Approved != nil {
		if _, err := fmt.Fprintf(w, "Aprobación: %s\n", *it.Norm.Approved); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "%s\n", it.Norm.PageURL); err != nil {
		return err
	}
	if len(it.Bonifications) > 0 {
		if _, err := fmt.Fprintln(w, "\nBonificaciones:"); err != nil {
			return err
		}
		for _, b := range it.Bonifications {
			pct := ""
			if b.Percent != nil {
				pct = fmt.Sprintf("%d %% · ", *b.Percent)
			}
			tag := ""
			if b.RequiresTown {
				tag = " (exige empadronamiento)"
			}
			if _, err := fmt.Fprintf(w, "  %s%s%s\n", pct, oneLine(b.Text), tag); err != nil {
				return err
			}
		}
	}
	if len(it.Tariff) > 0 {
		if _, err := fmt.Fprintln(w, "\nTarifas:"); err != nil {
			return err
		}
		for _, b := range it.Tariff {
			if _, err := fmt.Fprintf(w, "  %s\n    %s\n", oneLine(b.Heading), oneLine(b.Text)); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsRefundText writes the refund rules with their citation.
func renderSportsRefundText(w io.Writer, res app.SportsRefundResult) error {
	it := res.Item
	if _, err := fmt.Fprintln(w, "Devoluciones, bajas y anulación de reservas"); err != nil {
		return err
	}
	if it.Reglamento.Title != "" {
		if _, err := fmt.Fprintf(w, "Reglamento: %s (%s)\n", oneLine(it.Reglamento.Title), textOf(it.Reglamento.Published)); err != nil {
			return err
		}
	}
	if it.Ordenanza.Title != "" {
		if _, err := fmt.Fprintf(w, "Ordenanza: %s (%s)\n", oneLine(it.Ordenanza.Title), textOf(it.Ordenanza.Published)); err != nil {
			return err
		}
	}
	for _, r := range it.Rules {
		if _, err := fmt.Fprintf(w, "\n%s · artículo %s\n  %s\n  %s\n", r.Document, r.Article, oneLine(r.Text), r.URL); err != nil {
			return err
		}
	}
	if it.Tramite != "" {
		if _, err := fmt.Fprintf(w, "\nTrámite de devolución (handoff, lo presenta la persona): %s\n", it.Tramite); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// renderSportsPricesEnvelope writes the §6.1 response of `sports prices`.
func renderSportsPricesEnvelope(w io.Writer, res app.SportsPricesResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsPricesJSONL writes the one-envelope-per-line contract.
func renderSportsPricesJSONL(w io.Writer, res app.SportsPricesResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsRefundEnvelope writes the §6.1 response of `sports refund`.
func renderSportsRefundEnvelope(w io.Writer, res app.SportsRefundResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsRefundJSONL writes the one-envelope-per-line contract.
func renderSportsRefundJSONL(w io.Writer, res app.SportsRefundResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// registerSportsEntitiesBody attaches the real body of the `entities` row
// (DEP-06, alias `entidades`).
func registerSportsEntitiesBody(b *builder, _ cmdSpec, cmd *cobra.Command) {
	delete(cmd.Annotations, annotationNotImplemented)
	cmd.Long = sportsEntitiesLong
	cmd.Args = cobra.MaximumNArgs(1)
	cmd.RunE = b.runSportsEntities
}

// sportsEntitiesLong is the help text of the entities row.
const sportsEntitiesLong = `La parte burocrática de clubes, centros y asociaciones deportivas.

  alicante sports entities [reservations|events|campus|grants] [--json] [--jsonl]
  alicante deportes entidades [seccion]     (atajo en español)

Una tabla de lo que la Concejalía de Deportes publica: las reservas de
temporada (con las bases 2026/2027 y su índice de secciones), la organización
de eventos, los campus y las subvenciones (las nueve líneas del hub de
subvenciones), cada cosa con su plazo, sus fechas y el enlace al trámite.

  reservations  reservas de temporada de las entidades (instalaciones,
                piscinas, pistas de la playa, campus)
  events        organización y celebración de eventos deportivos
  campus        campus deportivos en instalaciones municipales
  grants        subvenciones y ayudas (Élite, Alto Nivel, Federado, Escuelas,
                Deportes Náuticos, Turismo Deportivo, Transporte, Cheste…)

Sin sección salen las cuatro. Lo que la fuente no publica (estado de una
solicitud, adjudicaciones, resoluciones) se dice en el aviso y no se inventa.
La presentación de cada trámite la hace la entidad en la sede: handoff, este
programa no presenta nada en nombre de nadie. Primera consulta sin caché:
tres recursos con el Crawl-delay de 10 s (P-06).`

// runSportsEntities runs the entities body.
func (b *builder) runSportsEntities(c *cobra.Command, args []string) error {
	if jsonRequested(c.Root()) && jsonlRequested(c.Root()) {
		return errs.New(errs.TypeUsage, "Las opciones --json y --jsonl son excluyentes: elige una de las dos.")
	}
	q := app.SportsEntitiesQuery{}
	if len(args) == 1 {
		q.Section = args[0]
	}
	var err error
	if q.Refresh, err = c.Flags().GetBool("refresh"); err != nil {
		return usageFlag(err)
	}
	if q.Offline, err = c.Flags().GetBool("offline"); err != nil {
		return usageFlag(err)
	}
	a := newApp(b.version)
	res, err := a.SportsEntities(context.Background(), q)
	if err != nil {
		return err
	}
	w := c.OutOrStdout()
	if jsonlRequested(c.Root()) {
		return renderSportsEntitiesJSONL(w, res)
	}
	if jsonRequested(c.Root()) {
		return renderSportsEntitiesEnvelope(w, res)
	}
	return renderSportsEntitiesText(w, res)
}

// renderSportsEntitiesText writes the readable table: the entries grouped
// by section, the bases cover and the hub of subsidies, and the footer.
func renderSportsEntitiesText(w io.Writer, res app.SportsEntitiesResult) error {
	it := res.Item
	if _, err := fmt.Fprintf(w, "Entidades deportivas · %d trámites\n\n", len(it.Entries)); err != nil {
		return err
	}
	for _, sec := range []string{"reservations", "events", "campus", "grants"} {
		n := 0
		for _, e := range it.Entries {
			if e.Section == sec {
				n++
			}
		}
		if n == 0 && sec != "reservations" && sec != "grants" {
			continue
		}
		if n > 0 {
			if _, err := fmt.Fprintf(w, "%s:\n", sportsEntitiesTitle(sec)); err != nil {
				return err
			}
			for _, e := range it.Entries {
				if e.Section != sec {
					continue
				}
				if _, err := fmt.Fprintf(w, "  · %s\n", oneLine(e.Title)); err != nil {
					return err
				}
				if e.Plazo != nil {
					if _, err := fmt.Fprintf(w, "    Plazo: %s\n", oneLine(*e.Plazo)); err != nil {
						return err
					}
				}
				if _, err := fmt.Fprintf(w, "    %s\n", e.URL); err != nil {
					return err
				}
			}
		}
		if sec == "reservations" && it.Bases != nil {
			if _, err := fmt.Fprintf(w, "  Bases de la temporada %s: %s\n", textOf(it.Bases.Season), oneLine(it.Bases.Title)); err != nil {
				return err
			}
			for _, s := range it.Bases.Sections {
				if _, err := fmt.Fprintf(w, "    %s\n", oneLine(s)); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(w, "    %s\n", it.Bases.PDFURL); err != nil {
				return err
			}
		}
		if sec == "grants" && it.Hub != nil {
			if _, err := fmt.Fprintf(w, "  Hub de subvenciones: %s\n", oneLine(it.Hub.Title)); err != nil {
				return err
			}
			for _, g := range it.Hub.Grants {
				if _, err := fmt.Fprintf(w, "    · %s\n      %s\n", oneLine(g.Label), g.URL); err != nil {
					return err
				}
			}
		}
	}
	if _, err := fmt.Fprintf(w, "\nFuente: %s · %s\n", res.Meta.Attribution, freshness(res.Meta)); err != nil {
		return err
	}
	if res.Meta.Notice != nil {
		_, err := fmt.Fprintf(w, "%s\n", *res.Meta.Notice)
		return err
	}
	return nil
}

// sportsEntitiesTitle is the readable name of a section.
func sportsEntitiesTitle(section string) string {
	switch section {
	case "reservations":
		return "Reservas de temporada"
	case "events":
		return "Eventos"
	case "campus":
		return "Campus"
	case "grants":
		return "Subvenciones y ayudas"
	}
	return section
}

// renderSportsEntitiesEnvelope writes the §6.1 response.
func renderSportsEntitiesEnvelope(w io.Writer, res app.SportsEntitiesResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSON(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}

// renderSportsEntitiesJSONL writes the one-envelope-per-line contract.
func renderSportsEntitiesJSONL(w io.Writer, res app.SportsEntitiesResult) error {
	raw, err := marshalSportsItem(res.Item)
	if err != nil {
		return err
	}
	return output.JSONL(w, output.Envelope{Data: []json.RawMessage{raw}, Meta: res.Meta})
}
