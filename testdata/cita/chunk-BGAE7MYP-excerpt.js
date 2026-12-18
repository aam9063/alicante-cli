// Recortes literales de chunk-BGAE7MYP.js de https://citaprevia.alicante.es/citaprevia/
// (build del 24-11-2026; Last-Modified: Tue, 24 Nov 2026 12:53:43 GMT).
// El fichero completo minificado (42.716 B) no se guarda; cada bloque es texto
// verbatim suyo. SHA-256 del fichero completo:
//   083a85f0a8083c6f2feebd469efa60ae575b789f85ea1c75c70759a0cd3ecf87
// OJO: un rebuild de la SPA cambia el hash del nombre del chunk y puede cambiar
// la logica; estos recortes validan solo ese build.

// === bloque 1: el panel de fecha/hora se oculta cuando la gestion es colaRestringida
m(e.showProcedencia||!(e.selectedGestion!=null&&e.selectedGestion.colaRestringida)?13:-1)


// === bloque 2: checkAvailability: una llamada a citas-disponibles por dia visible,
// dentro de la ventana [hoy+1, hoy+maxDiasCitas]; error del API => dia sin citas
checkAvailability(t){if(!this.idServicio||!this.idGestion){t.hayCitas=!1;return}let e=this.addDays(this.hoy,1),o=this.addDays(this.hoy,this.maxDiasCitas);if(t.date<e){t.hayCitas=!1;return}if(this.maxDiasCitas>0&&t.date>o){t.hayCitas=!1;return}let l=this.formatDate(t.date);this.citaService.obtenerCitasDisponibles(this.idServicio,this.idGestion,l).subscribe({next:C=>{t.hayCitas=C&&C.length>0},error:()=>{t.hayCitas=!1}})}refresh(){this.buildMonth(this.month())}


// === bloque 3: la eleccion de hora pide el array completo del dia
obtenerCitasDisponibles(e,o,t).subscribe(l=>{this.horascitas=l,this.loadingHoras=!1}))
