# Captura · la burocracia de las entidades deportivas (DEP-06)

Lectura en origen del **2026-12-16**, anónima, una petición por recurso y 10 s
entre peticiones (`robots.txt` de `www.alicante.es`: `Crawl-delay: 10`). Tres
recursos, tres respuestas **200**; ninguna 403, 429 ni anti-bot. El listado de
trámites del que salen los plazos ya está capturado en
`testdata/dep-web/tramites-deportes.html` (DEP-01, 2026-12-15).

| Fichero | URL | Estado | Bytes |
|---|---|---|---|
| `subvenciones-hub.html` | `https://www.alicante.es/es/contenidos/subvenciones-ambito-del-deporte` | 200 | 21 007 |
| `bases-reservas-2026-2027.pdf` | `https://www.alicante.es/sites/default/files/documentos/202603/bases-reservas-instalaciones-deportivas-municipales-temporada-2026-2027.pdf` | 200 | 246 345 |
| `ficha-reservas-2026-2027.html` | `https://www.alicante.es/es/tramites/solicitud-reservas-temporada-2026-2027-instalaciones-deportivas-municipales-pabellones` | 200 | 20 824 |

- **Hub de subvenciones** (`node-type-contenidos`): las nueve líneas de 2026
  (Turismo Deportivo, Alto Nivel, Transporte, Deporte Federado, Escuelas
  Deportivas, Deportes Náuticos, Deporte Escolar, Élite y Cheste) con su
  enlace al trámite de cada una.
- **Bases de reservas** (`application/pdf`, con capa de texto): portada con
  el título («Bases para el registro del trámite de solicitud de reservas de
  temporada, para entidades en instalaciones deportivas municipales de
  Alicante, temporada 2026/2027») y el índice de doce secciones (objetivo,
  espacios, calendario, entidades beneficiarias, plazo, procedimiento,
  requisitos, criterios, adjudicación, anulaciones, normativa y guía rápida).
  El cuerpo del PDF llega con las letras partidas por la maqueta y no se cita;
  los plazos salen del listado de trámites.
- Los HTML llevan teléfonos y correos institucionales, anonimizados con los
  tokens de `scripts/scan_pii.sh`. El PDF es binario y el escáner lo salta por
  extensión.
