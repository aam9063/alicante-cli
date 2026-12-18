package catalog

// Entry walked for real with the identified owner on 2026-12-18 (DEP-08):
// the activities registration flow of the Deportes platform. The walkthrough
// reached the payment screen of https://w2.alicante.es/ciudadano/deportes/reservas/pago/home.php;
// payment and receipt were NOT observed (the "Pagar" button was not pressed),
// and nothing is registered until the payment is completed. StartURL is the
// deep link of the flow: without a session it may redirect to the entry
// screen of w2.alicante.es/ciudadano/, which the policy classifies as
// identification.
var deportesInscripcionActividades = Entry{
	ID:       "deportes-inscripcion-actividades",
	Name:     "Inscripción en actividades deportivas municipales",
	Summary:  "Inscripción en una actividad o curso de la Concejalía de Deportes con plazas libres desde la plataforma, con identificación de la persona; el trámite no queda registrado hasta pagar.",
	StartURL: "https://w2.alicante.es/ciudadano/deportes/reservas/actividades/",
	SedeDomains: []string{
		"w2.alicante.es",
	},
	NeedsSignature: false,
	DataToPrepare: []string{
		"identificarse (certificado o usuario y clave)",
		"elegir una actividad con plazas libres",
		"revisar periodo, horario y tarifa",
		"tener a mano el importe",
	},
	ExpectedButtons: []string{
		"Iniciar la inscripción",
		"Pagar",
	},
	Methods: []string{
		MethodClave,
		MethodCertificate,
	},
}
