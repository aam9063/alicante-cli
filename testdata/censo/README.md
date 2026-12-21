# Capturas del censo de demandantes · VIV-02 (2026-12-14)

Las **cinco fichas de trámite** del censo de demandantes de vivienda pública en
arrendamiento del Patronato Municipal, leídas en origen el 2026-12-14 (una
petición por recurso, anónimas, espaciadas, `Crawl-delay: 10`). Son de tipo
`node-type-tramites` y el contenido útil vive en
`field-name-field-tramite-descripcion` (objeto y observaciones),
`field-tramite-modelo` (PDF), `field-tramite-documentacion` y el bloque de
presentación (`field-tramite-enlace`, `field-tramite-con-certificado`,
`field-tramite-lugarpresentacion`).

| Fichero | URL | Bytes |
|---|---|---|
| `inscripcion.html` | `…/es/tramites/inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal` | 85 438 |
| `renovacion.html` | `…/es/tramites/renovacion-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato` | 79 797 |
| `modificacion.html` | `…/es/tramites/modificacion-datos-inscripcion-censo-demandantes-viviendas-publicas-arrendamiento-del` | 83 601 |
| `baja-persona.html` | `…/es/tramites/baja-persona-censo-demandantes-viviendas-publicas-arrendamiento-del-patronato-municipal` | 83 224 |
| `baja-unidad.html` | `…/es/tramites/baja-toda-unidad-convivencial-censo-demandantes-viviendas-publicas-arrendamiento-del` | 83 463 |

- **Comentario de captura inyectado**: cada fichero lleva como primera línea
  `<!-- Captura VIV-02 (2026-12-14): <URL> (completa) -->`, que no viene del
  servidor.
- **Anonimizado**: `scripts/scan_pii.sh` pasa limpio. Los teléfonos (el 010 y
  los del Patronato) van como `[[TELEFONO_OCULTO]]`.

## Cómo se encontraron las dos últimas

Dos URL construidas a mano devolvieron **403** con el cuerpo «Página no
encontrada» (el portal sirve así los nodos que no existen, no es un bloqueo):
sus slug están truncados en la web. Las dos se encontraron en el **listado de
la Concejalía de Vivienda** (`/es/tramites/concejalias/concejal%C3%ADa-de-vivienda`,
200, 74 529 B), que es donde están los enlaces reales de los cinco trámites
—incluida la **renovación**, que el inventario no nombraba—.

## Lo que publican (y lo que no)

La renovación lo dice con estas palabras: «Las inscripciones mantendrán su
vigencia durante un plazo de dos años a contar desde la fecha de alta. La
renovación deberá solicitarse dentro del periodo de vigencia.»

Todas enlazan un **tramitador con identificación (Cl@ve)** en
`bpmpmv.alicante.es/OAC/TramitadorExt.jsp…` (PV02 alta, PV14 renovación, PV03
modificación, PV04 baja-persona y PV05 baja-unidad): el comando **no** lo llama
ni rellena la solicitud — la presentación es un handoff con los canales
publicados — y la URL directa que publica cada ficha viaja verbatim en
`handoff.url` para que la persona se identifique con certificado o Cl@ve y siga
por su cuenta. Ninguna publica el estado del expediente de una persona.
