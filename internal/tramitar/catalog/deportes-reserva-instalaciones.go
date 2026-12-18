package catalog

// Entry walked for real with the identified owner on 2026-12-18 (DEP-08):
// the reservations flow of the Deportes platform. The walkthrough reached the
// payment screen of https://w2.alicante.es/ciudadano/deportes/reservas/pago/home.php;
// payment and receipt were NOT observed (the "Pagar" button was not pressed),
// and nothing is registered until the payment is completed. StartURL is the
// deep link of the flow: without a session it may redirect to the entry
// screen of w2.alicante.es/ciudadano/, which the policy classifies as
// identification.
var deportesReservaInstalaciones = Entry{
	ID:       "deportes-reserva-instalaciones",
	Name:     "Reserva de instalaciones deportivas municipales",
	Summary:  "Reserva de una pista o instalación deportiva municipal (pádel, vóley playa y demás) desde la plataforma de Deportes, con identificación de la persona; el trámite no queda registrado hasta pagar.",
	StartURL: "https://w2.alicante.es/ciudadano/deportes/reservas/instalaciones/",
	SedeDomains: []string{
		"w2.alicante.es",
	},
	NeedsSignature: false,
	DataToPrepare: []string{
		"identificarse (certificado o usuario y clave)",
		"elegir fecha, instalación y horario disponibles",
		"tener a mano el importe a pagar",
	},
	ExpectedButtons: []string{
		"Continuar >>",
		"Reservar >>",
		"Pagar",
	},
	Methods: []string{
		MethodClave,
		MethodCertificate,
	},
}
