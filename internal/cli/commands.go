package cli

import (
	"github.com/aam9063/alicante-cli/internal/errs"
	"github.com/spf13/cobra"
)

// This file registers the command tree of UX-02: one cobra command per
// visible entry of the index of ARRANQUE §5.4, each with its English name
// (D-01), its Spanish alias, its one-line description and its group. The
// bodies are not implemented yet: every command answers through
// internal/errs with the usage code, so the index is real and the hole is
// visible. The following waves fill the bodies (task log L4).

// annotationNotImplemented marks the commands whose body is still missing.
const annotationNotImplemented = "not-implemented"

// cmdSpec declares one registered command. Every numbered row of the index
// is a top-level command (P-14): its name is the English name of §5.1 and
// its aliases are the Spanish names, the first being the name the index
// shows (D-01, S6). family is the English name of the family root whose
// nested path §5.1 also defines for the same thing (`sports calendar` next
// to `calendario`, `procedures do` next to `tramitar`, `jobs pools` next to
// `bolsas`); when it is set, the builder also hangs a route command under
// the family root, and the route re-dispatches its arguments to the row
// command, so the two ways to reach the body are the same command by
// construction. hidden marks family roots that are
// not an index row because the index shows their subcommands instead.
type cmdSpec struct {
	name    string
	aliases []string
	short   string
	group   string
	family  string
	hidden  bool
}

// commandSpecs is the registration table, in index order. Every row is a
// top-level command; a row that §5.1 also defines under a family carries
// its family root here, and the family path re-dispatches to the row command.
var commandSpecs = []cmdSpec{
	// CITAS Y TRÁMITES
	{name: "appointments", aliases: []string{"cita"}, short: "Cita previa: huecos, reservar, anular", group: "citas"},
	// `procedures` is both the row 2 (`tramites`) and the family root of
	// `procedures do ...` (§5.1); the wave that implements tramitar hangs
	// its subcommands of §5.1 under `do`.
	{name: "procedures", aliases: []string{"tramites"}, short: "Catálogo de trámites y fichas", group: "citas"},
	{name: "do", aliases: []string{"tramitar"}, short: "Hacer un trámite con navegador (tú te identificas y firmas)", group: "citas", family: "procedures"},
	{name: "access", aliases: []string{"acceder"}, short: "Enlaces a tu carpeta ciudadana", group: "citas"},

	// NORMATIVA Y PUBLICACIONES
	{name: "regs", aliases: []string{"normativa"}, short: "Ordenanzas, reglamentos y ordenanzas fiscales", group: "normativa"},
	{name: "urban", aliases: []string{"urbanismo"}, short: "Normativa urbanística y criterios", group: "normativa"},
	{name: "notices", aliases: []string{"edictos"}, short: "Tablón de anuncios y edictos", group: "normativa"},
	{name: "news", aliases: []string{"noticias"}, short: "Noticias del Ayuntamiento", group: "normativa"},
	{name: "events", aliases: []string{"agenda"}, short: "Agenda municipal: qué pasa y cuándo", group: "normativa"},
	{name: "bulletin", aliases: []string{"boletin"}, short: "BOP, BOE y DOGV del Ayuntamiento", group: "normativa"},

	// EMPLEO PÚBLICO
	// `jobs` is both the row 9 (`oposiciones`) and the family root of
	// `jobs pools` (§5.1).
	{name: "jobs", aliases: []string{"oposiciones"}, short: "Convocatorias, estados y listas", group: "empleo"},
	{name: "pools", aliases: []string{"bolsas"}, short: "Bolsas de empleo temporal", group: "empleo", family: "jobs"},

	// VIVIENDA
	{name: "housing", aliases: []string{"vivienda"}, short: "Censo, programas, promociones y convocatorias", group: "vivienda"},

	// DEPORTES (the family root is not an index row: the index shows its
	// subcommands). Every row is top level, and `deportes <row>` stays
	// alive as the nested path of §5.1 through a route to the same body.
	{name: "sports", aliases: []string{"deportes"}, short: "Deportes municipales: calendario, cursos, reservas y Deporte Escolar", group: "deportes", hidden: true},
	{name: "calendar", aliases: []string{"calendario"}, short: "Fechas de preinscripción, sorteo y matrícula", group: "deportes", family: "sports"},
	{name: "courses", aliases: []string{"cursos"}, short: "Natación y actividades por edad e instalación", group: "deportes", family: "sports"},
	{name: "swim", aliases: []string{"natacion"}, short: "Natación y actividades acuáticas por edad", group: "deportes", family: "sports"},
	{name: "prices", aliases: []string{"precios"}, short: "Precio público y bonificaciones de la ordenanza", group: "deportes", family: "sports"},
	{name: "refund", aliases: []string{"devoluciones"}, short: "Reglas de baja, devolución y anulación de reservas", group: "deportes", family: "sports"},
	{name: "track", aliases: []string{"pista", "atletismo"}, short: "Pista de atletismo: abierta ahora, horario, abonos", group: "deportes", family: "sports"},
	{name: "book", aliases: []string{"reservar"}, short: "Pistas, abonos e inscripciones (tu cuenta)", group: "deportes", family: "sports"},
	{name: "school", aliases: []string{"deporte-escolar", "escolar"}, short: "Deporte Escolar: calendarios y clasificaciones", group: "deportes", family: "sports"},
	{name: "entities", aliases: []string{"entidades"}, short: "Reservas de temporada, eventos, campus, subvenciones", group: "deportes", family: "sports"},
	{name: "facilities", aliases: []string{"instalaciones"}, short: "Instalaciones deportivas: dirección, horario y reserva", group: "deportes", family: "sports"},
	{name: "account", aliases: []string{"cuenta"}, short: "Cómo darte de alta como persona usuaria de deportes", group: "deportes", family: "sports"},

	// AYUNTAMIENTO Y DINERO PÚBLICO
	{name: "council", aliases: []string{"pleno"}, short: "Próximo pleno y órdenes del día", group: "dinero"},
	{name: "contracts", aliases: []string{"contratos"}, short: "Licitaciones (PLACSP)", group: "dinero"},
	{name: "grants", aliases: []string{"subvenciones"}, short: "Convocatorias (BDNS)", group: "dinero"},
	{name: "budget", aliases: []string{"presupuesto"}, short: "Presupuesto y modificaciones", group: "dinero"},
	{name: "taxes", aliases: []string{"tributos"}, short: "Calendario del contribuyente", group: "dinero"},
	{name: "deadline", aliases: []string{"plazo"}, short: "Días inhábiles y cómputo de plazos", group: "dinero"},
	{name: "holidays", aliases: []string{"inhabiles"}, short: "Días inhábiles en Alicante", group: "dinero"},

	// CIUDAD
	{name: "bus", short: "Autobuses urbanos: paradas, horarios y rutas", group: "ciudad"},
	{name: "tram", short: "El TRAM: paradas y próximos tranvías", group: "ciudad"},
	{name: "parking", short: "Parkings públicos", group: "ciudad"},
	{name: "air", aliases: []string{"aire"}, short: "Calidad del aire por estación", group: "ciudad"},
	{name: "beaches", aliases: []string{"playas"}, short: "Estado de las playas", group: "ciudad"},

	// VIDA DIARIA
	{name: "pharmacies", aliases: []string{"farmacias"}, short: "Farmacias de guardia ahora", group: "vida-diaria"},
	{name: "recycling", aliases: []string{"reciclaje"}, short: "Ecopuntos, ecoparques y enseres", group: "vida-diaria"},
	{name: "water", aliases: []string{"agua"}, short: "Cortes de agua programados", group: "vida-diaria"},
	{name: "zbe", aliases: []string{"zbe"}, short: "Zona de Bajas Emisiones", group: "vida-diaria"},
	{name: "towing", aliases: []string{"grua"}, short: "Grúa y depósito de vehículos", group: "vida-diaria"},
	{name: "places", aliases: []string{"equipamientos"}, short: "Equipamientos, horarios y si abren ahora", group: "vida-diaria"},
	{name: "street", aliases: []string{"calle"}, short: "Callejero oficial", group: "vida-diaria"},
	{name: "lost-found", aliases: []string{"objetos-perdidos"}, short: "Oficina de objetos perdidos", group: "vida-diaria"},
	{name: "report-issue", aliases: []string{"aviso"}, short: "Canales oficiales para avisar de incidencias", group: "vida-diaria"},

	// HERRAMIENTAS
	{name: "search", aliases: []string{"buscar"}, short: "Buscador universal: comandos, normativa, trámites y más", group: "herramientas"},
	{name: "watch", aliases: []string{"vigilar"}, short: "Vigilancias que avisan cuando algo cambia", group: "herramientas"},
	{name: "doctor", short: "Diagnóstico: fuentes, Cl@ve, caché y esquemas", group: "herramientas"},
	{name: "mcp", short: "Servidor MCP para agentes", group: "herramientas"},
	{name: "skills", short: "Skills para agentes", group: "herramientas"},
	{name: "schema", short: "Esquemas JSON de la salida", group: "herramientas"},
}

// bodies maps each implemented row to the function that attaches its real
// body. The next waves add their rows here; an unlisted row stays
// not-implemented.
var bodies = map[string]func(*builder, cmdSpec, *cobra.Command){
	"notices":      registerNoticesBody,
	"contracts":    registerContractsBody,
	"bulletin":     registerBulletinBody,
	"council":      registerCouncilBody,
	"taxes":        registerTaxesBody,
	"news":         registerNewsBody,
	"events":       registerEventsBody,
	"jobs":         registerJobsBody,
	"pools":        registerPoolsBody,
	"procedures":   registerProceduresBody,
	"do":           registerDoBody,
	"holidays":     registerHolidaysBody,
	"appointments": registerAppointmentsBody,
	"access":       registerAccessBody,
	"regs":         registerRegsBody,
	"urban":        registerUrbanBody,
	"deadline":     registerDeadlineBody,
	"pharmacies":   registerPharmaciesBody,
	"search":       registerSearchBody,
	"budget":       registerBudgetBody,
	"grants":       registerGrantsBody,
	"beaches":      registerBeachesBody,
	"recycling":    registerRecyclingBody,
	"zbe":          registerZbeBody,
	"air":          registerAirBody,
	"bus":          registerBusBody,
	"tram":         registerTramBody,
	"mcp":          registerMCPBody,
	"skills":       registerSkillsBody,
	"schema":       registerSchemaBody,
	"doctor":       registerDoctorBody,
	"watch":        registerWatchBody,
	"places":       registerPlacesBody,
	"street":       registerStreetBody,
	"water":        registerWaterBody,
	"towing":       registerTowingBody,
	"lost-found":   registerLostFoundBody,
	"report-issue": registerReportIssueBody,
	"housing":      registerHousingBody,
	"facilities":   registerSportsFacilitiesBody,
	"account":      registerSportsAccountBody,
	"track":        registerSportsTrackBody,
	"calendar":     registerSportsCalendarBody,
	"courses":      registerSportsCoursesBody,
	"swim":         registerSportsSwimBody,
	"prices":       registerSportsPricesBody,
	"refund":       registerSportsRefundBody,
	"entities":     registerSportsEntitiesBody,
}

// annotationRouteOf marks a route command and names the top-level command
// whose body it shares, so the help note of the route follows the body of
// the row instead of carrying its own copy.
const annotationRouteOf = "route-of"

// builder assembles the tree and holds what the renderer and the tests need
// to look commands up.
type builder struct {
	root    *cobra.Command
	version string
	// byDisplay maps every display name (English name and Spanish alias) to
	// its command, so the index rows resolve against the real tree.
	byDisplay map[string]*cobra.Command
}

// newBuilder creates the root, its cobra groups, the common flags of §5.2
// and every registered command. In a first pass it hangs every row at the
// root; in a second pass it hangs the routes of §5.1 under their family
// roots, because a family root has to exist before its routes.
func newBuilder(version string) *builder {
	root := &cobra.Command{
		Use:           "alicante",
		Short:         "El Ayuntamiento de Alicante desde la terminal",
		SilenceErrors: true,
		SilenceUsage:  true,
		// The completion command is not in the index (P-14): out.
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	b := &builder{root: root, version: version, byDisplay: map[string]*cobra.Command{}}

	for _, g := range indexGroups {
		root.AddGroup(&cobra.Group{ID: g.id, Title: g.title})
	}

	created := map[string]*cobra.Command{}
	for _, spec := range commandSpecs {
		cmd := &cobra.Command{
			Use:     spec.name,
			Aliases: spec.aliases,
			Short:   spec.short,
			GroupID: spec.group,
			Hidden:  spec.hidden,
			Annotations: map[string]string{
				annotationNotImplemented: "true",
			},
			RunE: notImplemented,
		}
		created[spec.name] = cmd
		if body, ok := bodies[spec.name]; ok {
			body(b, spec, cmd)
		}
		b.registerDisplay(spec, cmd)
		root.AddCommand(cmd)
	}
	for _, spec := range commandSpecs {
		if spec.family == "" {
			continue
		}
		familyRoot, ok := created[spec.family]
		if !ok {
			// Fail loudly during construction; the tests catch it first.
			panic("family root " + spec.family + " of " + spec.name + " is not registered")
		}
		b.registerRoute(spec, created[spec.name], familyRoot)
	}

	b.root = root
	return b
}

// registerRoute hangs the nested path of §5.1 (`deportes calendario`) as a
// child of the family root. The route carries the same name, aliases, short
// description and group as the row, but it copies nothing else of the row:
// with flag parsing disabled it re-dispatches its arguments to the canonical
// command, which runs the row with its own body, its own flags, its own Args
// validation and its own subcommands. A flag added to the row by a later
// wave is therefore accepted on both paths, a row that becomes a parent
// command dispatches its subcommands from the family path too, and nothing
// can return success by falling through: the route never runs a body of its
// own (TestRouteMatchesRow pins this equivalence).
func (b *builder) registerRoute(spec cmdSpec, canonical *cobra.Command, familyRoot *cobra.Command) {
	route := &cobra.Command{
		Use:     spec.name,
		Aliases: spec.aliases,
		Short:   spec.short,
		GroupID: spec.group,
		// The route does not parse flags or validate args of its own: the
		// canonical command is the one that parses and validates, so the
		// route cannot disagree with the row about what it accepts.
		DisableFlagParsing: true,
		Annotations: map[string]string{
			annotationRouteOf: spec.name,
		},
		RunE: func(c *cobra.Command, args []string) error {
			return b.redispatch(canonical, args)
		},
	}
	// Cobra resolves a command's group against its direct parent, so the
	// family root carries the group definition of its routes too.
	if !parentContainsGroup(familyRoot, spec.group) {
		title := ""
		if g, ok := groupByID(spec.group); ok {
			title = g.title
		}
		familyRoot.AddGroup(&cobra.Group{ID: spec.group, Title: title})
	}
	familyRoot.AddCommand(route)
}

// redispatch runs the canonical command with the arguments the route
// collected, by re-executing the tree from the root with the name of the row
// as the first word. Because the execution is the same one a person gets
// when typing the row bare, every property of the row (body, flags, Args,
// subcommands, help) applies to the family path by construction. The
// diagnostic of the row names the row command, the one that actually ran.
func (b *builder) redispatch(canonical *cobra.Command, args []string) error {
	argv := make([]string, 0, len(args)+1)
	argv = append(argv, canonical.Name())
	argv = append(argv, args...)
	b.root.SetArgs(argv)
	return b.root.Execute()
}

// registerDisplay adds the English name and every Spanish alias of a command
// to the display index. A duplicate display name is a data error: two
// commands cannot answer to the same word.
func (b *builder) registerDisplay(spec cmdSpec, cmd *cobra.Command) {
	for _, display := range append([]string{spec.name}, spec.aliases...) {
		if prev, dup := b.byDisplay[display]; dup && prev != cmd {
			// Fail loudly during construction; the tests catch it first.
			panic("duplicate display name " + display + " for " + prev.CommandPath() + " and " + cmd.CommandPath())
		}
		b.byDisplay[display] = cmd
	}
}

// parentContainsGroup reports whether parent already defines that group id.
func parentContainsGroup(parent *cobra.Command, id string) bool {
	for _, g := range parent.Groups() {
		if g.ID == id {
			return true
		}
	}
	return false
}

// notImplemented is the body of every command until its wave implements it:
// the usage error of §6.3, so an agent sees the hole in text and in --json.
func notImplemented(c *cobra.Command, args []string) error {
	e := errs.New(errs.TypeUsage, "Este comando todavía no está implementado.")
	e.Detail = c.CommandPath()
	return e
}

// everyCommand walks the whole tree, including hidden commands and the help
// command.
func everyCommand(root *cobra.Command, visit func(*cobra.Command)) {
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		visit(c)
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
}
