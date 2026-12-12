# testdata/bdns · capturas de SUBV-01 (12-12-2026)

Capturas de solo lectura de `infosubvenciones.es` (Base de Datos Nacional de
Subvenciones, SNPSAP, EXT-BDNS), hechas para SUBV-01 T1: la forma de la API
que la especificación de la tarea ya daba por comprobada, más la lectura en
vivo acotada que fija el detalle de una convocatoria y la paginación.

## Método

- **User-Agent de todas las peticiones:** `alicante-cli/0.1-live
  (+https://github.com/aam9063/alicante-cli)` (el de `internal/httpx`, P-06:
  cliente propio, nunca un navegador fingido).
- **Una petición por recurso**, sin reintentos: dos páginas de la búsqueda
  (`page=0` y `page=1`, `pageSize=10`) y el detalle de una convocatoria
  (`numConv=948274`, la primera fila de la página 0). La portada y el shell
  de la SPA (`home.headers`, `spa.html`) se pidieron una vez para localizar
  el aviso legal; el bundle `main.js` se pidió dos veces (la primera el WAF
  la rechazó con «Acceso Denegado» porque no llevaba `Referer`; la segunda
  con `Referer` del shell) y se descartó: solo sirvió para encontrar el
  recurso del aviso legal y el parámetro `numConv` del detalle. El JSON del
  aviso legal (`aviso_legal.i18n.es.json`) se pidió dos veces por lo mismo:
  la primera sin guardar cabeceras. Ojo para futuras capturas: los ficheros
  estáticos de la SPA exigen `Referer`; el API de convocatorias no.
- **Anonimización:** las capturas no llevan datos personales; son
  convocatorias publicadas. El aviso legal del portal lleva un buzón de
  contacto en su sección de cookies (`[[CORREO_OCULTO]]` en la captura,
  con la convención de `make fixtures-scrub`). `scripts/scan_pii.sh`
  pasa. No se ha ocultado ningún otro campo: no había DNI, NIE, teléfonos
  ni correos con forma real.

## Contenido

- `robots.txt` + `robots.headers`: `https://www.infosubvenciones.es/robots.txt`
  **no es un fichero robots**: el WAF de Hacienda responde su página
  «Autorización Requerida» (HTTP 200 con HTML, sin directivas de rastreo).
  La política de lectura del paquete es una petición por ventana de caché y
  nada de rastreo, igual que PLACSP.
- `home.headers`: la portada responde 302 a `/bdnstrans/GE/es/inicio`.
- `spa.html` + `spa.headers`: el shell Angular del portal (solo el esqueleto;
  el aviso legal es una ruta de la SPA, `bdnstrans/GE/es/avisolegal`).
- `aviso_legal.i18n.es.json` + `aviso_legal.i18n.headers`: el recurso del que
  el portal sirve el texto del aviso legal (`/bdnstrans/assets/i18n/es.json`,
  sección `PagAvisoLegal`): las condiciones de uso de los datos del SNPSAP
  (reutilización comercial y no comercial conforme a la Ley 37/2007; citar
  el origen «Intervención General de la Administración del Estado»; la
  Administración Presupuestaria puede restringir el acceso al API ante
  abuso; Texto050–053).
- `convocatorias_page0.raw.json` + `convocatorias_page0.headers`:
  `GET /bdnstrans/api/convocatorias/busqueda?vpd=GE&page=0&pageSize=10` →
  200. `content[]` con `id`, `numeroConvocatoria`, `descripcion`,
  `fechaRecepcion`, `nivel1` (LOCAL/AUTONOMICA/ESTADO), `nivel2` (municipio
  o Comunidad), `nivel3` (órgano), `codigoInvente`; sobre `{content,
  pageable, last, totalElements, totalPages, sort, first, numberOfElements,
  size, number, empty, advertencia}`. Las tres primeras filas son del
  Ayuntamiento de **Almoradí** (municipio de la provincia de Alicante que
  el criterio de emisor debe dejar fuera).
- `convocatorias_page1.raw.json` + `convocatorias_page1.headers`: la página
  1 de la misma búsqueda, para fijar la paginación (`number: 1`, `first:
  false`, `last: false`, `totalPages: 67083`). Benissa (otra población de la
  provincia de Alicante) también sale en esta página.
- `convocatoria_948274.raw.json` + `convocatoria_948274.headers`: el detalle
  de una convocatoria, `GET /bdnstrans/api/convocatorias?numConv=948274&vpd=GE`
  → 200. Trae `organo` (nivel1/nivel2/nivel3), `codigoBDNS`, `fechaRecepcion`,
  `tipoConvocatoria`, `presupuestoTotal`, `descripcion`, `descripcionBasesReguladoras`,
  `urlBasesReguladoras`, `sePublicaDiarioOficial`, `abierto`,
  `fechaInicioSolicitud`, `fechaFinSolicitud` (**null en esta captura**:
  el plazo en fechas no lo publica siempre la fuente; esta convocatoria lo
  da como prosa en `textInicio`/`textFin`), `anuncios` y `documentos`
  (**vacíos en esta captura**), y la `advertencia` de reutilización que el
  API estampa en cada respuesta.
