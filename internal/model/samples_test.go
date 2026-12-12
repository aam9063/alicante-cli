package model

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/aam9063/alicante-cli/internal/output"
)

// This file holds realistic sample entities for the contract and schema
// tests. sample builders take `full`: false builds the minimum a source must
// always give (every optional field left unset, so it must marshal as null),
// true fills the optional fields too.

// ptr returns a pointer to v; it keeps the samples readable.
func ptr[T comparable](v T) *T { return &v }

// sampleBase builds the common fields of ARRANQUE §4 for an entity id.
func sampleBase(id, source, sourceURL string) Base {
	return Base{
		ID:          id,
		Source:      source,
		SourceURL:   sourceURL,
		RetrievedAt: time.Date(2026, 12, 10, 9, 12, 3, 0, Madrid()),
	}
}

// sampleMeta builds the meta block of the envelope example in ARRANQUE §6.1.
// The Meta type is owned by internal/output; WithAge computes age_seconds
// against a fixed clock so tests stay deterministic.
func sampleMeta() output.Meta {
	license := "ODbL"
	return output.Meta{
		Source:      "SRC-OPO",
		SourceURL:   "https://w3.alicante.es/rrhh/oposiciones/",
		RetrievedAt: "2026-12-10T09:12:03+01:00",
		Attribution: "Ayuntamiento de Alicante",
		License:     &license,
	}.WithAge(time.Date(2026, 12, 10, 9, 12, 33, 0, time.FixedZone("CET", 3600)))
}

// sampleHandoff builds the handoff object of ARRANQUE §6.4 through its
// validating constructor, the single way to build one, then fills the two
// fields the constructor leaves empty (alternatives and checked_at).
func sampleHandoff() output.Handoff {
	h := output.NewHandoff(
		"https://sedeelectronica.alicante.es/es/tramites/...",
		"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
		[]string{"clave", "certificate"},
		output.LevelHigh,
		output.ClaveOK,
	)
	h.Alternatives = []output.Alternative{{Method: "certificate", URL: "https://sedeelectronica.alicante.es/es/..."}}
	h.CheckedAt = ptr("2026-12-10T09:00:00+01:00")
	return h
}

// renderEnvelope builds the real rendered response of ARRANQUE §6.1 for one
// entity: the entity is marshaled into the data array and the envelope is
// rendered with internal/output, the single owner of the envelope contract
// (schema_version forced, null data never emitted). The schema and contract
// tests validate this output, never a local copy of the envelope.
func renderEnvelope(t *testing.T, e Entity) []byte {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("%T: %v", e, err)
	}
	var buf bytes.Buffer
	if err := output.JSON(&buf, output.Envelope{Data: []json.RawMessage{b}, Meta: sampleMeta()}); err != nil {
		t.Fatalf("output.JSON: %v", err)
	}
	return buf.Bytes()
}

func sampleAppointmentService(full bool) AppointmentService {
	s := AppointmentService{
		Base:        sampleBase("cita-R-A", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/"),
		AreaID:      "R",
		QueueID:     "A",
		Area:        "Tráfico",
		Name:        "SANCIONES",
		PhoneOnly:   false,
		NeedsReason: false,
	}
	if full {
		s.Description = ptr("SANCIONES")
		s.Office = ptr("C/ Capitán Dema 2, 03012")
		s.Phone = ptr("965149300")
		s.Email = ptr("[[CORREO_OCULTO]]")
		s.DaysAhead = ptr(15)
	}
	return s
}

func sampleAppointmentSlot(full bool) AppointmentSlot {
	s := AppointmentSlot{
		Base:    sampleBase("cita-hueco-R-A-20261215-1030", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/"),
		AreaID:  "R",
		QueueID: "A",
		Date:    NewDate(2026, 12, 15),
		Time:    "10:30",
		// The source gives no office per slot (SPIKE-01): it stays null in
		// the sample too, in full and not full.
		Office: nil,
	}
	return s
}

func sampleAppointmentDay(full bool) AppointmentDay {
	d := AppointmentDay{
		Base:      sampleBase("cita-dia-R-A-2026-12-12", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/api"),
		AreaID:    "R",
		QueueID:   "A",
		Date:      NewDate(2026, 12, 12),
		FreeCount: 8,
	}
	return d
}

func sampleAppointment(full bool) Appointment {
	a := Appointment{
		Base:    sampleBase("cita-202612151030PAD1", "SRC-CITA", "https://citaprevia.alicante.es/citaprevia/api"),
		AreaID:  appointmentString("R"),
		QueueID: appointmentString("A"),
		Code:    appointmentString("202612151030PAD1"),
		Date:    appointmentDate(NewDate(2026, 12, 15)),
		Time:    appointmentClock("10:30"),
		// Status is never in the consulta mapping of the chunk (SPIKE-01 §6):
		// it stays null in both samples, the way the parser fills it.
		Status: nil,
	}
	if full {
		a.Office = appointmentString("Casa de Mediodía (Av. de Denia, 47)")
		a.DocumentMasked = appointmentString("***1234*")
	}
	return a
}

// appointmentString is ptr for string pointers of the appointment samples.
func appointmentString(s string) *string { return &s }

// appointmentDate is ptr for a Date pointer of the appointment samples.
func appointmentDate(d Date) *Date { return &d }

// appointmentClock is ptr for a Clock pointer of the appointment samples.
func appointmentClock(c Clock) *Clock { return &c }

func sampleProcedure(full bool) Procedure {
	p := Procedure{
		Base:  sampleBase("tramite-empadronamiento", "SRC-TRAMITES", "https://www.alicante.es/es/tramites/empadronamiento"),
		Title: "Inscripción en el padrón municipal",
	}
	if full {
		p.Area = ptr("Ciudadanía")
		p.Description = ptr("Inscripción en el padrón municipal de habitantes.")
		p.Documents = []DocumentRef{{Title: "Solicitud normalizada", URL: ptr("https://www.alicante.es/sites/default/files/documentos/solicitud.pdf")}}
		p.Places = []string{"OAC Casa de Mediodía", "OAC Playa de San Juan"}
		p.OnlineURL = ptr("https://bpm.alicante.es/OAC/TramitadorExt.jsp?texpcod=ES02")
		auth := AuthClave
		p.Auth = &auth
		h := sampleHandoff()
		p.Handoff = &h
	}
	return p
}

func sampleNotice(full bool) Notice {
	n := Notice{
		Base:     sampleBase("edicto-2026-143", "SRC-EDICTOS", "https://sedeelectronica.alicante.es/rss/rss20/edictos.rss"),
		Title:    "Adjudicación del contrato de suministro de uniformes",
		Category: CategoryMunicipal,
		URL:      "https://sedeelectronica.alicante.es/es/edictos/2026-143",
		RawTitle: "ADJUDICACIÓN DEFINITIVA DEL CONTRATO DE SUMINISTRO DE UNIFORMES (EXPEDIENTE 2026/143)",
	}
	if full {
		published := time.Date(2026, 12, 9, 18, 0, 0, 0, Madrid())
		n.PublishedAt = &published
		n.Expediente = ptr("2026/143")
	}
	return n
}

func sampleArticle(full bool) Article {
	a := Article{
		Base:         sampleBase("norma-2026-tasa-ocupacion-art5", "SRC-NORMA", "https://www.alicante.es/es/normativa/hacienda"),
		RegulationID: "norma-2026-tasa-ocupacion",
		Number:       "5",
		Text:         "Las cuotas se devengarán cuando se preste el servicio o ceda el aprovechamiento.",
	}
	if full {
		a.Heading = ptr("Devengo")
		a.Path = []string{"Título I", "Capítulo II", "Sección 1ª"}
	}
	return a
}

func sampleRegulation(full bool) Regulation {
	r := Regulation{
		Base:  sampleBase("norma-2026-tasa-ocupacion", "SRC-NORMA", "https://www.alicante.es/es/normativa/hacienda"),
		Title: "Ordenanza fiscal reguladora de la tasa por ocupación de terrenos de uso público",
		Kind:  KindOrdenanzaFiscal,
	}
	if full {
		r.Subkind = ptr("tasa")
		r.Area = ptr("Hacienda")
		r.ApprovedBy = ptr("Pleno")
		approved := NewDate(2026, 1, 30)
		r.ApprovedAt = &approved
		r.Bulletin = &BulletinRef{Name: BulletinBOP, Number: ptr("28"), Date: ptr(NewDate(2026, 2, 5))}
		inForce := NewDate(2026, 3, 1)
		r.InForceFrom = &inForce
		r.PDFURL = ptr("https://www.alicante.es/sites/default/files/documentos/tasa-ocupacion.pdf")
		r.SHA256 = ptr("e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
		r.Articles = []Article{sampleArticle(true)}
	}
	return r
}

func sampleDraftRegulation(full bool) DraftRegulation {
	d := DraftRegulation{
		Base:  sampleBase("proyecto-2026-ocupacion-via-publica", "SRC-PROY", "https://www.alicante.es/es/gobierno-abierto/consulta-publica"),
		Title: "Proyecto de ordenanza reguladora de la ocupación de la vía pública",
		Stage: StageExposicionPublica,
		URL:   "https://www.alicante.es/es/gobierno-abierto/consulta-publica/ocupacion-via-publica",
	}
	if full {
		d.Deadline = ptr(NewDate(2027, 1, 15))
	}
	return d
}

func sampleJobCall(full bool) JobCall {
	j := JobCall{
		Base:   sampleBase("opo-2026-143", "SRC-OPO", "https://w3.alicante.es/rrhh/oposiciones/"),
		Year:   2026,
		Title:  "Oposición libre a Técnico/a de Administración General",
		Status: "publicacion_bases",
	}
	if full {
		j.NConv = ptr("143")
		j.IDConv = ptr("143/2026")
		j.Group = ptr("A1")
		shift := ShiftLibre
		j.Shift = &shift
		j.Seats = ptr(5)
		access := AccessOposicion
		j.Access = &access
		j.StatusHistory = []JobCallStatus{
			{Status: "publicacion_bases", Date: ptr(time.Date(2026, 10, 2, 0, 0, 0, 0, Madrid()))},
			{Status: "plazo_instancias", Date: ptr(time.Date(2026, 10, 20, 14, 0, 0, 0, Madrid()))},
		}
		j.Documents = []DocumentRef{{Title: "Bases de la convocatoria", URL: ptr("https://w3.alicante.es/rrhh/oposiciones/bases-143-2026.pdf")}}
	}
	return j
}

func sampleNewsItem(full bool) NewsItem {
	n := NewsItem{
		Base:  sampleBase("alicante-abre-nuevo-parque-torreta-29-elementos-juego-y-areas-deportivas", "SRC-NEWS", "https://www.alicante.es/es/noticias"),
		Title: "Alicante abre el nuevo Parque de La Torreta con 29 elementos de juego y áreas deportivas",
		URL:   "https://www.alicante.es/es/noticias/alicante-abre-nuevo-parque-torreta-29-elementos-juego-y-areas-deportivas",
	}
	if full {
		summary := "El Ayuntamiento ha invertido cinco millones de euros en la zona verde y espacio lúdico intergeneracional."
		published := time.Date(2026, 12, 10, 0, 0, 0, 0, Madrid())
		n.Summary = &summary
		n.PublishedAt = &published
	}
	return n
}

func sampleEvent(full bool) Event {
	e := Event{
		Base:  sampleBase("museo-belenes-0", "SRC-NEWS", "https://www.alicante.es/es/agenda"),
		Title: "Museo de Belenes",
		URL:   "https://www.alicante.es/es/agenda/museo-belenes-0",
	}
	if full {
		category := "Ocio"
		starts := time.Date(2026, 6, 1, 0, 0, 0, 0, Madrid())
		ends := time.Date(2027, 12, 31, 0, 0, 0, 0, Madrid())
		startTime := "- 10:00 h"
		endTime := "a 21:30 h"
		description := "Colección de dioramas navideños de la Asociación de Belenistas de Alicante..."
		e.Category = &category
		e.StartsAt = &starts
		e.EndsAt = &ends
		e.StartTime = &startTime
		e.EndTime = &endTime
		e.Description = &description
	}
	return e
}

func sampleBulletinEntry(full bool) BulletinEntry {
	b := BulletinEntry{
		Base:     sampleBase("bop-2026-292-anuncio", "SRC-EDICTOS", "https://www.bop.alicante.es/"),
		Bulletin: BulletinBOP,
		Date:     NewDate(2026, 12, 10),
		Title:    "Anuncio de la Concejalía de Hacienda",
		URL:      "https://www.bop.alicante.es/ver.php?f=2026/12/10",
	}
	if full {
		b.Number = ptr("292")
		b.Issuer = ptr("Ayuntamiento de Alicante")
		b.Kind = ptr("anuncio")
		b.PDFURL = ptr("https://www.bop.alicante.es/pdfs/20261210.pdf")
	}
	return b
}

func sampleCouncilSession(full bool) CouncilSession {
	c := CouncilSession{
		Base: sampleBase("pleno-2026-11", "SRC-PLENO", "https://www.alicante.es/es/gobierno-abierto/pleno"),
		Body: BodyPleno,
		Date: NewDate(2026, 12, 29),
	}
	if full {
		c.Number = ptr(11)
		c.Kind = ptr(KindOrdinaria)
		c.Agenda = []string{"Aprobación del acta de la sesión anterior", "Mociones de los grupos municipales"}
		c.StreamURL = ptr("https://www.youtube.com/watch?v=pleno-2026-11")
		c.MinutesURL = ptr("https://www.alicante.es/sites/default/files/documentos/acta-pleno-11-2026.pdf")
	}
	return c
}

func sampleTender(full bool) Tender {
	t := Tender{
		Base:     sampleBase("placsp-AA143-2026", "SRC-TRANSP", "https://contrataciondelestado.es/"),
		PlacspID: "AA143-2026",
		Title:    "Suministro de uniformes para la Policía Local",
		URL:      "https://contrataciondelestado.es/wps/portal/!ut/expediente-AA143-2026",
	}
	if full {
		t.Type = ptr("suministros")
		t.Status = ptr("adjudicado")
		t.Budget = ptr(150000.50)
		deadline := time.Date(2026, 11, 30, 14, 0, 0, 0, Madrid())
		t.Deadline = &deadline
		t.Awardee = ptr("Textiles del Sur, S.A.")
	}
	return t
}

func sampleGrant(full bool) Grant {
	g := Grant{
		Base:     sampleBase("bdns-123456", "SRC-TRANSP", "https://www.infosubvenciones.es/bds/"),
		BDNSCode: "123456",
		Title:    "Subvenciones a asociaciones deportivas 2026",
		URL:      "https://www.infosubvenciones.es/bds/convocatoria/123456",
	}
	if full {
		g.Budget = ptr(50000.0)
		g.OpenFrom = ptr(NewDate(2026, 12, 1))
		g.OpenTo = ptr(NewDate(2027, 1, 31))
		g.Beneficiaries = []string{"clubes deportivos", "asociaciones"}
	}
	return g
}

func sampleTaxPeriod(full bool) TaxPeriod {
	t := TaxPeriod{
		Base: sampleBase("tributos-ibi-2026", "SRC-TRIB", "https://www.alicante.es/es/tramites/calendario-del-contribuyente"),
		Tax:  "IBI",
	}
	if full {
		t.From = ptr(NewDate(2026, 9, 1))
		t.To = ptr(NewDate(2026, 10, 31))
		t.DirectDebitDate = ptr(NewDate(2026, 10, 15))
		t.RuleNote = ptr("Tras el periodo voluntario se aplica el recargo de apremio.")
	}
	return t
}

func sampleHoliday(full bool) Holiday {
	h := Holiday{
		Base: sampleBase("inhabil-2026-12-25", "SRC-SEDE", "https://sedeelectronica.alicante.es/inhabiles.php"),
		Date: NewDate(2026, 12, 25),
		Name: "NAVIDAD",
	}
	if full {
		// The scope only when the source marks the day: the plain sample
		// keeps it null, the way the page leaves the unmarked days (P-04).
		h.Scope = ptr(ScopeNacional)
	}
	return h
}

func sampleAccessLink(full bool) AccessLink {
	a := AccessLink{
		Base:    sampleBase("carpeta-ciudadana", "SRC-SEDE", "https://sedeelectronica.alicante.es/carpeta-ciudadana/"),
		Section: "Datos de empadronamiento",
		Contents: []string{
			"Tributos municipales",
			"Datos de empadronamiento",
			"Multas de tráfico",
			"Expedientes municipales y registro municipal de entrada y salida",
		},
		// The handoff of §6.4 through its validating constructor: the shape
		// SEDE-04 fixes (level high, both methods of the page, Cl@ve never
		// consulted) is the same in the sample and in the real output.
		Handoff: output.NewHandoff(
			"https://sedeelectronica.alicante.es/carpeta-ciudadana/identifica-clave.php",
			"Abre este enlace e identifícate tú. Este programa no puede hacerlo por ti.",
			[]string{output.MethodClave, output.MethodCertificate},
			output.LevelHigh,
			output.ClaveUnknown,
		),
	}
	if full {
		a.Handoff.Alternatives = []output.Alternative{{
			Method: "certificate",
			URL:    "https://clave.gob.es/clave_Home/clave.html",
		}}
	}
	return a
}

func sampleDeadline(full bool) Deadline {
	d := Deadline{
		Base:   sampleBase("plazo-alegaciones-padron", "SRC-SEDE", "https://sedeelectronica.alicante.es/"),
		Title:  "Plazo de alegaciones a la lista censal provisional",
		Status: DeadlineAssumed,
	}
	if full {
		d.Date = ptr(NewDate(2027, 1, 20))
		d.Time = ptr(Clock("14:00"))
	}
	return d
}

func sampleStop(full bool) Stop {
	return Stop{
		Base: sampleBase("parada-143", "SRC-MOV", "https://movilidad.alicante.es/"),
	}
}

func sampleArrival(full bool) Arrival {
	return Arrival{
		Base: sampleBase("paso-parada-143-l10", "SRC-MOV", "https://movilidad.alicante.es/"),
	}
}

func sampleParking(full bool) Parking {
	return Parking{
		Base: sampleBase("parking-san-juan", "SRC-MOV", "https://movilidad.alicante.es/"),
	}
}

func sampleAirReading(full bool) AirReading {
	return AirReading{
		Base: sampleBase("aire-elpla-20261210", "SRC-AIRE-M", "https://www.alicante.es/es/medio-ambiente/calidad-del-aire"),
	}
}

func sampleBeach(full bool) Beach {
	return Beach{
		Base: sampleBase("playa-postiguet-20261210", "SRC-PLAYAS", "https://www.alicante.es/es/playas"),
	}
}

func samplePharmacyDuty(full bool) PharmacyDuty {
	p := PharmacyDuty{
		Base: sampleBase("farma-guardia-20261210-centro", "SRC-SEDE", "https://www.alicante.es/es/farmacias"),
		Date: NewDate(2026, 12, 10),
		From: "21:00",
		To:   "09:00",
		Zone: "Centro",
		Name: "Farmacia El Barco",
	}
	if full {
		p.Address = ptr("Av. de Maisonnave, 14")
		p.Phone = ptr("965 12 34 56")
		p.Lat = ptr(38.3460)
		p.Lon = ptr(-0.4907)
	}
	return p
}

func sampleEcoPoint(full bool) EcoPoint {
	e := EcoPoint{
		Base:     sampleBase("ecopunto-20261210-manana", "SRC-ECO", "https://www.alicante.es/es/contenidos/ecoparque-y-ecopuntos"),
		Date:     NewDate(2026, 12, 10),
		Shift:    ShiftMorning,
		Location: "Paseo de los Antártidos",
	}
	if full {
		e.District = ptr("Playas")
		e.Accepted = []string{"muebles", "escombros pequeños", "aceite doméstico"}
	}
	return e
}

func sampleWaterOutage(full bool) WaterOutage {
	w := WaterOutage{
		Base: sampleBase("corte-agua-20261215", "SRC-SEDE", "https://www.alicante.es/es/avisos"),
	}
	if full {
		w.Streets = []string{"Calle Mayor", "Calle Castaños"}
		w.From = ptr(time.Date(2026, 12, 15, 8, 0, 0, 0, Madrid()))
		w.To = ptr(time.Date(2026, 12, 15, 14, 0, 0, 0, Madrid()))
		w.Reason = ptr("avería en la red de distribución")
		w.URL = ptr("https://www.alicante.es/es/avisos/corte-agua-20261215")
	}
	return w
}

func sampleSportsActivity(full bool) SportsActivity {
	s := SportsActivity{
		Base: sampleBase("dep-natacion-adulto-2026", "SRC-DEP-WEB", "https://www.alicante.es/es/deportes/programa-actividades"),
		Name: "Natación para personas adultas",
	}
	if full {
		s.Season = ptr("2026-2027")
		family := FamilyAcuatica
		s.Family = &family
		s.MinAge = ptr(18)
		s.MaxAge = ptr(99)
		s.Level = ptr("iniciación")
		s.Facility = ptr("Piscina municipal del Pla del Bon Repós")
		s.Days = []string{"lunes", "miércoles"}
		s.Time = ptr("19:00-20:00")
		s.Price = ptr(0.0) // a free course legitimately costs zero (walkJSON allows it)
		s.PriceOrdinance = ptr("Ordenanza fiscal del precio público por la utilización de instalaciones deportivas, art. 4")
		s.BonusNote = ptr("50 % de bonificación para personas empadronadas en situación de desempleo.")
		enrol := EnrolmentSorteo
		s.Enrolment = &enrol
	}
	return s
}

func sampleSportsWindow(full bool) SportsWindow {
	w := SportsWindow{
		Base: sampleBase("dep-ventana-matricula-2027", "SRC-DEP-WEB", "https://www.alicante.es/es/deportes/preinscripcion"),
		Kind: WindowMatricula,
	}
	if full {
		w.Audience = ptr(AudiencePersonas)
		w.From = ptr(time.Date(2027, 1, 9, 9, 0, 0, 0, Madrid()))
		w.To = ptr(time.Date(2027, 1, 13, 23, 59, 0, 0, Madrid()))
		w.OpensAtTime = ptr(Clock("09:00"))
	}
	return w
}

func sampleTrackStatus(full bool) TrackStatus {
	s := TrackStatus{
		Base: sampleBase("pista-atletismo-20261210", "SRC-DEP-PISTA", "https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar"),
		Date: NewDate(2026, 12, 10),
	}
	if full {
		s.OpenNow = ptr(true)
		s.HoursToday = []string{"08:15-13:30", "16:30-21:45"}
		s.SchedulePeriod = ptr(PeriodEspecial)
		s.Closures = []TrackClosure{{Date: ptr(NewDate(2026, 12, 12)), Reason: "competicion de liga", SourceURL: "https://www.alicante.es/es/noticias/control-liga"}}
		s.ProtocolVersion = ptr(NewDate(2026, 7, 13))
		s.Access = []TrackAccess{TrackAccessFederado, TrackAccessEntidad, TrackAccessEntrada, TrackAccessAbono}
		s.SourceURLs = []string{"https://www.alicante.es/es/equipamientos/estadio-atletismo-joaquin-villar"}
	}
	return s
}

func sampleSportsFacility(full bool) SportsFacility {
	f := SportsFacility{
		Base: sampleBase("dep-instalacion-piscina-pla", "SRC-DEP-WEB", "https://www.alicante.es/es/equipamientos/"),
		Name: "Piscina municipal del Pla del Bon Repós",
	}
	if full {
		kind := FKPiscina
		f.Kind = &kind
		f.Address = ptr("Av. de Denia, sin número")
		f.Phone = ptr("965 14 93 09")
		f.Hours = []string{"L-V 07:00-22:00", "S-D 09:00-14:00"}
		f.BookableOnline = ptr(true)
		f.RulesURL = ptr("https://www.alicante.es/sites/default/files/documentos/reglamento-uso.pdf")
	}
	return f
}

func sampleHousingProgram(full bool) HousingProgram {
	p := HousingProgram{
		Base:  sampleBase("vivienda-programa-bono-alquiler", "SRC-PMVA", "https://www.alicante.es/es/vivienda"),
		Name:  "Bono Alquiler Joven",
		Owner: OwnerPMVA,
	}
	if full {
		p.Target = ptr("jovenes")
		regime := RegimeAyudaAlquiler
		p.Regime = &regime
		p.Requirements = []HousingRequirement{{Text: "Tener entre 18 y 35 años", SourceURL: "https://www.alicante.es/es/vivienda/bono-alquiler"}}
		h := sampleHandoff()
		p.HowToApply = &h
		p.Open = ptr(true)
	}
	return p
}

func sampleHousingPromotion(full bool) HousingPromotion {
	p := HousingPromotion{
		Base: sampleBase("vivienda-promocion-san-gabriel", "SRC-PROMO", "https://www.alicante.es/es/noticias"),
		Name: "San Gabriel",
	}
	if full {
		// The state of a promotion is not always published (P-04): the minimal
		// sample leaves status, status_date and evidence nil, and the full
		// sample carries a state with its official evidence trail.
		p.Status = ptr(PromoEnObras)
		p.StatusDate = ptr(NewDate(2026, 11, 1))
		p.Evidence = []HousingEvidence{{
			URL:  "https://www.alicante.es/es/noticias/promocion-san-gabriel-en-obras",
			Date: ptr(NewDate(2026, 10, 30)),
			Kind: ptr(EvidenceNoticia),
		}}
		p.Neighbourhood = ptr("San Gabriel")
		p.Promoter = ptr("PMVA")
		p.UnitsTotal = ptr(14)
		p.UnitsPublic = ptr(14)
		regime := RegimeAlquilerSocial
		p.Regime = &regime
		p.Target = ptr("jovenes")
		p.RentFrom = ptr(320.0)
	}
	return p
}

func sampleFacility(full bool) Facility {
	f := Facility{
		Base: sampleBase("equip-biblioteca-central", "SRC-EQUIP", "https://www.alicante.es/es/equipamientos/biblioteca-central"),
		Name: "Biblioteca Central",
	}
	if full {
		f.Kind = ptr("biblioteca")
		f.Address = ptr("Plaza del Carmen, 1")
		f.Phone = ptr("965 14 93 09")
		f.Hours = []string{"L-V 09:00-21:00", "S 10:00-14:00"}
		f.Exceptions = []string{"24 y 31 de diciembre: 09:00-14:00"}
		f.MapURL = ptr("https://www.alicante.es/es/guia-urbana/biblioteca-central")
	}
	return f
}

// sampleBuilders maps each public entity to the schema file that documents it
// and to a builder of a realistic sample.
var sampleBuilders = map[string]func(full bool) Entity{
	"appointment_service": func(full bool) Entity { return sampleAppointmentService(full) },
	"appointment_slot":    func(full bool) Entity { return sampleAppointmentSlot(full) },
	"appointment_day":     func(full bool) Entity { return sampleAppointmentDay(full) },
	"appointment":         func(full bool) Entity { return sampleAppointment(full) },
	"procedure":           func(full bool) Entity { return sampleProcedure(full) },
	"notice":              func(full bool) Entity { return sampleNotice(full) },
	"news_item":           func(full bool) Entity { return sampleNewsItem(full) },
	"event":               func(full bool) Entity { return sampleEvent(full) },
	"regulation":          func(full bool) Entity { return sampleRegulation(full) },
	"article":             func(full bool) Entity { return sampleArticle(full) },
	"draft_regulation":    func(full bool) Entity { return sampleDraftRegulation(full) },
	"job_call":            func(full bool) Entity { return sampleJobCall(full) },
	"bulletin_entry":      func(full bool) Entity { return sampleBulletinEntry(full) },
	"council_session":     func(full bool) Entity { return sampleCouncilSession(full) },
	"tender":              func(full bool) Entity { return sampleTender(full) },
	"grant":               func(full bool) Entity { return sampleGrant(full) },
	"tax_period":          func(full bool) Entity { return sampleTaxPeriod(full) },
	"holiday":             func(full bool) Entity { return sampleHoliday(full) },
	"access":              func(full bool) Entity { return sampleAccessLink(full) },
	"deadline":            func(full bool) Entity { return sampleDeadline(full) },
	"stop":                func(full bool) Entity { return sampleStop(full) },
	"arrival":             func(full bool) Entity { return sampleArrival(full) },
	"parking":             func(full bool) Entity { return sampleParking(full) },
	"air_reading":         func(full bool) Entity { return sampleAirReading(full) },
	"beach":               func(full bool) Entity { return sampleBeach(full) },
	"pharmacy_duty":       func(full bool) Entity { return samplePharmacyDuty(full) },
	"eco_point":           func(full bool) Entity { return sampleEcoPoint(full) },
	"water_outage":        func(full bool) Entity { return sampleWaterOutage(full) },
	"sports_activity":     func(full bool) Entity { return sampleSportsActivity(full) },
	"sports_window":       func(full bool) Entity { return sampleSportsWindow(full) },
	"track_status":        func(full bool) Entity { return sampleTrackStatus(full) },
	"sports_facility":     func(full bool) Entity { return sampleSportsFacility(full) },
	"housing_program":     func(full bool) Entity { return sampleHousingProgram(full) },
	"housing_promotion":   func(full bool) Entity { return sampleHousingPromotion(full) },
	"facility":            func(full bool) Entity { return sampleFacility(full) },
}

// TestMaskDocumentFiltersToAlphanumerics (review CITA-03, JD-B-010): the mask
// keeps the last four ALPHANUMERIC characters, so a document with blanks
// ("12 34") or separators ("1234-5678-Z") never produces a mask the
// appointment schema refuses (*** + exactly four alphanumerics + *). A
// document with fewer than four alphanumeric characters keeps what it has:
// documented decision — the schema pattern describes real documents, which
// always carry at least four, and a shorter mask still says "masked".
func TestMaskDocumentFiltersToAlphanumerics(t *testing.T) {
	for _, tc := range []struct {
		document string
		want     string
	}{
		{"12 34", "***1234*"},
		{"1234-5678-Z", "***678Z*"},
		{"12", "***12*"},
		{"12345678Z", "***678Z*"},
	} {
		if got := MaskDocument(tc.document); got != tc.want {
			t.Errorf("MaskDocument(%q) = %q, want %q", tc.document, got, tc.want)
		}
	}
}
