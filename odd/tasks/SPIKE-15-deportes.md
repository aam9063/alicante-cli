# SPIKE-15 · Deportes: lecturas en origen de la ola 5C

Rama `al/spike-15-deportes` (worktree `alicante-cli-wt/spike-15`) desde `dev` · dueño: la Concejalía de Deportes de `www.alicante.es`, `deporte-escolar.alicante.es` y `w2.alicante.es/ciudadano/`.
Modelo: `docs/spikes/SPIKE-14-vivienda.md`; salida: `docs/spikes/SPIKE-15-deportes.md` y las lecturas anotadas en `docs/legal.md` (sin tocar su firma).

## Specs

- **S1** — Fila del backlog (docs/ARRANQUE.md §15 «Backlog», fila SPIKE-15), verbatim:
  > | SPIKE-15 | Deportes: estructura de las páginas de actividades por temporada (y de sus PDF), ficha y protocolo del Estadio de Atletismo (horarios por periodo, cómo se anuncian cierres y competiciones, tipos de entrada y abono), calendario de la temporada, `deporte-escolar.alicante.es` (calendarios, clasificaciones, formato), la plataforma `w2.alicante.es/ciudadano/` (qué se ve sin entrar, cómo es la entrada, si hay disponibilidad pública de pistas) y la lista de trámites de entidades y subvenciones con sus fechas. El propietario entra con su cuenta si tiene una; el agente no ve la pantalla de entrada | H-01 | `docs/sources.md#deportes` y candidatos al catálogo de `tramitar` |

- **S2** — Filas de fuentes (docs/ARRANQUE.md §2), verbatim:
  > | SRC-DEP-ESC | Deporte Escolar Municipal `deporte-escolar.alicante.es` | Normativa, calendarios, horarios, clasificaciones, formularios y noticias de los Campeonatos del Deporte Escolar Municipal; inscripción de equipos por centros, clubes y entidades (temporada 2026-2027: del 14-9 al 20-10-2026) | Web propia | **[V]** existe; formato en SPIKE-15 |
  > | SRC-DEP-NORMA | Normas del deporte municipal | Reglamento de Uso de las Instalaciones Deportivas Municipales (BOP nº 244 de 24-12-2021) y Ordenanza del precio público por la utilización de instalaciones deportivas, con bonificaciones solo para personas empadronadas y régimen de anulación de reservas | Dentro de SRC-NORMA | **[V]** |

- **S3** — Tareas de la ola (docs/ARRANQUE.md §15 «Ola 5C: deportes»), verbatim:
  > | DEP-01 | `sports calendar` (todas las ventanas de la temporada, para personas, menores y entidades) |
  > | DEP-02 | `sports courses` y `sports swim` (catálogo por edad, familia, instalación y nivel) |
  > | DEP-03 | `sports facilities` y `sports account` |
  > | DEP-04 | `sports prices` y `sports refund` (ordenanza y reglamento citados) |
  > | DEP-09 | `sports track` (abierta ahora, horarios por periodo, cierres, acceso, abonos y protocolo) y vigilancia `track` |
  > | DEP-05 | `sports school` (calendarios, horarios, clasificaciones, normativa) |
  > | DEP-06 | `sports entities` (reservas de temporada, eventos, campus, subvenciones con requisitos y documentos) |
  > | DEP-07 | Vigilancias `sports-window`, `sports-course`, `sports-grant`, `sports-school` |
  > | DEP-08 | Catálogo de `tramitar`: reserva de pádel o vóley playa e inscripción en un curso en la plataforma, tras SPIKE-15 y con la entrada tratada como identificación |

- **S4** — Comandos de la ola (docs/ARRANQUE.md §5.1), verbatim:
  > | `sports calendar [--season] [--for personas\|menores\|entidades]` | `deportes calendario` | Todas las fechas clave de la temporada en una línea de tiempo: preinscripción, sorteo, matrícula por grupos, renovación de cuatrimestre, cursos de verano, Deporte Escolar, reservas de temporada de entidades, subvenciones |
  > | `sports courses [--age N] [--family] [--facility] [--level]` | `deportes cursos` | Catálogo de actividades y cursos de la temporada, con horarios, instalación y precio citado; `--age 4` devuelve lo que puede hacer un niño de 4 años |
  > | `sports swim [--age N]` | `deportes natacion` | Atajo de `courses` para natación y actividades acuáticas, incluida la adaptada |
  > | `sports facilities [--kind] [--open-now]` | `deportes instalaciones` | Instalaciones con dirección, horario, normas de uso y si se reservan en línea |
  > | `sports account` | `deportes cuenta` | Cómo darse de alta como persona usuaria (en persona, dónde y con qué), recuperar la clave y entrar en la plataforma (handoff) |
  > | `sports book` / `sports enrol` | `deportes reservar`, `deportes inscribir` | Handoff a la plataforma para reservar, inscribirse o comprar abonos; con navegador, `tramitar` (D-21) |
  > | `sports prices [--activity] [--resident]` | `deportes precios` | Precio público y bonificaciones, artículo por artículo de la ordenanza; las bonificaciones solo para personas empadronadas |
  > | `sports refund` | `deportes devoluciones` | Reglas de baja, devolución de precios públicos y anulación de reservas con sus plazos, citadas; trámite de devolución por handoff |
  > | `sports track [status\|hours\|rules\|tickets\|closures]` | `pista`, `atletismo` | Pista de atletismo Joaquín Villar: si está abierta ahora y hasta qué hora, horario de hoy y de la semana con su periodo (general, verano, festivos), cierres por competición u obras, quién puede entrar y cómo (federados, entidades, entrada, abono), registro de usuario, precios citados de la ordenanza y normas del protocolo vigente (con su fecha) |
  > | `sports school [calendars\|standings\|schedule\|rules] [--sport] [--category]` | `deporte-escolar` | Deporte Escolar Municipal: calendarios, horarios, clasificaciones y normativa |
  > | `sports entities [reservations\|events\|campus\|grants]` | `deportes entidades` | La parte burocrática de clubes, centros y asociaciones: plazos, documentación exigida, bases y enlace al trámite de cada cosa |

- **S5** — Regla dura de menores (docs/ARRANQUE.md §16, fila SRC-DEP-*), verbatim:
  > | SRC-DEP-* | Condiciones de la plataforma `w2.alicante.es/ciudadano/` y de `deporte-escolar.alicante.es`; si las clasificaciones del Deporte Escolar (que incluyen menores y centros) se pueden reutilizar y con qué nivel de detalle. Por defecto: equipos y centros sí, nombres de menores nunca |

- **S6** — Regla de producto (docs/ARRANQUE.md §6, deportes), verbatim:
  > - Deportes: da las fechas de la temporada con su fuente; nunca preinscribas, matricules ni reserves sin el "sí" de la persona, y la entrada en su cuenta de deportes la hace ella. Los precios y bonificaciones, citados de la ordenanza; las bonificaciones exigen estar empadronado. Del Deporte Escolar, equipos y centros, nunca nombres de menores.

- **S7** — Lista de recursos a leer en origen (docs/ARRANQUE.md §17), verbatim:
  > - Deportes: "Actividades deportivas municipales" (temporada 2026-2027 y verano 2026), "Gestiones online para ciudadanos", alta como usuario registrado, preguntas frecuentes, Programa de Actividad Acuática Adaptada 2026-2027, instalaciones y Zona Deportiva de la Playa de San Juan, trámites de la Concejalía de Deportes (reservas de temporada, campus, eventos, Deporte Escolar, subvenciones 2026), protocolo del Estadio de Atletismo Joaquín Villar, `deporte-escolar.alicante.es`

## Tasks

- T1 · S1–S7 · inline (descubrimiento delegado a `gentle-ai-explore`, captura en crudo inline) · captura en origen de `www.alicante.es` (26 recursos, registro en la §9 del spike); `deporte-escolar.alicante.es` parada por 429; `w2.alicante.es/ciudadano/` sin respuesta observable · commit: ed014ed
- T2 · S1 · inline · redactar `docs/spikes/SPIKE-15-deportes.md` con la forma real de cada fuente, lo que publica y lo que no · commit: ed014ed
- T3 · S2, S5 · inline · anotar en `docs/legal.md` las lecturas en origen con fecha (sin tocar la firma) · commit: ed014ed

## Log

L1 (petición del dueño, verbatim):
> 1) Ola 5C deportes (DEP-01..07, 09): SPIKE-15 NO existe — descubrimiento en origen primero
>    (docs/spikes/SPIKE-14-vivienda.md es el modelo a copiar: una petición por recurso,
>    Crawl-delay 10, parar ante 403/WAF/timeout y preguntar con la URL exacta). Fuentes a
>    mapear: actividades deportivas por temporada y sus PDF, la pista de atletismo Joaquín
>    Villar (horarios por periodo, cierres, entradas y abonos), calendario de temporada,
>    deporte-escolar.alicante.es (calendarios, clasificaciones, formato), la plataforma
>    w2.alicante.es/ciudadano/ (solo lo visible sin entrar; su entrada ya es dominio de
>    identificación en internal/tramitar), y trámites de entidades y subvenciones deportivas.
>    DEP-08 (catálogo tramitar) espera a que yo recorra un trámite real.

L1b (misma petición, regla de método, verbatim):
> ante 403/WAF/anti-bot/timeout, parar y preguntar con la URL exacta.

L2 (decisiones de método, sesión 2026-12-15): el descubrimiento se delega a dos
exploradores read-only (`gentle-ai-explore`, superficies disjuntas: `www.alicante.es`
deportes / `deporte-escolar.alicante.es` + `w2.alicante.es/ciudadano/`); la recaptura
en crudo de las páginas cuyo cuerpo el extractor perdió se hace inline con `curl`,
una petición por recurso y 10 s entre peticiones, parando ante 403 real, 429, 5xx o
error de curl.

L3 (bloqueo observado):
`https://deporte-escolar.alicante.es/es/tournaments` respondió **HTTP 429** a la
tercera petición del host (las tres espaciadas solo por el tiempo natural de las
llamadas; el explorador no puede dormir entre fetches). Parada de esa fuente. La
forma de `/es/tournaments` (calendarios, horarios, resultados, clasificaciones) queda
sin verificar y con ella si las clasificaciones interiores llevan nombres de menores.

L4 (decisión del dueño, 2026-12-15, verbatim, en respuesta a la pregunta sobre el 429):
> no quiero ningun nombre de ninguna persona sea menor o adulto. Solo quiero
> calendario de apertura y cierre de instalaciones, y para poder tramitar reserva de
> las mismas. Y claro direccion de cada instalacion y calendario de actividades y
> competiciones deportivas en la ciudad de alicante

Consecuencias registradas: (a) ningún nombre de persona, ni menor ni adulta, en
ningún paquete, captura, esquema ni salida; (b) la ola 5C se ordena alrededor de
instalaciones (dirección, apertura y cierre, reserva) y del calendario de actividades
y competiciones; (c) la duda de los nombres en las clasificaciones del Deporte
Escolar deja de ser un riesgo de producto, pero el calendario de competiciones
escolares sigue necesitando una captura que hoy da 429.

L5 (capturas del 2026-12-15, `www.alicante.es`): 26 recursos, una petición por
recurso, 10 s entre peticiones, anónimas; 25 respuestas 200 y un 301 de slug
(`/es/contenidos/actividades-deportivas-municipales` → el vigente es
`…-cursos-y-actividades-fisicas`); ninguna 403 ni 429 ni anti-bot. Hallazgo que
responde al alcance pedido: `…/es/equipamientos/deportes` (Guía de Equipamientos
Deportivos) enlaza **28 fichas** `/es/equipamientos/<slug>` con la ubicación
desglosada y `field-equipamiento-horario`, y los horarios de apertura y cierre viven
en la noticia `…/es/noticias/horario-bano-libre-piscinas-municipales-4`. Todo el
detalle, con tamaños y formas, en `docs/spikes/SPIKE-15-deportes.md`; las lecturas
quedan anotadas en las filas SRC-DEP-* de `docs/legal.md` (P-12) sin tocar la firma.

L6 (ronda de correcciones de la revisión adversarial `jd-judge-a`, 2026-12-15): la
revisión pidió añadir la fila `sports track` al extracto de specs, corregir el censo
de fichas a 27, explicitar que las capturas en crudo no se versionan en este PR y
Añadir el registro de peticiones, redactar el nombre de usuario de un enlace roto,
no llamar «bloqueada» a la fuente sin respuesta observable, precisar el origen de los
18 PDF y quitar un paréntesis de inferencia. Todo aplicado; las cifras se
recontaron contra las capturas (27 fichas = 28 enlaces menos la guía a sí misma).
