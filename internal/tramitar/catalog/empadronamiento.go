package catalog

// Entry walked for real with the identified owner on 2026-12-21 (TRAMITA-05):
// the certificado de empadronamiento of the OAC tramitador (trámite ES02) on
// bpm.alicante.es. The walkthrough identified with a certificate digital and
// saw the GWT screens «Seleccionar tipo de Certificado» (select ES02TIPO with
// INDIVIDUAL, INDIVIDUAL HISTÓRICO, COLECTIVO NOMBRE and COLECTIVO NÚMERO),
// «Confeccionar Documento» (document being generated) and «Firma con sello de
// órgano» («Firmado 0 de 1»); after the person pressed Siguiente the PDF of
// the justificante appeared and Siguiente brought the flow back to
// «Seleccionar tipo de Certificado». StartURL is the clean deep link without
// a session token: it redirects straight to identification (Cl@ve/AutoFirma),
// the page the person identifies on and the CLI never reads. The policy
// classifies that clean entry as identification and only the authenticated
// /OAC/TramitadorExt.jsp with a non-empty h session parameter as sede
// (TRAMITA-05, L4).
//
// NOT observed in this walkthrough: payment (none was asked), the Cl@ve
// identification method (the walk was with certificate digital) and the
// identification screens (not read). The expected buttons are the ones the
// GWT page showed; the live page always wins over this list (safeguard 8).
var empadronamiento = Entry{
	ID:       "empadronamiento",
	Name:     "Certificado de empadronamiento",
	Summary:  "Certificado de empadronamiento (individual, individual histórico o colectivo por nombre o por número) en el tramitador del Ayuntamiento, con identificación de la persona y firma con sello de órgano; el justificante se descarga en PDF.",
	StartURL: "https://bpm.alicante.es/OAC/TramitadorExt.jsp?idioma=es&texpcod=ES02&useClave=true",
	SedeDomains: []string{
		"bpm.alicante.es",
	},
	NeedsSignature: true,
	DataToPrepare: []string{
		"identificarse (certificado digital o Cl@ve)",
		"elegir el tipo de certificado: INDIVIDUAL, INDIVIDUAL HISTÓRICO, COLECTIVO NOMBRE o COLECTIVO NÚMERO",
		"los datos que pida el formulario del trámite, que se leen en vivo: el recorrido observado solo eligió INDIVIDUAL",
	},
	ExpectedButtons: []string{
		"Retroceder",
		"Cerrar",
		"Guardar",
		"Siguiente",
	},
	// Methods: clave and certificate; the observed walkthrough (2026-12-21)
	// was with certificate digital and Cl@ve was not walked in this pass.
	Methods: []string{
		MethodClave,
		MethodCertificate,
	},
}
